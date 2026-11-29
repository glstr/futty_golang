import { Link, useLocation } from 'react-router-dom'
import { useEffect, useState } from 'react'
import { onSessionChange, whoamiText } from '../utils/accountSession'
import './Navbar.css'

function Navbar() {
  const location = useLocation()
  const [who, setWho] = useState(whoamiText)

  useEffect(() => onSessionChange(() => setWho(whoamiText())), [])

  return (
    <nav className="navbar">
      <div className="navbar-container">
        <div className="navbar-logo">
          <Link to="/">作品墙</Link>
        </div>
        <ul className="navbar-menu">
          <li className="navbar-item">
            <Link
              to="/"
              className={
                location.pathname === '/' || location.pathname === '/profile'
                  ? 'navbar-link active'
                  : 'navbar-link'
              }
            >
              作品墙
            </Link>
          </li>
          <li className="navbar-item">
            <Link to="/ab" className={location.pathname === '/ab' ? 'navbar-link active' : 'navbar-link'}>
              实验
            </Link>
          </li>
          <li className="navbar-item">
            <Link
              to="/data-display"
              className={location.pathname === '/data-display' ? 'navbar-link active' : 'navbar-link'}
            >
              数据台
            </Link>
          </li>
          {import.meta.env.VITE_ENABLE_BABY !== 'false' && (
            <li className="navbar-item">
              <Link
                to="/baby"
                className={location.pathname === '/baby' ? 'navbar-link active' : 'navbar-link'}
              >
                👶 宝宝手账
              </Link>
            </li>
          )}
          {who && (
            <li className="navbar-item navbar-who" title={who}>
              {who}
            </li>
          )}
        </ul>
      </div>
    </nav>
  )
}

export default Navbar
