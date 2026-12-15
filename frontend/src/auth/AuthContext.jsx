import { createContext, useContext, useEffect, useMemo, useState } from 'react'
import { api, setCsrfToken, setUnauthorizedHandler } from '../api/client'

const AuthContext = createContext(null)

function toUser(data) {
  if (!data) return null
  return {
    id: data.id,
    full_name: data.full_name,
    login: data.login,
    role: data.role,
  }
}

export function AuthProvider({ children }) {
  const [user, setUser] = useState(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    setUnauthorizedHandler(() => {
      setUser(null)
      setCsrfToken('')
      if (window.location.pathname !== '/login') {
        window.location.assign('/login')
      }
    })
    let cancelled = false
    api('/api/auth/me')
      .then((data) => {
        if (!cancelled) setUser(toUser(data))
      })
      .catch(() => {
        if (!cancelled) setUser(null)
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [])

  const value = useMemo(
    () => ({
      user,
      loading,
      async login(loginName, password) {
        const data = await api('/api/auth/login', {
          method: 'POST',
          body: { login: loginName, password },
        })
        const next = toUser(data)
        setUser(next)
        return next
      },
      async logout() {
        await api('/api/auth/logout', { method: 'POST' })
        setUser(null)
        setCsrfToken('')
      },
    }),
    [user, loading],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth() {
  const context = useContext(AuthContext)
  if (!context) {
    throw new Error('useAuth используется вне AuthProvider')
  }
  return context
}
