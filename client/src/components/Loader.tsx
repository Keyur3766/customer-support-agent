import { useDelayedFlag } from '../lib/useDelayedFlag'

interface LoaderProps {
  message?: string
  slowMessage?: string
  slowDelayMs?: number
}

export function Loader({ message = 'Loading…', slowMessage, slowDelayMs = 4000 }: LoaderProps) {
  const showSlowMessage = useDelayedFlag(!!slowMessage, slowDelayMs)

  return (
    <div className="loader">
      <span className="spinner" aria-hidden="true" />
      <p className="loader-message">{showSlowMessage ? slowMessage : message}</p>
    </div>
  )
}
