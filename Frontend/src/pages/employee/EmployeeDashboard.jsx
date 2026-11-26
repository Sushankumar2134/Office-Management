import { useEffect } from 'react'
import { useNavigate, Navigate } from 'react-router-dom'
import { Icon } from 'lucide-react'
import { useSession } from '@context/useSession'

function EmployeeDashboard() {
  const { hasSession, logout } = useSession()
  const navigate = useNavigate()

  useEffect(() => {
    const handleKeyDown = (e) => {
      if (e.key === 'Escape') {
        e.preventDefault()
        navigate('/login', { replace: true })
      }
    }
    window.addEventListener('keydown', handleKeyDown)
    return () => window.removeEventListener('keydown', handleKeyDown)
  }, [navigate])

  if (!hasSession) {
    return <Navigate to="/login" replace />
  }

  return (
    <div>
      <h2>Employee Dashboard</h2>
      <p>Welcome to the Employee panel</p>
      <button
        onClick={() => {
          logout()
          navigate('/login', { replace: true })
        }}
      >
        <Icon path="log-out" width={16} height={16} /> Logout
      </button>
    </div>
  )
}

export default EmployeeDashboard