import { Navigate } from 'react-router-dom'
import { useSession } from '../context/useSession'

function ProtectedRoute({ role, children }) {
  const { hasSession, userRole } = useSession()

  if (!hasSession) {
    return <Navigate to="/login" replace />
  }

  if (userRole !== role.toLowerCase()) {
    return <Navigate to="/login" replace />
  }

  return children
}

export default ProtectedRoute