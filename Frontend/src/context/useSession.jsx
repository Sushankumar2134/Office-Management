import { useContext } from 'react'
import { AuthContext } from './AuthContext'

/* eslint-disable react-refresh/only-export-components */
export { AuthContext }

export function useSession() {
  const context = useContext(AuthContext)

  if (!context) {
    throw new Error(
      'useSession must be used inside AuthProvider'
    )
  }

  return context
}