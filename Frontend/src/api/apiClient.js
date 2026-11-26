import axios from 'axios'

const apiClient = axios.create({
  baseURL: '/api',
  timeout: 15000,
  headers: {
    'Content-Type': 'application/json',
  },
})

apiClient.interceptors.request.use((config) => {
  const token = sessionStorage.getItem('jwt')

  if (token && config.url !== '/login') {
    config.headers.Authorization = `Bearer ${token}`
  }

  return config
})

apiClient.interceptors.response.use(
  (response) => response,

  (error) => {
    if (error.response?.status === 401) {
      sessionStorage.removeItem('jwt')
      sessionStorage.removeItem('user')

      window.dispatchEvent(
        new Event('auth:unauthorized')
      )
    }

    return Promise.reject(error)
  }
)

export default apiClient