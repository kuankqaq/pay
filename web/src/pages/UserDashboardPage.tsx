import { FormEvent, useEffect, useState } from 'react'
import { createTransfer, getTransfers, getUserAccounts, TransferRecord, UserAccountBalance } from '../api/user'

export default function UserDashboardPage() {
  const [accounts, setAccounts] = useState<UserAccountBalance[]>([])
  const [recent, setRecent] = useState<TransferRecord[]>([])
  const [toUserID, setToUserID] = useState('')
  const [pointsType, setPointsType] = useState('gold')
  const [amount, setAmount] = useState(0)
  const [note, setNote] = useState('')
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')

  const load = async () => {
    const [a, t] = await Promise.all([getUserAccounts(), getTransfers(1, 8)])
    setAccounts(a)
    setRecent(t.records)
  }
  useEffect(() => { load().catch(() => setError('加载失败')) }, [])

  const onTransfer = async (e: FormEvent) => {
    e.preventDefault()
    setError('')
    setSuccess('')
    try {
      await createTransfer({ to_user_id: toUserID.trim(), points_type: pointsType, amount, note })
      setSuccess('转账成功')
      setToUserID('')
      setAmount(0)
      setNote('')
      await load()
    } catch (err: any) {
      setError(err?.message || '转账失败')
    }
  }

  return (
    <div className="user-grid">
      <section className="card">
        <h3>账户余额</h3>
        <div className="account-grid">
          {accounts.length === 0 && <p className="muted">暂无积分账户</p>}
          {accounts.map(a => (
            <div key={a.points_type} className="account-tile">
              <strong>{a.points_type.toUpperCase()}</strong>
              <div>{a.balance.toLocaleString()}</div>
              <small>冻结 {a.frozen_balance.toLocaleString()}</small>
            </div>
          ))}
        </div>
      </section>
      <section className="card">
        <h3>发起转账</h3>
        {error && <div className="login-error">{error}</div>}
        {success && <div className="toast-success inline-toast">{success}</div>}
        <form className="transfer-form" onSubmit={onTransfer}>
          <input className="form-input" placeholder="收款用户名" value={toUserID} onChange={e => setToUserID(e.target.value)} />
          <input className="form-input" placeholder="积分类型，如 gold" value={pointsType} onChange={e => setPointsType(e.target.value)} />
          <input className="form-input" type="number" placeholder="金额" value={amount || ''} onChange={e => setAmount(Number(e.target.value))} />
          <input className="form-input" placeholder="备注（可选）" value={note} onChange={e => setNote(e.target.value)} />
          <button className="btn btn-primary" type="submit">确认转账</button>
        </form>
      </section>
      <section className="card user-span-2">
        <h3>最近转账</h3>
        <div className="table-wrap">
          <table>
            <thead><tr><th>单号</th><th>方向</th><th>对方</th><th>类型</th><th>金额</th><th>时间</th></tr></thead>
            <tbody>
              {recent.map(r => (
                <tr key={r.transfer_no}>
                  <td>{r.transfer_no}</td>
                  <td>{r.direction === 'out' ? '转出' : '转入'}</td>
                  <td>{r.counterparty}</td>
                  <td>{r.points_type}</td>
                  <td>{r.amount.toLocaleString()}</td>
                  <td>{new Date(r.created_at).toLocaleString('zh-CN')}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>
    </div>
  )
}

