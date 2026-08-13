import type { ReactNode } from 'react'
import { Navigate, Route, Routes } from 'react-router-dom'
import { useAuth } from './context/AuthContext'
import { ChatPage } from './pages/ChatPage'
import { LoginPage } from './pages/LoginPage'
import { SignupPage } from './pages/SignupPage'

// Guests are "authenticated" (they hold a token) but should still be able to
// reach /login and /signup — only a real account should be redirected away.
function PublicOnlyRoute({ children }: { children: ReactNode }) {
  const { isAuthenticated, isGuest } = useAuth()
  return isAuthenticated && !isGuest ? <Navigate to="/" replace /> : children
}

function App() {
  const { initializing } = useAuth()

  if (initializing) {
    return <div className="app-loading">Loading…</div>
  }

  return (
    <Routes>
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
      <Route path="/" element={<ChatPage />} />
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}

export default App
