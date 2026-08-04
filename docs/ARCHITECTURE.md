# Architecture

How this codebase is put together, and — more usefully — how to trace a request through it.

> References below use `file.go → Symbol` rather than line numbers, so they stay correct as the code
> moves.

## 1. Why `main.go` builds everything

Coming from Spring, NestJS, or Laravel, `cmd/api/main.go` looks like clutter: every dependency is
constructed there and then handed down. That is deliberate.

Those frameworks ship a **DI container**. You annotate a class (`@Service`, `@Injectable`), and at boot
the framework scans, resolves the graph, and injects. You never see the wiring because reflection does
it at runtime.

Go's standard library has no container and no annotation scanning, so *something* has to build the
object graph explicitly. Here that something is `main()`. This is a named pattern — the **composition
root** — not a Go quirk. Spring has one too (`ApplicationContext`); you were just never required to
open it.

The trade: you give up autowiring, and you get one file that lists the entire application in ~60 lines
of ordinary code you can read top to bottom.

Read `cmd/api/main.go` once, and you know every dependency in the system.

## 2. Layers

| Package | Responsibility | May import |
|---|---|---|
| `cmd/api` | Wiring only — build every dependency once, hand them to the server | everything |
| `internal/api` | HTTP transport: decode request, call a service, encode result. No business logic, no third-party clients | `service`, `config`, `model` |
| `internal/service` | Business logic, validation, and the app's error vocabulary | `store`, `document`, `embedding`, `model`, `config` |
| `internal/store` | Persistence — GORM against Postgres, gRPC against Qdrant | `model` |
| `internal/model` | Domain types. No logic | — |
| `internal/config`, `internal/env` | Configuration. Nothing else reads `os.Getenv` | — |
| `internal/document`, `internal/embedding` | Third-party adapters (PDF extraction, OpenAI) | `model` |

The rule is one-directional: **`api → service → store → model`**. A store never imports a service; the
API layer never touches GORM or Qdrant directly.

```mermaid
graph TD
    main["cmd/api/main.go<br/>(composition root)"]
    api["internal/api<br/>HTTP transport"]
    svc["internal/service<br/>business logic"]
    store["internal/store<br/>persistence"]
    model["internal/model<br/>domain types"]
    adapters["internal/document<br/>internal/embedding"]
    db[("Postgres / Qdrant")]

    main -.builds.-> api
    main -.builds.-> svc
    main -.builds.-> store
    api --> svc
    svc --> store
    svc --> adapters
    store --> db
    api --> model
    svc --> model
    store --> model
```

Solid arrows are compile-time imports. Dotted arrows are construction — only `main` does that.

## 3. Tracing a request

Worked example: `POST /v1/collections`.

| # | Where | What happens |
|---|---|---|
| 1 | `api/server.go → Routes()` | Route table. `POST /collections` → `createCollectionHandler`, inside the `AuthTokenMiddleware` group |
| 2 | `api/middleware.go → AuthTokenMiddleware` | Validates the bearer token, puts the user ID on the request context |
| 3 | `api/collections.go → createCollectionHandler` | Decodes JSON, calls `s.collections.CreateCollection(...)`, encodes the result |
| 4 | `service/collections.go → Collections.CreateCollection` | Validates the name, calls `s.collections.CreateCollection(...)` — **an interface** |
| 5 | `store/collections.go → CollectionsStore.CreateCollection` | The code that actually runs. Talks gRPC to Qdrant |

**Step 4 → 5 is where debugging usually stalls.** `s.collections` is typed `store.Collections`, an
interface. "Go to Definition" lands you on a four-line declaration with no body, and you have to walk
back to `main.go` to find out which concrete type is behind it.

Two things fix that permanently:

- **Use "Go to Implementation", not "Go to Definition"** on interface method calls — `⌘F12` in VS Code
  with gopls, `⌘⌥B` in GoLand. It jumps straight to `CollectionsStore.CreateCollection`.
- **Every interface in this repo has exactly one implementation.** There is no polymorphism to reason
  about: `store.Documents` is *always* `*DocumentsStore`, `store.Collections` is *always*
  `*CollectionsStore`. The indirection exists so tests can substitute fakes.

Also worth knowing: Go has no `implements` keyword. `CollectionsStore` satisfies `store.Collections`
purely by having a matching method — nothing in either file mentions the other. So "who implements
this?" cannot be grepped; only the IDE (via gopls) knows.

### Naming convention

Once you know the convention, the file you want is predictable:

| Concern | API | Service | Store interface | Store impl |
|---|---|---|---|---|
| Users / auth | `api/auth.go`, `api/users.go` | `service.Auth` | `store.Users` | `store.UsersStore` |
| Documents | `api/documents.go` | `service.Documents` | `store.Documents` | `store.DocumentsStore` |
| Collections | `api/collections.go` | `service.Collections` | `store.Collections` | `store.CollectionsStore` |

Interfaces live with the root they hang off: `store/storage.go` (Postgres, `Storage`) and
`store/vector_storage.go` (Qdrant, `VectorStorage`).

## 4. How an error becomes an HTTP status

This trips people up because there are **three separate error vocabularies**, translated in one
direction. If an endpoint returns the wrong status code, walk this chain:

```
store  →  store/storage.go: ErrNotFound, ErrConflict
             ↓  translated by the service
service →  service/errors.go: ErrValidation, ErrEmailTaken, ErrCollectionExists,
                              ErrDocumentNotFound, ErrInvalidCredentials, ...
             ↓  translated by the API layer
api    →  api/errors.go: handleServiceError  →  HTTP status
```

- **store → service**: the service wraps storage errors into domain errors, e.g.
  `service/collections.go` turns `store.ErrConflict` into `ErrCollectionExists`, and
  `service/embeddings.go → mapDocumentError` turns `store.ErrNotFound` into `ErrDocumentNotFound`.
- **service → HTTP**: `api/errors.go → handleServiceError` is the *only* place this mapping lives, so
  handlers can't invent their own. Anything unrecognised falls through to **500** on purpose, so
  internal details never leak to the client.

The layers exist so that Qdrant's gRPC errors and GORM's driver errors never reach the client verbatim.

## 5. Checklist: adding an endpoint

Five edits, in dependency order. Do them bottom-up and the compiler guides you:

1. **`internal/store`** — add the method to the interface (`storage.go` or `vector_storage.go`) and
   implement it on the `*Store` type. Return `ErrNotFound` / `ErrConflict` for expected failures.
2. **`internal/service`** — add the method holding validation and business rules. Translate store
   errors into a sentinel from `service/errors.go` (add one if needed).
3. **`internal/api`** — add the handler in the file named after the resource. Decode, call the service,
   `jsonResponse(...)`. On error, always delegate to `s.handleServiceError(w, r, err)`.
4. **`api/server.go → Routes()`** — register the route. Put it inside the `AuthTokenMiddleware` group
   unless it is genuinely public. Paths must start with `/`, or chi panics at startup.
5. **`cmd/api/main.go`** — construct the new service and pass it to `api.NewServer`. Add the field to
   `Server` in `api/server.go`.

If a new sentinel error was added in step 2, also map it in `handleServiceError`, otherwise it silently
becomes a 500.

## 6. Known trade-offs

Two things that are fine at this size but worth naming:

- **`Server` is a god object.** It gains a field per feature and every handler reaches into it. Fine
  for a handful of services; if it keeps growing, split the router into per-resource sub-structs.
- **Packaging is layer-first, not feature-first.** One feature spans four packages, which is exactly
  why tracing takes a recipe. The escape hatch is feature-first packaging —
  `internal/collections/{handler,service,store}.go` — which puts everything about one concern in one
  folder. Worth doing if the layer count keeps hurting, not before.
