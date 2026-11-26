import { createContext, useEffect, useState } from 'react'
import {
  login as loginApi,
  getToken,
  getUser,
  setAuth,
  clearAuth,
} from '../api/authApi'

const AuthContext = createContext()

function getValidSession() {
  try {
    const token = getToken()
    const user = getUser()

    if (!token || !user) return null

    const payload = token.split('.')[1]
      .replace(/-/g, '+')
      .replace(/_/g, '/')

    const claims = JSON.parse(atob(payload))
    const role = String(user.role || '').toLowerCase()

    if (
      !claims.exp ||
      claims.exp * 1000 <= Date.now() ||
      !['admin', 'hr', 'employee'].includes(role)
    ) {
      return null
    }

    return {
      user,
      role,
      expiresAt: claims.exp * 1000,
    }
  } catch {
    return null
  }
}

function AuthProvider({ children }) {
  const [session, setSession] = useState(getValidSession)

  const login = async (username, password) => {
    try {
      const data = await loginApi(username, password)

      const role = String(data.role || '').toLowerCase()

      if (
        !data.token ||
        !['admin', 'hr', 'employee'].includes(role)
      ) {
        throw new Error('Invalid authentication response')
      }

      setAuth(data.token, {
        userId: data.user_id,
        username: data.username,
        email: data.email,
        role,
      })

      const validSession = getValidSession()

      if (!validSession) {
        throw new Error('Invalid or expired session')
      }

      setSession(validSession)
    } catch (err) {
      clearAuth()
      setSession(null)

      const status = err.response?.status

      let message = 'Login failed'

      if (status === 401) {
        message = 'Invalid username or password'
      } else if (status === 403) {
        message = 'Access denied'
      } else if (status >= 500) {
        message = 'Server error. Please try again.'
      } else if (!err.response && err.request) {
        message = 'Unable to connect to the server'
      } else {
        message = err.message || message
      }

      throw new Error(message, { cause: err })
    }
  }

  const logout = () => {
    clearAuth()
    setSession(null)
  }

  const resetSession = () => {
    const validSession = getValidSession()

    if (!validSession) {
      clearAuth()
    }

    setSession(validSession)
  }

  useEffect(() => {
    if (!session) {
      clearAuth()
      return
    }

    const timeout = Math.max(
      0,
      session.expiresAt - Date.now()
    )

    const timer = window.setTimeout(() => {
      clearAuth()
      setSession(null)
    }, timeout)

    return () => window.clearTimeout(timer)
  }, [session])

  useEffect(() => {
    const handleUnauthorized = () => {
      clearAuth()
      setSession(null)
    }

    window.addEventListener(
      'auth:unauthorized',
      handleUnauthorized
    )

    return () => {
      window.removeEventListener(
        'auth:unauthorized',
        handleUnauthorized
      )
    }
  }, [])

  return (
    <AuthContext.Provider
      value={{
        hasSession: Boolean(session),
        user: session?.user || null,
        userRole: session?.role || null,
        login,
        logout,
        resetSession,
      }}
    >
      {children}
    </AuthContext.Provider>
  )
}

/* eslint-disable react-refresh/only-export-components */
export { AuthContext }
export default AuthProvider