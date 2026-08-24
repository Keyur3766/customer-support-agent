// Portfolio build: personal login/signup is disabled client-side — only the
// guest session flow is reachable. Code kept (commented) rather than removed.
// import type { ReactNode } from 'react'
import { Navigate, Route, Routes } from 'react-router-dom'
import { Loader } from './components/Loader'
import { useAuth } from './context/AuthContext'
import { ChatPage } from './pages/ChatPage'
// import { LoginPage } from './pages/LoginPage'
// import { SignupPage } from './pages/SignupPage'

// Guests are "authenticated" (they hold a token) but should still be able to
// reach /login and /signup — only a real account should be redirected away.
// function PublicOnlyRoute({ children }: { children: ReactNode }) {
//   const { isAuthenticated, isGuest } = useAuth()
//   return isAuthenticated && !isGuest ? <Navigate to="/" replace /> : children
// }

function App() {
  const { initializing, initError, isAuthenticated, retryGuestSession } = useAuth()

  if (initializing) {
    return (
      <div className="app-loading">
        <Loader
          message="Starting your session…"
          slowMessage="Still starting up — our free-tier server is waking from sleep, which can take up to a minute. Thanks for your patience!"
        />
      </div>
    )
  }

  // The guest-session bootstrap failed (most likely rate limited) and there's
  // no token to fall back on — every route below needs auth, so show a
  // retry screen instead of silently rendering a broken, unauthenticated
  // ChatPage.
  if (!isAuthenticated && initError) {
    return (
      <div className="auth-screen">
        <div className="auth-card">
          <h1>Couldn't start a session</h1>
          <p className="auth-error">{initError}</p>
          <button type="button" className="btn-primary" onClick={retryGuestSession}>
            Try again
          </button>
        </div>
      </div>
    )
  }

  return (
    <Routes>
      {/* Personal login/signup disabled for this portfolio build — guest-only access.
      <Route
        path="/login"
        element={
          <PublicOnlyRoute>
            <LoginPage />
          </PublicOnlyRoute>
        }
      />
      <Route
        path="/signup"
        element={
          <PublicOnlyRoute>
            <SignupPage />
          </PublicOnlyRoute>
        }
      />
      */}
      <Route path="/" element={<ChatPage />} />
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}

export default App
