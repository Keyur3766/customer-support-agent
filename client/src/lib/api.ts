// Thin wrapper around fetch for the /v1 API. Every response body is wrapped
// in `{ "data": ... }` on success or `{ "error": "..." }` on failure — see
// server/internal/api/json.go.

export class ApiError extends Error {
  status: number

  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL ?? ''

const TOKEN_KEY = 'csa_token'
const IS_GUEST_KEY = 'csa_is_guest'

export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY)
}

export function setToken(token: string) {
  localStorage.setItem(TOKEN_KEY, token)
}

export function clearToken() {
  localStorage.removeItem(TOKEN_KEY)
}

export function getIsGuest(): boolean {
  return localStorage.getItem(IS_GUEST_KEY) === 'true'
}

export function setIsGuest(isGuest: boolean) {
  localStorage.setItem(IS_GUEST_KEY, String(isGuest))
}

// Notified whenever a request comes back 401 (expired/invalid token) so the
// app can clear stale state and drop into a fresh session — see AuthContext.
type UnauthorizedHandler = () => void
let onUnauthorized: UnauthorizedHandler | null = null

export function setUnauthorizedHandler(handler: UnauthorizedHandler | null) {
  onUnauthorized = handler
}

async function unwrap<T>(res: Response): Promise<T> {
  const body = await res.json().catch(() => null)

  if (!res.ok) {
    const message = body?.error ?? `request failed with status ${res.status}`
    if (res.status === 401) onUnauthorized?.()
    throw new ApiError(res.status, message)
  }

  return body?.data as T
}

function authHeaders(): Record<string, string> {
  const token = getToken()
  return token ? { Authorization: `Bearer ${token}` } : {}
}

export async function apiGet<T>(path: string): Promise<T> {
  const res = await fetch(`${API_BASE_URL}/v1${path}`, {
    headers: authHeaders(),
  })

  return unwrap<T>(res)
}

export async function apiPost<T>(path: string, payload: unknown): Promise<T> {
  const res = await fetch(`${API_BASE_URL}/v1${path}`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      ...authHeaders(),
    },
    body: JSON.stringify(payload),
  })

  return unwrap<T>(res)
}

export async function apiUpload<T>(path: string, form: FormData): Promise<T> {
  const res = await fetch(`${API_BASE_URL}/v1${path}`, {
    method: 'POST',
    headers: authHeaders(),
    body: form,
  })

  return unwrap<T>(res)
}
