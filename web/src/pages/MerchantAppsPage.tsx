import { FormEvent, useEffect, useState } from 'react'
import { Copy, Pencil, Plus, Power, Save, Trash2, X } from 'lucide-react'
import {
  createMerchantApp,
  CreatedMerchantApp,
  deleteMerchantApp,
  listMerchantApps,
  MerchantApp,
  updateMerchantApp,
  updateMerchantAppStatus,
} from '../api/admin'
import { Button, EmptyState, ErrorNotice, Field, PageHeader, Panel, StatusBadge, SuccessNotice } from '../components/ui'
import { compactId, formatDateTime } from '../lib/format'

type AppForm = {
  app_name: string
  notify_url: string
  return_urls: string
  ip_whitelist: string
  rate_limit_qps: string
}

const emptyForm: AppForm = {
  app_name: '',
  notify_url: '',
  return_urls: '',
  ip_whitelist: '',
  rate_limit_qps: '100',
}

export default function MerchantAppsPage() {
  const [apps, setApps] = useState<MerchantApp[]>([])
  const [loading, setLoading] = useState(false)
  const [saving, setSaving] = useState(false)
  const [busyAppId, setBusyAppId] = useState('')
  const [editingAppId, setEditingAppId] = useState('')
  const [error, setError] = useState('')
  const [created, setCreated] = useState<CreatedMerchantApp | null>(null)
  const [copied, setCopied] = useState('')
  const [form, setForm] = useState<AppForm>(emptyForm)
  const [editForm, setEditForm] = useState<AppForm>(emptyForm)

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
  const joinLines = (values: string[] | null) => (values || []).join('\n')
  const payloadFromForm = (value: AppForm) => ({
    app_name: value.app_name.trim(),
    notify_url: value.notify_url.trim(),
    return_urls: splitLines(value.return_urls),
    ip_whitelist: splitLines(value.ip_whitelist),
    rate_limit_qps: Number(value.rate_limit_qps) || 100,
  })

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    setSaving(true)
    setError('')
    try {
      const app = await createMerchantApp(payloadFromForm(form))
      setCreated(app)
      setForm(emptyForm)
      await load()
    } catch (err) {
      setError((err as { message?: string })?.message || '创建商户应用失败')
    } finally {
      setSaving(false)
    }
  }

  const startEdit = (app: MerchantApp) => {
    setError('')
    setCreated(null)
    setEditingAppId(app.app_id)
    setEditForm({
      app_name: app.app_name || '',
      notify_url: app.notify_url || '',
      return_urls: joinLines(app.return_urls),
      ip_whitelist: joinLines(app.ip_whitelist),
      rate_limit_qps: String(app.rate_limit_qps || 100),
    })
  }

  const saveEdit = async (event: FormEvent, appID: string) => {
    event.preventDefault()
    setBusyAppId(appID)
    setError('')
    try {
      await updateMerchantApp(appID, payloadFromForm(editForm))
      setEditingAppId('')
      await load()
    } catch (err) {
      setError((err as { message?: string })?.message || '更新商户应用失败')
    } finally {
      setBusyAppId('')
    }
  }

  const toggleStatus = async (app: MerchantApp) => {
    setBusyAppId(app.app_id)
    setError('')
    try {
      await updateMerchantAppStatus(app.app_id, app.status === 1 ? 0 : 1)
      await load()
    } catch (err) {
      setError((err as { message?: string })?.message || '应用状态更新失败')
    } finally {
      setBusyAppId('')
    }
  }

  const removeApp = async (app: MerchantApp) => {
    if (!window.confirm(`确认删除商户应用 ${app.app_name || app.app_id}？`)) return
    setBusyAppId(app.app_id)
    setError('')
    try {
      await deleteMerchantApp(app.app_id)
      if (editingAppId === app.app_id) setEditingAppId('')
      await load()
    } catch (err) {
      setError((err as { message?: string })?.message || '删除商户应用失败')
    } finally {
      setBusyAppId('')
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
        <Panel title="新应用创建成功" description="密钥只会在创建后返回，请立即保存。">
          <div className="secret-grid">
            <Secret label="app_id" value={created.app_id} onCopy={copy} />
            <Secret label="app_secret" value={created.app_secret} onCopy={copy} />
            <Secret label="notify_secret" value={created.notify_secret} onCopy={copy} />
          </div>
        </Panel>
      )}

      <div className="split-grid">
        <Panel title="创建应用">
          <AppEditor form={form} setForm={setForm} onSubmit={submit} saving={saving} submitLabel="创建应用" submitIcon={Plus} />
        </Panel>

        <Panel title="应用列表" description={loading ? '正在加载...' : `共 ${apps.length} 个应用`}>
          {apps.length === 0 && !loading ? (
            <EmptyState description="当前还没有商户应用。" />
          ) : (
            <div className="app-list">
              {apps.map(app => {
                const isEditing = editingAppId === app.app_id
                return (
                  <article className="app-item" key={app.app_id}>
                    <div className="app-item-head">
                      <div>
                        <strong>{app.app_name}</strong>
                        <span className="mono">{app.app_id}</span>
                      </div>
                      <StatusBadge label={app.status === 1 ? '启用' : '禁用'} tone={app.status === 1 ? 'success' : 'neutral'} />
                    </div>

                    {isEditing ? (
                      <AppEditor
                        form={editForm}
                        setForm={setEditForm}
                        onSubmit={event => saveEdit(event, app.app_id)}
                        saving={busyAppId === app.app_id}
                        submitLabel="保存修改"
                        submitIcon={Save}
                        secondaryAction={<Button type="button" icon={X} onClick={() => setEditingAppId('')}>取消</Button>}
                      />
                    ) : (
                      <>
                        <div className="app-meta">
                          <span>Notify</span><strong>{app.notify_url || '-'}</strong>
                          <span>Return</span><strong>{(app.return_urls || []).join(', ') || '-'}</strong>
                          <span>IP</span><strong>{(app.ip_whitelist || []).join(', ') || '-'}</strong>
                          <span>QPS</span><strong>{app.rate_limit_qps}</strong>
                          <span>更新时间</span><strong>{formatDateTime(app.updated_at || app.created_at)}</strong>
                        </div>
                        <div className="app-actions">
                          <Button icon={Pencil} onClick={() => startEdit(app)}>编辑</Button>
                          <Button icon={Power} loading={busyAppId === app.app_id} onClick={() => toggleStatus(app)}>
                            {app.status === 1 ? '禁用' : '启用'}
                          </Button>
                          <Button tone="danger" icon={Trash2} loading={busyAppId === app.app_id} onClick={() => removeApp(app)}>
                            删除
                          </Button>
                        </div>
                      </>
                    )}
                  </article>
                )
              })}
            </div>
          )}
        </Panel>
      </div>
    </>
  )
}

function AppEditor({
  form,
  setForm,
  onSubmit,
  saving,
  submitLabel,
  submitIcon,
  secondaryAction,
}: {
  form: AppForm
  setForm: (form: AppForm) => void
  onSubmit: (event: FormEvent) => void
  saving: boolean
  submitLabel: string
  submitIcon: typeof Plus
  secondaryAction?: JSX.Element
}) {
  return (
    <form className="form-stack" onSubmit={onSubmit}>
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
        <input type="number" min="1" value={form.rate_limit_qps} onChange={event => setForm({ ...form, rate_limit_qps: event.target.value })} />
      </Field>
      <div className="form-actions">
        <Button tone="primary" icon={submitIcon} loading={saving} type="submit">{submitLabel}</Button>
        {secondaryAction}
      </div>
    </form>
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
