package embedding

import (
	"errors"
	"sync"
)

// ErrBudgetExceeded is returned instead of calling OpenAI once the spend
// ceiling has been reached.
var ErrBudgetExceeded = errors.New("OpenAI spend budget exceeded")

// Pricing holds the per-million-token USD rates for the models this embedder
// calls. OpenAI can reprice without notice — confirm these against
// platform.openai.com/pricing before relying on them.
type Pricing struct {
	EmbeddingPerMTokUSD float64
	LLMInputPerMTokUSD  float64
	LLMOutputPerMTokUSD float64
}

// SpendBudget is a process-local, lifetime ceiling on OpenAI spend, tallied
// from the actual token usage each OpenAI response reports — not an
// estimate. Unlike a per-day quota, it never resets: once the ceiling is
// hit, every further call is refused until the process restarts or the
// ceiling is raised. That makes it a fit for a fixed prepaid credit balance
// (e.g. "I only have $5 loaded") rather than a monthly-refilling budget.
//
// It resets on restart and doesn't coordinate across instances, so it's a
// safety net for a single-node deployment — not a substitute for also
// setting a hard spend limit on the OpenAI account itself.
type SpendBudget struct {
	mu       sync.Mutex
	ceiling  float64
	spentUSD float64
}

func NewSpendBudget(ceilingUSD float64) *SpendBudget {
	return &SpendBudget{ceiling: ceilingUSD}
}

// Reserve fails fast, before an OpenAI call is made, once the budget is
// already exhausted. It does not itself reserve capacity for the upcoming
// call — cost is only known after the call completes (see Record) — so a
// handful of requests in flight when the ceiling is crossed can each add a
// small overshoot. That's an acceptable trade for staying simple: the
// overshoot is bounded by (concurrent in-flight requests × cost of one
// request), which is a few cents at most for the request sizes this app
// allows.
func (b *SpendBudget) Reserve() error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.spentUSD >= b.ceiling {
		return ErrBudgetExceeded
	}

	return nil
}

// Record adds the actual cost of a completed call, computed from the tokens
// OpenAI reported using it.
func (b *SpendBudget) Record(costUSD float64) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.spentUSD += costUSD
}

// Spent returns the cumulative cost recorded so far.
func (b *SpendBudget) Spent() float64 {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.spentUSD
}
