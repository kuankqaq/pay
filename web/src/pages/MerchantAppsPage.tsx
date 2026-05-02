import { FormEvent, useEffect, useState } from 'react'
import { Copy, Plus, Power } from 'lucide-react'
import { createMerchantApp, CreatedMerchantApp, listMerchantApps, MerchantApp, updateMerchantAppStatus } from '../api/admin'
import { Button, EmptyState, ErrorNotice, Field, PageHeader, Panel, StatusBadge, SuccessNotice } from '../components/ui'
import { compactId, formatDateTime } from '../lib/format'

export default function MerchantAppsPage() {
  const [apps, setApps] = useState<MerchantApp[]>([])
  const [loading, setLoading] = useState(false)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')
  const [created, setCreated] = useState<CreatedMerchantApp | null>(null)
  const [copied, setCopied] = useState('')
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
      setApps(Array.isArray(result) ? result : [])
    } catch (err) {
      setError((err as { message?: string })?.message || '加载商户应用失败')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load()
  }, [])

  const splitLines = (raw: string) => raw.split(/[\n,]/g).map(item => item.trim()).filter(Boolean)

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    setSaving(true)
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
    } catch (err) {
      setError((err as { message?: string })?.message || '创建商户应用失败')
    } finally {
      setSaving(false)
    }
  }

  const toggleStatus = async (app: MerchantApp) => {
    setError('')
    try {
      await updateMerchantAppStatus(app.app_id, app.status === 1 ? 0 : 1)
      await load()
    } catch (err) {
      setError((err as { message?: string })?.message || '应用状态更新失败')
    }
  }

  const copy = (value: string) => {
    navigator.clipboard.writeText(value).catch(() => undefined)
    setCopied(value)
    window.setTimeout(() => setCopied(''), 1500)
  }

  return (
    <>
      <PageHeader title="商户应用" description="创建和管理 app_id、签名密钥、回调地址与限流配置" />
      {error && <ErrorNotice message={error} />}
      {copied && <SuccessNotice message={`已复制 ${compactId(copied)}`} />}
      {created && (
        <Panel title="新应用创建成功" description="密钥只在创建后返回，请立即保存。">
          <div className="secret-grid">
            <Secret label="app_id" value={created.app_id} onCopy={copy} />
            <Secret label="app_secret" value={created.app_secret} onCopy={copy} />
            <Secret label="notify_secret" value={created.notify_secret} onCopy={copy} />
          </div>
        </Panel>
      )}

      <div className="split-grid">
        <Panel title="创建应用">
          <form className="form-stack" onSubmit={submit}>
            <Field label="应用名称">
              <input value={form.app_name} onChange={event => setForm({ ...form, app_name: event.target.value })} />
            </Field>
            <Field label="通知地址 notify_url">
              <input value={form.notify_url} onChange={event => setForm({ ...form, notify_url: event.target.value })} placeholder="https://example.com/pay/notify" />
            </Field>
            <Field label="回跳白名单 return_urls">
              <textarea value={form.return_urls} onChange={event => setForm({ ...form, return_urls: event.target.value })} rows={3} placeholder="一行一个，或用逗号分隔" />
            </Field>
            <Field label="IP 白名单">
              <textarea value={form.ip_whitelist} onChange={event => setForm({ ...form, ip_whitelist: event.target.value })} rows={3} placeholder="一行一个，或用逗号分隔" />
            </Field>
            <Field label="QPS 限流">
              <input type="number" value={form.rate_limit_qps} onChange={event => setForm({ ...form, rate_limit_qps: event.target.value })} />
            </Field>
            <Button tone="primary" icon={Plus} loading={saving} type="submit">创建应用</Button>
          </form>
        </Panel>

        <Panel title="应用列表" description={loading ? '正在加载...' : `共 ${apps.length} 个应用`}>
          {apps.length === 0 && !loading ? (
            <EmptyState description="当前还没有商户应用。" />
          ) : (
            <div className="app-list">
              {apps.map(app => (
                <article className="app-item" key={app.app_id}>
                  <div className="app-item-head">
                    <div>
                      <strong>{app.app_name}</strong>
                      <span className="mono">{app.app_id}</span>
                    </div>
                    <StatusBadge label={app.status === 1 ? '启用' : '禁用'} tone={app.status === 1 ? 'success' : 'neutral'} />
                  </div>
                  <div className="app-meta">
                    <span>Notify</span><strong>{app.notify_url || '-'}</strong>
                    <span>Return</span><strong>{(app.return_urls || []).join(', ') || '-'}</strong>
                    <span>QPS</span><strong>{app.rate_limit_qps}</strong>
                    <span>更新时间</span><strong>{formatDateTime(app.updated_at || app.created_at)}</strong>
                  </div>
                  <Button icon={Power} onClick={() => toggleStatus(app)}>{app.status === 1 ? '禁用应用' : '启用应用'}</Button>
                </article>
              ))}
            </div>
          )}
        </Panel>
      </div>
    </>
  )
}

function Secret({ label, value, onCopy }: { label: string; value: string; onCopy: (value: string) => void }) {
  return (
    <div className="secret-item">
      <span>{label}</span>
      <code>{value}</code>
      <button className="icon-button" title="复制" onClick={() => onCopy(value)}>
        <Copy />
      </button>
    </div>
  )
}
