import { useEffect, useState } from 'react'
import { NavLink, Outlet, useNavigate } from 'react-router-dom'
import { BarChart3, ClipboardList, FileClock, Landmark, LogOut, Settings2, ShieldCheck } from 'lucide-react'
import { AdminUser, getCurrentUser, logout } from '../api/admin'
import { Button, LoadingBlock } from '../components/ui'
import { roleLabel } from '../lib/status'

export default function AdminLayout() {
  const [user, setUser] = useState<AdminUser | null>(null)
  const navigate = useNavigate()

  useEffect(() => {
    getCurrentUser().then(setUser).catch(() => navigate('/admin/login', { replace: true }))
  }, [navigate])

  const handleLogout = async () => {
    try {
      await logout()
    } finally {
      navigate('/admin/login', { replace: true })
    }
  }

  if (!user) {
    return <LoadingBlock label="正在验证管理员身份..." />
  }

  const canOperate = user.role === 'super_admin' || user.role === 'operator'
  const isSuperAdmin = user.role === 'super_admin'

  return (
    <div className="admin-shell">
      <aside className="admin-sidebar">
        <div className="sidebar-brand">
          <div className="brand-mark">PP</div>
          <div>
            <strong>Points Pay</strong>
            <span>运营控制台</span>
          </div>
        </div>
        <div className="sidebar-user">
          <ShieldCheck className="icon" />
          <div>
            <strong>{user.username}</strong>
            <span>{roleLabel(user.role)}</span>
          </div>
        </div>
        <nav className="sidebar-nav">
          <NavLink to="/admin" end><BarChart3 className="icon" />运营看板</NavLink>
          <NavLink to="/admin/orders"><ClipboardList className="icon" />订单查询</NavLink>
          {canOperate && <NavLink to="/admin/audit"><FileClock className="icon" />审计日志</NavLink>}
          {canOperate && <NavLink to="/admin/apps"><Landmark className="icon" />商户应用</NavLink>}
          {isSuperAdmin && <NavLink to="/admin/adjust"><Settings2 className="icon" />手工调账</NavLink>}
        </nav>
        <div className="sidebar-footer">
          <Button tone="ghost" icon={LogOut} onClick={handleLogout}>退出登录</Button>
        </div>
      </aside>
      <main className="admin-main">
        <Outlet />
      </main>
    </div>
  )
}
