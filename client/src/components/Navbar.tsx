import { Link } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'

export function Navbar() {
  const { isGuest, logout } = useAuth()

  return (
    <header className="navbar">
      <span className="brand">Document AI</span>

      <div className="navbar-actions">
        {isGuest ? (
          <>
            <Link to="/login" className="btn-nav btn-nav--ghost">
              Log in
            </Link>
            <Link to="/signup" className="btn-nav btn-nav--primary">
              Sign up
            </Link>
          </>
        ) : (
          <button type="button" className="btn-nav btn-nav--ghost" onClick={logout}>
            Log out
          </button>
        )}
      </div>
    </header>
  )
}
