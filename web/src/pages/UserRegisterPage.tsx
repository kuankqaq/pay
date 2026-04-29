import { FormEvent, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { userRegister } from '../api/user'

export default function UserRegisterPage() {
  const navigate = useNavigate()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [confirm, setConfirm] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const onSubmit = async (e: FormEvent) => {
    e.preventDefault()
    if (password !== confirm) {
      setError('两次密码输入不一致')
      return
    }
    setLoading(true)
    setError('')
    try {
      await userRegister(username.trim(), password)
      navigate('/user/login', { replace: true })
    } catch (err: any) {
      setError(err?.message || '注册失败，请重试')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="login-page user-theme">
      <div className="login-card">
        <h1 className="login-title">创建用户账号</h1>
        <p className="login-subtitle">账号创建后可进行积分互转</p>
        {error && <div className="login-error">{error}</div>}
        <form onSubmit={onSubmit}>
          <div className="form-group">
            <label>用户名</label>
            <input className="form-input" value={username} onChange={e => setUsername(e.target.value)} />
          </div>
          <div className="form-group">
            <label>密码（至少 8 位）</label>
            <input className="form-input" type="password" value={password} onChange={e => setPassword(e.target.value)} />
          </div>
          <div className="form-group">
            <label>确认密码</label>
            <input className="form-input" type="password" value={confirm} onChange={e => setConfirm(e.target.value)} />
          </div>
          <button className="btn btn-primary" disabled={loading} type="submit">{loading ? '注册中...' : '注册'}</button>
        </form>
        <p className="switch-text">已有账号？<Link to="/user/login">去登录</Link></p>
      </div>
    </div>
  )
}

