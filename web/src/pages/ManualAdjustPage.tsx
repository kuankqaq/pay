import { FormEvent, useState } from 'react'
import { Search, ShieldAlert } from 'lucide-react'
import { AccountInfo, getAccount, manualAdjust, POINTS_TYPES } from '../api/admin'
import { PointsType } from '../api/user'
import { Button, EmptyState, ErrorNotice, Field, PageHeader, Panel, StatusBadge, SuccessNotice } from '../components/ui'
import { formatPoints } from '../lib/format'

type AdjustForm = {
  user_id: string
  points_type: PointsType
  amount: string
  reason: string
}

export default function ManualAdjustPage() {
  const [form, setForm] = useState<AdjustForm>({ user_id: '', points_type: 'points', amount: '', reason: '' })
  const [loading, setLoading] = useState(false)
  const [lookupLoading, setLookupLoading] = useState(false)
  const [accounts, setAccounts] = useState<AccountInfo[] | null>(null)
  const [message, setMessage] = useState<{ type: 'success' | 'error'; text: string } | null>(null)

  const showMessage = (type: 'success' | 'error', text: string) => {
    setMessage({ type, text })
    window.setTimeout(() => setMessage(null), 3500)
  }

  const lookup = async () => {
    if (!form.user_id.trim()) return
    setLookupLoading(true)
    try {
      const result = await getAccount(form.user_id.trim())
      setAccounts(result)
      if (result.length === 0) showMessage('error', '未找到该用户的积分账户')
    } catch (err) {
      setAccounts(null)
      showMessage('error', (err as { message?: string })?.message || '账户查询失败')
    } finally {
      setLookupLoading(false)
    }
  }

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    const amount = Number.parseInt(form.amount, 10)
    if (!form.user_id.trim() || !form.points_type.trim() || Number.isNaN(amount) || amount === 0 || !form.reason.trim()) {
      showMessage('error', '请填写用户 ID、积分类型、非零金额和调账原因')
      return
    }

    setLoading(true)
    try {
      await manualAdjust({
        user_id: form.user_id.trim(),
        points_type: form.points_type,
        amount,
        reason: form.reason.trim(),
      })
      showMessage('success', '调账成功，账本记录已写入')
      setForm({ user_id: '', points_type: 'points', amount: '', reason: '' })
      setAccounts(null)
    } catch (err) {
      showMessage('error', (err as { message?: string })?.message || '调账失败')
    } finally {
      setLoading(false)
    }
  }

  return (
    <>
      <PageHeader title="手工调账" description="仅超级管理员可对用户积分进行人工增减，所有操作写入审计日志" />
      {message?.type === 'success' && <SuccessNotice message={message.text} />}
      {message?.type === 'error' && <ErrorNotice message={message.text} />}

      <div className="split-grid">
        <Panel title="调账表单" description="正数增加积分，负数扣减积分">
          <form className="form-stack" onSubmit={submit}>
            <Field label="用户 ID">
              <div className="inline-field">
                <input value={form.user_id} onChange={event => setForm({ ...form, user_id: event.target.value })} placeholder="输入用户 ID" />
                <Button type="button" icon={Search} loading={lookupLoading} onClick={lookup}>查账户</Button>
              </div>
            </Field>
            <Field label="积分类型">
              <select value={form.points_type} onChange={event => setForm({ ...form, points_type: event.target.value as PointsType })}>
                {POINTS_TYPES.map(type => <option key={type} value={type}>{type}</option>)}
              </select>
            </Field>
            <Field label="金额">
              <input type="number" value={form.amount} onChange={event => setForm({ ...form, amount: event.target.value })} placeholder="例如 1000 或 -500" />
            </Field>
            <Field label="调账原因">
              <textarea value={form.reason} onChange={event => setForm({ ...form, reason: event.target.value })} placeholder="请说明业务原因" rows={4} />
            </Field>
            <Button tone="danger" icon={ShieldAlert} loading={loading} type="submit">确认调账</Button>
          </form>
        </Panel>

        <Panel title="账户快照" description="提交前建议先查询当前余额">
          {!accounts ? (
            <EmptyState title="尚未查询账户" description="输入用户 ID 后可查看该用户当前积分账户。" />
          ) : accounts.length === 0 ? (
            <EmptyState title="暂无积分账户" />
          ) : (
            <div className="account-list">
              {accounts.map(account => (
                <div className="account-row" key={account.points_type}>
                  <div>
                    <strong>{account.points_type.toUpperCase()}</strong>
                    <span>用户 {account.user_id}</span>
                  </div>
                  <div>
                    <StatusBadge label={`可用 ${formatPoints(account.balance)}`} tone="success" />
                    <StatusBadge label={`冻结 ${formatPoints(account.frozen_balance)}`} tone="warning" />
                  </div>
                </div>
              ))}
            </div>
          )}
        </Panel>
      </div>
    </>
  )
}
