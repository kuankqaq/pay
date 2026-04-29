import { FormEvent, useEffect, useState } from 'react'
import { createMerchantApp, CreatedMerchantApp, listMerchantApps, MerchantApp, updateMerchantAppStatus } from '../api/admin'

export default function MerchantAppsPage() {
  const [apps, setApps] = useState<MerchantApp[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [created, setCreated] = useState<CreatedMerchantApp | null>(null)
  const [form, setForm] = useState({
    app_name: '',
    notify_url: '',
    return_urls: '',
    ip_whitelist: '',
    rate_limit_qps: '100',
  })

  const load = async () => {
    setLoading(true)
    setError('')
    try {
      const result = await listMerchantApps()
      setApps(result || [])
    } catch (err: any) {
      setError(err?.message || '加载失败')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load()
  }, [])

  const splitLines = (raw: string) => raw
    .split(/[\n,]/g)
    .map(v => v.trim())
    .filter(Boolean)

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    setError('')
    try {
      const app = await createMerchantApp({
        app_name: form.app_name.trim(),
        notify_url: form.notify_url.trim(),
        return_urls: splitLines(form.return_urls),
        ip_whitelist: splitLines(form.ip_whitelist),
        rate_limit_qps: Number(form.rate_limit_qps) || 100,
      })
      setCreated(app)
      setForm({ app_name: '', notify_url: '', return_urls: '', ip_whitelist: '', rate_limit_qps: '100' })
      await load()
    } catch (err: any) {
      setError(err?.message || '创建失败')
    }
  }

  const toggleStatus = async (app: MerchantApp) => {
    try {
      await updateMerchantAppStatus(app.app_id, app.status === 1 ? 0 : 1)
      await load()
    } catch (err: any) {
      setError(err?.message || '状态更新失败')
    }
  }

  return (
    <div>
      <div className="page-header">
        <h1>商户应用管理</h1>
        <p>创建和管理 app_id、签名密钥与回调配置</p>
      </div>

      {error && <div className="login-error">{error}</div>}
      {created && (
        <div className="card">
          <h3>新应用创建成功（请立即保存密钥）</h3>
          <p><strong>app_id:</strong> {created.app_id}</p>
          <p><strong>app_secret:</strong> <code>{created.app_secret}</code></p>
          <p><strong>notify_secret:</strong> <code>{created.notify_secret}</code></p>
        </div>
      )}

      <div className="card">
        <h3>创建新应用</h3>
        <form onSubmit={submit} style={{ display: 'grid', gap: 12 }}>
          <input className="form-input" placeholder="应用名称" value={form.app_name} onChange={e => setForm({ ...form, app_name: e.target.value })} />
          <input className="form-input" placeholder="通知地址 notify_url" value={form.notify_url} onChange={e => setForm({ ...form, notify_url: e.target.value })} />
          <textarea className="form-input" placeholder="回跳白名单 return_urls（一行一个域名，或逗号分隔）" value={form.return_urls} onChange={e => setForm({ ...form, return_urls: e.target.value })} />
          <textarea className="form-input" placeholder="IP 白名单（一行一个，或逗号分隔）" value={form.ip_whitelist} onChange={e => setForm({ ...form, ip_whitelist: e.target.value })} />
          <input className="form-input" type="number" placeholder="QPS 限流" value={form.rate_limit_qps} onChange={e => setForm({ ...form, rate_limit_qps: e.target.value })} />
          <button className="btn btn-primary" type="submit">创建应用</button>
        </form>
      </div>

      <div className="card">
        <h3>应用列表</h3>
        {loading ? <p>加载中...</p> : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>app_id</th>
                  <th>应用名称</th>
                  <th>状态</th>
                  <th>notify_url</th>
                  <th>return_urls</th>
                  <th>QPS</th>
                  <th>操作</th>
                </tr>
              </thead>
              <tbody>
                {apps.map(app => (
                  <tr key={app.app_id}>
                    <td>{app.app_id}</td>
                    <td>{app.app_name}</td>
                    <td>{app.status === 1 ? '启用' : '禁用'}</td>
                    <td>{app.notify_url}</td>
                    <td>{(app.return_urls || []).join(', ') || '-'}</td>
                    <td>{app.rate_limit_qps}</td>
                    <td>
                      <button className="btn btn-inline" onClick={() => toggleStatus(app)}>
                        {app.status === 1 ? '禁用' : '启用'}
                      </button>
                    </td>
                  </tr>
                ))}
                {apps.length === 0 && (
                  <tr>
                    <td colSpan={7} style={{ textAlign: 'center', padding: 18, color: '#94a3b8' }}>暂无应用</td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  )
}
