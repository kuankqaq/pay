import { FormEvent, useState } from 'react'
import { LockKeyhole, LogIn, User } from 'lucide-react'
import { login } from '../api/admin'
import { AuthShell, Button, ErrorNotice, Field } from '../components/ui'

interface Props {
  onLogin: () => void
}

export default function LoginPage({ onLogin }: Props) {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault()
    if (!username.trim() || !password.trim()) {
      setError('请输入用户名和密码')
      return
    }

    setError('')
    setLoading(true)
    try {
      await login(username.trim(), password)
      onLogin()
    } catch (err) {
      setError(err instanceof Error ? err.message : (err as { message?: string })?.message || '登录失败，请重试')
    } finally {
      setLoading(false)
    }
  }

  return (
    <AuthShell eyebrow="Admin Console" title="Points Pay 管理后台" description="运营、审计和商户接入的统一控制台">
      {error && <ErrorNotice message={error} />}
      <form className="auth-form" onSubmit={handleSubmit}>
        <Field label="用户名">
          <div className="input-with-icon">
            <User className="icon" />
            <input value={username} onChange={event => setUsername(event.target.value)} autoFocus />
          </div>
        </Field>
        <Field label="密码">
          <div className="input-with-icon">
            <LockKeyhole className="icon" />
            <input type="password" value={password} onChange={event => setPassword(event.target.value)} />
          </div>
        </Field>
        <Button tone="primary" icon={LogIn} loading={loading} type="submit">登录后台</Button>
      </form>
    </AuthShell>
  )
}
