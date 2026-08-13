import { createContext, useCallback, useContext, useEffect, useState } from 'react'
import type { ReactNode } from 'react'
import { apiPost, clearToken, getIsGuest, getToken, setIsGuest, setToken } from '../lib/api'
import type { LoginResponse, User } from '../types'

interface AuthContextValue {
  token: string | null
  isAuthenticated: boolean
  isGuest: boolean
  initializing: boolean
  login: (email: string, password: string) => Promise<void>
  signup: (name: string, email: string, password: string) => Promise<void>
  continueAsGuest: () => Promise<void>
  logout: () => Promise<void>
}

const AuthContext = createContext<AuthContextValue | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [token, setTokenState] = useState<string | null>(getToken())
  const [isGuest, setIsGuestState] = useState(getIsGuest())
  const [initializing, setInitializing] = useState(!getToken())

  const continueAsGuest = useCallback(async () => {
    const { token } = await apiPost<LoginResponse>('/guest', {})
    setToken(token)
    setTokenState(token)
    setIsGuest(true)
    setIsGuestState(true)
  }, [])

  // No token yet (first visit, or a cleared session) — drop the visitor into
  // a guest session automatically so the chat page is always usable.
  useEffect(() => {
    if (getToken()) {
      setInitializing(false)
      return
    }
    continueAsGuest().finally(() => setInitializing(false))
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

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
  // rather than stranding the visitor on a login wall.
  const logout = useCallback(async () => {
    clearToken()
    setTokenState(null)
    setIsGuestState(false)
    await continueAsGuest()
  }, [continueAsGuest])

  return (
    <AuthContext.Provider
      value={{
        token,
        isAuthenticated: !!token,
        isGuest,
        initializing,
        login,
        signup,
        continueAsGuest,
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
