import { createContext, useContext, useEffect, useState, type ReactNode } from 'react'
import { accountApi, watchUnauthorized, type User } from '../api/account'
const KEY = 'gamespace-token'
type AuthState = {
  token: string | null
  user: User | null
  loading: boolean
  error: string
  login: (mode: 'login' | 'register', email: string, password: string) => Promise<void>
  loginWithGoogle: (credential: string) => Promise<void>
  logout: () => void
}
const Context = createContext<AuthState | null>(null)
export function AuthProvider({ children }: { children: ReactNode }) {
  const [token, setToken] = useState<string | null>(() => {
    try {
      return localStorage.getItem(KEY)
    } catch {
      return null
    }
  })
  const [user, setUser] = useState<User | null>(null)
  const [loading, setLoading] = useState(!!token)
  const [error, setError] = useState('')
  useEffect(() => {
    if (!token) {
      setUser(null)
      setLoading(false)
      return
    }
    const controller = new AbortController()
    const stop = watchUnauthorized((rejected) => {
      if (rejected !== token) return
      try {
        if (localStorage.getItem(KEY) === token) localStorage.removeItem(KEY)
      } catch {}
      controller.abort()
      setToken(null)
      setUser(null)
      setError('')
    })
    setLoading(true)
    setError('')
    accountApi
      .me(token, controller.signal)
      .then((result) => {
        if (!controller.signal.aborted) setUser(result.user)
      })
      .catch(() => {
        if (!controller.signal.aborted) setError('Could not restore your session. Refresh to try again.')
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoading(false)
      })
    return () => {
      stop()
      controller.abort()
    }
  }, [token])
  async function login(mode: 'login' | 'register', email: string, password: string) {
    const result = await accountApi.auth(mode, email, password)
    localStorage.setItem(KEY, result.token)
    setUser(result.user)
    setToken(result.token)
    setError('')
  }
  async function loginWithGoogle(credential: string) {
    const result = await accountApi.google(credential)
    localStorage.setItem(KEY, result.token)
    setUser(result.user)
    setToken(result.token)
    setError('')
  }
  function logout() {
    try {
      localStorage.removeItem(KEY)
    } catch {}
    setToken(null)
    setUser(null)
  }
  return (
    <Context.Provider value={{ token, user, loading, error, login, loginWithGoogle, logout }}>
      {children}
    </Context.Provider>
  )
}
export function useAuth() {
  const value = useContext(Context)
  if (!value) throw new Error('AuthProvider missing')
  return value
}
