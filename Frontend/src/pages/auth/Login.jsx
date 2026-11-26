import { useState } from 'react'
import { Building2, UserRound, Lock, Eye, EyeOff } from 'lucide-react'
import { useSession } from '../../context/useSession'
import './Login.css'

function Login() {
  const { login } = useSession()

  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [showPassword, setShowPassword] = useState(false)
  const [showUsername, setShowUsername] = useState(false)
  const [error, setError] = useState('')
  const [isLoading, setIsLoading] = useState(false)

  const handleSubmit = async (e) => {
    e.preventDefault()
    setError('')

    if (!username.trim()) {
      setError('Username is required')
      return
    }

    if (!password) {
      setError('Password is required')
      return
    }

    setIsLoading(true)

    try {
      await login(username.trim(), password)
    } catch (err) {
      setError(err.message || 'Login failed')
    } finally {
      setIsLoading(false)
    }
  }

  return (
    <div className="login-page">
      <form className="login-card" onSubmit={handleSubmit}>

        <div className="login-logo">
          <Building2 size={30} />
        </div>

        <h2>Office Management System</h2>

        <div className="form-group">
  <label htmlFor="username">Username</label>

  <div className="input-wrapper">
    <UserRound className="input-icon" size={19} />

    <input
      id="username"
      type={showUsername ? 'text' : 'password'}
      placeholder="Username"
      value={username}
      onChange={(e) => setUsername(e.target.value)}
      autoComplete="username"
      required
    />

    <button
      type="button"
      className="password-toggle"
      onClick={() => setShowUsername(!showUsername)}
      aria-label={showUsername ? 'Hide username' : 'Show username'}
    >
      {showUsername ? (
        <EyeOff size={19} />
      ) : (
        <Eye size={19} />
      )}
    </button>
  </div>
</div>

        <div className="form-group">
          <label htmlFor="password">Password</label>

          <div className="input-wrapper">
            <Lock className="input-icon" size={19} />

            <input
              id="password"
              type={showPassword ? 'text' : 'password'}
              placeholder="Password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              autoComplete="current-password"
              required
            />

            <button
              type="button"
              className="password-toggle"
              onClick={() => setShowPassword(!showPassword)}
              aria-label={showPassword ? 'Hide password' : 'Show password'}
            >
              {showPassword ? (
                <EyeOff size={19} />
              ) : (
                <Eye size={19} />
              )}
            </button>
          </div>
        </div>

        <button
          className="login-button"
          type="submit"
          disabled={isLoading}
        >
          {isLoading ? 'Logging in...' : 'Login'}
        </button>

        {error && (
          <p className="error-message" role="alert">
            {error}
          </p>
        )}

      </form>
    </div>
  )
}

export default Login