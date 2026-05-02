import { useMemo } from 'react'

export default function UserLoginPage() {
  const error = useMemo(() => new URLSearchParams(window.location.search).get('error') || '', [])

  const startSsoLogin = () => {
    window.location.assign('/api/v1/user/sso/login')
  }

  return (
    <div className="login-page user-theme">
      <div className="login-card">
        <h1 className="login-title">Points account login</h1>
        <p className="login-subtitle">Use internal SSO to confirm your email and enter the points account.</p>
        {error && <div className="login-error">{error}</div>}
        <div className="form-group">
          <button className="btn btn-primary" type="button" onClick={startSsoLogin}>Login with SSO</button>
        </div>
        <p className="switch-text">This only creates a Points Pay session and does not sign you out of SSO.</p>
      </div>
    </div>
  )
}
