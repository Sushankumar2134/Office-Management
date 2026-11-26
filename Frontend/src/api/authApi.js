import apiClient from './apiClient'

export async function login(username, password) {
  const response = await apiClient.post('/login', { username, password })
  return response.data
}

export function getToken() {
  if (typeof sessionStorage !== 'undefined') {
    return sessionStorage.getItem('jwt')
  }
  return null
}

export function getUser() {
  if (typeof sessionStorage !== 'undefined') {
    const userStr = sessionStorage.getItem('user')
    return userStr ? JSON.parse(userStr) : null
  }
  return null
}

export function setAuth(token, user) {
  if (typeof sessionStorage !== 'undefined') {
    sessionStorage.setItem('jwt', token)
    sessionStorage.setItem('user', JSON.stringify(user))
  }
}

export function clearAuth() {
  if (typeof sessionStorage !== 'undefined') {
    sessionStorage.removeItem('jwt')
    sessionStorage.removeItem('user')
  }
}