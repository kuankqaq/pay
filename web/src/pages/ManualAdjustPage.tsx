import { useState } from 'react'
import { manualAdjust, getAccount, AccountInfo } from '../api/admin'

export default function ManualAdjustPage() {
  const [form, setForm] = useState({ user_id: '', points_type: '', amount: '', reason: '' })
  const [loading, setLoading] = useState(false)
  const [toast, setToast] = useState<{ type: 'success' | 'error'; msg: string } | null>(null)
  const [accounts, setAccounts] = useState<AccountInfo[] | null>(null)
  const [lookupLoading, setLookupLoading] = useState(false)

  const showToast = (type: 'success' | 'error', msg: string) => {
    setToast({ type, msg })
    setTimeout(() => setToast(null), 3500)
  }

  const handleLookup = async () => {
    if (!form.user_id.trim()) return
    setLookupLoading(true)
    try {
      const result = await getAccount(form.user_id.trim())
      setAccounts(result)
      if (result.length === 0) {
        showToast('error', '未找到该用户的积分账户')
      }
    } catch (err: any) {
      showToast('error', err?.message || '查询失败')
      setAccounts(null)
    } finally {
      setLookupLoading(false)
    }
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    const amount = parseInt(form.amount)
    if (!form.user_id.trim() || !form.points_type.trim() || isNaN(amount) || amount === 0 || !form.reason.trim()) {
      showToast('error', '请填写所有必填字段')
      return
    }

    setLoading(true)
    try {
      await manualAdjust({
        user_id: form.user_id.trim(),
        points_type: form.points_type.trim(),
        amount,
        reason: form.reason.trim(),
      })
      showToast('success', '调账成功')
      setForm({ user_id: '', points_type: '', amount: '', reason: '' })
      setAccounts(null)
    } catch (err: any) {
      showToast('error', err?.message || '调账失败')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div>
      {toast && (
        <div className={`toast ${toast.type === 'success' ? 'toast-success' : 'toast-error'}`}>
          {toast.msg}
        </div>
      )}

      <div className="page-header">
        <h1>手动调账</h1>
        <p>超级管理员可手动调整用户积分余额（正数=增加，负数=扣减）</p>
      </div>

      <div className="card">
        <form onSubmit={handleSubmit}>
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16 }}>
            <div className="form-group">
              <label>用户ID *</label>
              <div style={{ display: 'flex', gap: 8 }}>
                <input
                  className="form-input"
                  value={form.user_id}
                  onChange={e => setForm({ ...form, user_id: e.target.value })}
                  placeholder="输入用户ID"
                />
                <button type="button" className="btn" style={{ width: 'auto', padding: '10px 16px', background: '#718096', color: '#fff' }}
                  onClick={handleLookup} disabled={lookupLoading}>
                  {lookupLoading ? '查询中...' : '查账户'}
                </button>
              </div>
            </div>
            <div className="form-group">
              <label>积分类型 *</label>
              <input
                className="form-input"
                value={form.points_type}
                onChange={e => setForm({ ...form, points_type: e.target.value })}
                placeholder="例如: gold, points, credits"
              />
            </div>
            <div className="form-group">
              <label>金额（正数增加 / 负数扣减）*</label>
              <input
                className="form-input"
                type="number"
                value={form.amount}
                onChange={e => setForm({ ...form, amount: e.target.value })}
                placeholder="例如: 1000 或 -500"
              />
            </div>
            <div className="form-group">
              <label>调账原因 *</label>
              <input
                className="form-input"
                value={form.reason}
                onChange={e => setForm({ ...form, reason: e.target.value })}
                placeholder="简述调账原因"
              />
            </div>
          </div>

          {accounts && accounts.length > 0 && (
            <div style={{ marginTop: 16, background: '#f7fafc', borderRadius: 8, padding: 16 }}>
              <h4 style={{ marginBottom: 10, fontSize: 14, color: '#4a5568' }}>
                用户 {form.user_id} 的积分账户
              </h4>
              <table style={{ fontSize: 13 }}>
                <thead>
                  <tr>
                    <th>积分类型</th>
                    <th>可用余额</th>
                    <th>冻结余额</th>
                  </tr>
                </thead>
                <tbody>
                  {accounts.map(a => (
                    <tr key={a.points_type}>
                      <td>{a.points_type}</td>
                      <td>{a.balance.toLocaleString()}</td>
                      <td>{a.frozen_balance.toLocaleString()}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}

          <div style={{ marginTop: 20 }}>
            <button className="btn btn-danger" type="submit" disabled={loading}
              style={{ width: 'auto', minWidth: 140 }}>
              {loading ? '处理中...' : '确认调账'}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
