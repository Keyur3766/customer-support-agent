// Portfolio build: personal login/signup is disabled client-side — only the
// guest session flow is reachable. Code kept (commented) rather than removed.
// import { Link } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'

export function Navbar() {
  const { logout } = useAuth()

  return (
    <header className="navbar">
      <span className="brand">DocLens: AI knowledge retrieval system</span>

      <div className="navbar-actions">
        {/*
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
          <button
            type="button"
            className="btn-nav btn-nav--ghost"
            onClick={logout}
          >
            Log out
          </button>
        )}
        */}
        <button
          type="button"
          className="btn-nav btn-nav--ghost"
          onClick={logout}
        >
          New session
        </button>
      </div>
    </header>
  );
}
