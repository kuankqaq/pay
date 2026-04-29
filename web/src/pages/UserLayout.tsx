import { useEffect, useState } from 'react'
import { NavLink, Outlet, useNavigate } from 'react-router-dom'
import { userLogout, userMe, UserProfile } from '../api/user'

export default function UserLayout() {
  const navigate = useNavigate()
  const [profile, setProfile] = useState<UserProfile | null>(null)

  useEffect(() => {
    userMe().then(setProfile).catch(() => navigate('/user/login', { replace: true }))
  }, [navigate])

  const logout = async () => {
    try { await userLogout() } catch {}
    navigate('/user/login', { replace: true })
  }

  if (!profile) return <div className="page-loading">Loading...</div>

  return (
    <div className="user-layout">
      <header className="user-header">
        <div>
          <h1>用户积分中心</h1>
          <p>{profile.username}</p>
        </div>
        <div className="user-header-actions">
          <NavLink to="/user/dashboard" className="tab-link">账户总览</NavLink>
          <NavLink to="/user/transfers" className="tab-link">转账记录</NavLink>
          <button className="btn btn-ghost" onClick={logout}>退出</button>
        </div>
      </header>
      <main className="user-main"><Outlet /></main>
    </div>
  )
}

