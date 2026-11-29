import { Link, useLocation } from 'react-router-dom'

export default function TabBar() {
  const { pathname } = useLocation()
  return (
    <nav className="tabbar" aria-label="主导航">
      <Link className={pathname === '/' ? 'on' : ''} to="/">
        首页
      </Link>
      <Link className={pathname === '/me' ? 'on' : ''} to="/me">
        我的
      </Link>
    </nav>
  )
}
