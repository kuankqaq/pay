import { FormEvent, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { userLogin } from '../api/user'

export default function UserLoginPage() {
  const navigate = useNavigate()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const onSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setError('')
    setLoading(true)
    try {
      await userLogin(username.trim(), password)
      navigate('/user/dashboard', { replace: true })
    } catch (err: any) {
      setError(err?.message || '登录失败，请重试')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="login-page user-theme">
      <div className="login-card">
        <h1 className="login-title">用户中心登录</h1>
        <p className="login-subtitle">查看积分余额与发起用户转账</p>
        {error && <div className="login-error">{error}</div>}
        <form onSubmit={onSubmit}>
          <div className="form-group">
            <label>用户名</label>
            <input className="form-input" value={username} onChange={e => setUsername(e.target.value)} />
          </div>
          <div className="form-group">
            <label>密码</label>
            <input className="form-input" type="password" value={password} onChange={e => setPassword(e.target.value)} />
          </div>
          <button className="btn btn-primary" disabled={loading} type="submit">{loading ? '登录中...' : '登录'}</button>
        </form>
        <p className="switch-text">还没有账号？<Link to="/user/register">立即注册</Link></p>
      </div>
    </div>
  )
}

