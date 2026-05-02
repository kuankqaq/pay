import { FormEvent, useEffect, useState } from 'react'
import { ArrowRightLeft, Send } from 'lucide-react'
import { createTransfer, getTransfers, getUserAccounts, POINTS_TYPES, PointsType, TransferRecord, UserAccountBalance } from '../api/user'
import { Button, EmptyState, ErrorNotice, Field, Panel, StatusBadge, SuccessNotice } from '../components/ui'
import { formatDateTime, formatPoints } from '../lib/format'

export default function UserDashboardPage() {
  const [accounts, setAccounts] = useState<UserAccountBalance[]>([])
  const [recent, setRecent] = useState<TransferRecord[]>([])
  const [toUserID, setToUserID] = useState('')
  const [pointsType, setPointsType] = useState<PointsType>('points')
  const [amount, setAmount] = useState('')
  const [note, setNote] = useState('')
  const [loading, setLoading] = useState(true)
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')

  const load = async () => {
    const [accountResult, transferResult] = await Promise.all([getUserAccounts(), getTransfers(1, 8)])
    setAccounts(accountResult || [])
    setRecent(transferResult.records || [])
  }

  useEffect(() => {
    load()
      .catch(() => setError('加载账户数据失败'))
      .finally(() => setLoading(false))
  }, [])

  const onTransfer = async (event: FormEvent) => {
    event.preventDefault()
    const parsedAmount = Number.parseInt(amount, 10)
    if (!toUserID.trim() || !pointsType.trim() || Number.isNaN(parsedAmount) || parsedAmount <= 0) {
      setError('请填写收款用户、积分类型和大于 0 的转账金额')
      return
    }

    setError('')
    setSuccess('')
    setSubmitting(true)
    try {
      await createTransfer({ to_user_id: toUserID.trim(), points_type: pointsType, amount: parsedAmount, note: note.trim() || undefined })
      setSuccess('转账成功，账户余额已更新')
      setToUserID('')
      setAmount('')
      setNote('')
      await load()
    } catch (err) {
      setError((err as { message?: string })?.message || '转账失败')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <>
      {error && <ErrorNotice message={error} />}
      {success && <SuccessNotice message={success} />}
      <div className="split-grid">
        <Panel title="账户余额" description={loading ? '正在加载...' : `共 ${accounts.length} 个积分账户`}>
          {accounts.length === 0 && !loading ? (
            <EmptyState title="暂无积分账户" />
          ) : (
            <div className="wallet-grid">
              {accounts.map(account => (
                <article className="wallet-card" key={account.points_type}>
                  <span>{account.points_type.toUpperCase()}</span>
                  <strong>{formatPoints(account.balance)}</strong>
                  <StatusBadge label={`冻结 ${formatPoints(account.frozen_balance)}`} tone="warning" />
                </article>
              ))}
            </div>
          )}
        </Panel>

        <Panel title="发起转账" description="积分转出后会生成账本记录">
          <form className="form-stack" onSubmit={onTransfer}>
            <Field label="收款用户 ID">
              <input value={toUserID} onChange={event => setToUserID(event.target.value)} />
            </Field>
            <Field label="积分类型">
              <select value={pointsType} onChange={event => setPointsType(event.target.value as PointsType)}>
                {POINTS_TYPES.map(type => <option key={type} value={type}>{type}</option>)}
              </select>
            </Field>
            <Field label="金额">
              <input type="number" value={amount} onChange={event => setAmount(event.target.value)} />
            </Field>
            <Field label="备注">
              <input value={note} onChange={event => setNote(event.target.value)} placeholder="可选" />
            </Field>
            <Button tone="primary" icon={Send} loading={submitting} type="submit">确认转账</Button>
          </form>
        </Panel>
      </div>

      <Panel title="最近转账" action={<ArrowRightLeft className="panel-action-icon" />}>
        {recent.length === 0 ? (
          <EmptyState description="暂无转账记录。" />
        ) : (
          <TransferTable records={recent} />
        )}
      </Panel>
    </>
  )
}

export function TransferTable({ records }: { records: TransferRecord[] }) {
  return (
    <div className="table-wrap">
      <table>
        <thead>
          <tr>
            <th>单号</th>
            <th>方向</th>
            <th>对方</th>
            <th>类型</th>
            <th>金额</th>
            <th>备注</th>
            <th>时间</th>
          </tr>
        </thead>
        <tbody>
          {records.map(record => (
            <tr key={record.transfer_no}>
              <td className="mono">{record.transfer_no}</td>
              <td><StatusBadge label={record.direction === 'out' ? '转出' : '转入'} tone={record.direction === 'out' ? 'warning' : 'success'} /></td>
              <td>{record.counterparty}</td>
              <td>{record.points_type}</td>
              <td>{formatPoints(record.amount)}</td>
              <td>{record.note || '-'}</td>
              <td>{formatDateTime(record.created_at)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
