import { createContext, useCallback, useContext, useEffect, useState } from 'react'
import type { ReactNode } from 'react'
import { apiPost, ApiError, clearToken, getIsGuest, getToken, setIsGuest, setToken } from '../lib/api'
import type { LoginResponse, User } from '../types'

interface AuthContextValue {
  token: string | null
  isAuthenticated: boolean
  isGuest: boolean
  initializing: boolean
  initError: string | null
  login: (email: string, password: string) => Promise<void>
  signup: (name: string, email: string, password: string) => Promise<void>
  continueAsGuest: () => Promise<void>
  retryGuestSession: () => void
  logout: () => Promise<void>
}

const AuthContext = createContext<AuthContextValue | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [token, setTokenState] = useState<string | null>(getToken())
  const [isGuest, setIsGuestState] = useState(getIsGuest())
  const [initializing, setInitializing] = useState(!getToken())
  const [initError, setInitError] = useState<string | null>(null)

  const continueAsGuest = useCallback(async () => {
    const { token } = await apiPost<LoginResponse>('/guest', {})
    setToken(token)
    setTokenState(token)
    setIsGuest(true)
    setIsGuestState(true)
  }, [])

  // Wraps continueAsGuest with error handling so callers that can't
  // themselves await/catch (a useEffect on mount, a plain onClick) never
  // produce an uncaught rejection — that would be silent and leave the
  // visitor stuck on a blank, unauthenticated page with no explanation.
  const attemptGuestSession = useCallback(() => {
    setInitError(null)
    return continueAsGuest()
      .catch((err) => {
        setInitError(err instanceof ApiError ? err.message : 'Could not start a session')
      })
      .finally(() => setInitializing(false))
  }, [continueAsGuest])

  // No token yet (first visit, or a cleared session) — drop the visitor into
  // a guest session automatically so the chat page is always usable.
  useEffect(() => {
    if (getToken()) {
      setInitializing(false)
      return
    }
    attemptGuestSession()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const retryGuestSession = useCallback(() => {
    setInitializing(true)
    attemptGuestSession()
  }, [attemptGuestSession])

  const login = useCallback(async (email: string, password: string) => {
    const { token } = await apiPost<LoginResponse>('/login', { email, password })
    setToken(token)
    setTokenState(token)
    setIsGuest(false)
    setIsGuestState(false)
  }, [])

  const signup = useCallback(async (name: string, email: string, password: string) => {
    await apiPost<User>('/signup', { name, email, password })
    await login(email, password)
  }, [login])

  // Logging out of a real account drops back into a fresh guest session
  // rather than stranding the visitor on a login wall. If the new guest
  // session can't be created (e.g. rate limited), fall back to the same
  // "no session" error screen the initial bootstrap uses instead of leaving
  // the visitor logged out with no explanation.
  const logout = useCallback(async () => {
    clearToken()
    setTokenState(null)
    setIsGuestState(false)
    try {
      await continueAsGuest()
    } catch (err) {
      setInitError(err instanceof ApiError ? err.message : 'Could not start a session')
    }
  }, [continueAsGuest])

  return (
    <AuthContext.Provider
      value={{
        token,
        isAuthenticated: !!token,
        isGuest,
        initializing,
        initError,
        login,
        signup,
        continueAsGuest,
        retryGuestSession,
        logout,
      }}
    >
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used within AuthProvider')
  return ctx
}
