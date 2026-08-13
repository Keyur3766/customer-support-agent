import type { FormEvent, ReactNode } from 'react'

interface AuthLayoutProps {
  title: string
  subtitle: string
  error: string | null
  onSubmit: (e: FormEvent) => void
  submitLabel: string
  submitting: boolean
  children: ReactNode
  footer: ReactNode
  onGuest?: () => void
  guestSubmitting?: boolean
}

export function AuthLayout({
  title,
  subtitle,
  error,
  onSubmit,
  submitLabel,
  submitting,
  children,
  footer,
  onGuest,
  guestSubmitting,
}: AuthLayoutProps) {
  return (
    <div className="auth-screen">
      <form className="auth-card" onSubmit={onSubmit}>
        <h1>{title}</h1>
        <p className="auth-subtitle">{subtitle}</p>

        {children}

        {error && <p className="auth-error">{error}</p>}

        <button type="submit" className="btn-primary" disabled={submitting}>
          {submitting ? 'Please wait…' : submitLabel}
        </button>

        {onGuest && (
          <>
            <div className="auth-divider">
              <span>or</span>
            </div>

            <button
              type="button"
              className="btn-secondary"
              onClick={onGuest}
              disabled={submitting || guestSubmitting}
            >
              {guestSubmitting ? 'Please wait…' : 'Continue as Guest'}
            </button>
          </>
        )}

        <p className="auth-footer">{footer}</p>
      </form>
    </div>
  )
}
