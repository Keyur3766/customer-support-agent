import { useEffect, useState } from 'react'

// Flips to true only if `active` stays true for `delayMs` — used to avoid
// flashing "this is slow" messaging on requests that resolve quickly, while
// still reassuring users during a real wait (e.g. a Render free-tier cold
// start, which can take 30-40s).
export function useDelayedFlag(active: boolean, delayMs: number): boolean {
  const [flag, setFlag] = useState(false)

  useEffect(() => {
    if (!active) {
      setFlag(false)
      return
    }
    const timer = setTimeout(() => setFlag(true), delayMs)
    return () => clearTimeout(timer)
  }, [active, delayMs])

  return flag
}
