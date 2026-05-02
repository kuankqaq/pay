import { useMemo } from 'react'
import { LogIn, ShieldCheck } from 'lucide-react'
import { AuthShell, Button, ErrorNotice } from '../components/ui'

export default function UserLoginPage() {
  const error = useMemo(() => new URLSearchParams(window.location.search).get('error') || '', [])

  const startSsoLogin = () => {
    window.location.assign('/api/v1/user/sso/login')
  }

  return (
    <AuthShell
      eyebrow="User Center"
      title="积分账户登录"
      description="通过内部 SSO 确认邮箱后进入积分账户，首次登录会自动创建本地账户。"
      footer={<span>登录态仅用于 Points Pay，不会退出其他业务系统。</span>}
    >
      {error && <ErrorNotice message={error} />}
      <div className="auth-form">
        <div className="sso-assurance">
          <ShieldCheck className="icon" />
          <span>使用 SSO 已验证邮箱匹配本地用户。</span>
        </div>
        <Button tone="primary" icon={LogIn} type="button" onClick={startSsoLogin}>
          通过 SSO 登录
        </Button>
      </div>
    </AuthShell>
  )
}
