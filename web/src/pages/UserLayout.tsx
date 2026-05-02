import { useEffect, useState } from 'react'
import { NavLink, Outlet, useNavigate } from 'react-router-dom'
import { ArrowLeftRight, LayoutDashboard, LogOut, WalletCards } from 'lucide-react'
import { userLogout, userMe, UserProfile } from '../api/user'
import { Button, LoadingBlock } from '../components/ui'

export default function UserLayout() {
  const navigate = useNavigate()
  const [profile, setProfile] = useState<UserProfile | null>(null)

  useEffect(() => {
    userMe().then(setProfile).catch(() => navigate('/user/login', { replace: true }))
  }, [navigate])

  const logout = async () => {
    try {
      await userLogout()
    } finally {
      navigate('/user/login', { replace: true })
    }
  }

  if (!profile) return <LoadingBlock label="正在验证用户身份..." />

  return (
    <div className="user-shell">
      <header className="user-topbar">
        <div className="sidebar-brand">
          <div className="brand-mark">PP</div>
          <div>
            <strong>积分账户中心</strong>
            <span>{profile.username}</span>
          </div>
        </div>
        <nav className="user-tabs">
          <NavLink to="/user/dashboard"><LayoutDashboard className="icon" />账户总览</NavLink>
          <NavLink to="/user/transfers"><ArrowLeftRight className="icon" />转账记录</NavLink>
        </nav>
        <Button icon={LogOut} onClick={logout}>退出</Button>
      </header>
      <main className="user-main">
        <div className="user-heading">
          <WalletCards className="heading-icon" />
          <div>
            <span>Points Wallet</span>
            <h1>账户与积分流转</h1>
          </div>
        </div>
        <Outlet />
      </main>
    </div>
  )
}
