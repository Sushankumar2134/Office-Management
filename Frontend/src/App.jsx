import {
  BrowserRouter as Router,
  Routes,
  Route,
  Navigate,
} from 'react-router-dom'

import { useSession } from './context/useSession'
import ProtectedRoute from './components/ProtectedRoute'

import Login from './pages/auth/Login'
import AdminDashboard from './pages/admin/AdminDashboard'
import HRDashboard from './pages/hr/HRDashboard'
import EmployeeDashboard from './pages/employee/EmployeeDashboard'

function App() {
  const { hasSession, userRole } = useSession()

  const dashboardPaths = {
    admin: '/admin/dashboard',
    hr: '/hr/dashboard',
    employee: '/employee/dashboard',
  }

  const homePath = hasSession
    ? dashboardPaths[userRole] || '/login'
    : '/login'

  return (
    <Router>
      <Routes>

        <Route
          path="/"
          element={<Navigate to={homePath} replace />}
        />

        <Route
          path="/login"
          element={
            hasSession && homePath !== '/login'
              ? <Navigate to={homePath} replace />
              : <Login />
          }
        />

        <Route
          path="/admin/dashboard"
          element={
            <ProtectedRoute role="admin">
              <AdminDashboard />
            </ProtectedRoute>
          }
        />

        <Route
          path="/hr/dashboard"
          element={
            <ProtectedRoute role="hr">
              <HRDashboard />
            </ProtectedRoute>
          }
        />

        <Route
          path="/employee/dashboard"
          element={
            <ProtectedRoute role="employee">
              <EmployeeDashboard />
            </ProtectedRoute>
          }
        />

        <Route
          path="*"
          element={<Navigate to={homePath} replace />}
        />

      </Routes>
    </Router>
  )
}

export default App