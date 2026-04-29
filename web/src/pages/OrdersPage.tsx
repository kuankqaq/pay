import { useState, useEffect } from 'react'
import { searchOrders, OrderRecord } from '../api/admin'

const statusMap: Record<string, { label: string; cls: string }> = {
  pending:    { label: '待支付', cls: 'status-pending' },
  paid:       { label: '已支付', cls: 'status-paid' },
  expired:    { label: '已过期', cls: 'status-expired' },
  cancelled:  { label: '已取消', cls: 'status-cancelled' },
  capturing:  { label: '担保中', cls: 'status-pending' },
  captured:   { label: '已结算', cls: 'status-paid' },
  refunded:   { label: '已退款', cls: 'status-cancelled' },
  part_refund:{ label: '部分退款', cls: 'status-pending' },
}

function fmtTime(t: string | null) {
  if (!t) return '-'
  return new Date(t).toLocaleString('zh-CN')
}

function tryJSON(raw: string) {
  try {
    return JSON.stringify(JSON.parse(raw), null, 2)
  } catch {
    return raw || '-'
  }
}

export default function OrdersPage() {
  const [orders, setOrders] = useState<OrderRecord[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [filters, setFilters] = useState({ app_id: '', user_id: '', status: '' })
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [expanded, setExpanded] = useState<Set<string>>(new Set())
  const [copied, setCopied] = useState('')

  const loadOrders = async (p: number) => {
    setLoading(true)
    setError('')
    try {
      const result = await searchOrders({ ...filters, page: p, size: 20 })
      setOrders(result.records)
      setTotal(result.total)
      setPage(result.page)
    } catch (err: any) {
      setError(err?.message || '加载失败')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    loadOrders(1)
  }, [])

  const handleSearch = (e: React.FormEvent) => {
    e.preventDefault()
    loadOrders(1)
  }

  const toggleExpand = (orderNo: string) => {
    const next = new Set(expanded)
    next.has(orderNo) ? next.delete(orderNo) : next.add(orderNo)
    setExpanded(next)
  }

  const doCopy = (text: string) => {
    navigator.clipboard.writeText(text).catch(() => {})
    setCopied(text)
    setTimeout(() => setCopied(''), 1500)
  }

  const totalPages = Math.ceil(total / 20)

  return (
    <div>
      <div className="page-header">
        <h1>订单查询</h1>
        <p>查询和管理所有支付订单</p>
      </div>

      <div className="card">
        <form className="filter-bar" onSubmit={handleSearch}>
          <div className="form-group">
            <label>应用ID</label>
            <input
              className="form-input"
              value={filters.app_id}
              onChange={e => setFilters({ ...filters, app_id: e.target.value })}
              placeholder="app_id"
            />
          </div>
          <div className="form-group">
            <label>用户ID</label>
            <input
              className="form-input"
              value={filters.user_id}
              onChange={e => setFilters({ ...filters, user_id: e.target.value })}
              placeholder="user_id"
            />
          </div>
          <div className="form-group">
            <label>状态</label>
            <select
              className="form-input"
              value={filters.status}
              onChange={e => setFilters({ ...filters, status: e.target.value })}
            >
              <option value="">全部</option>
              <option value="pending">待支付</option>
              <option value="paid">已支付</option>
              <option value="expired">已过期</option>
              <option value="cancelled">已取消</option>
              <option value="capturing">担保中</option>
              <option value="captured">已结算</option>
              <option value="refunded">已退款</option>
            </select>
          </div>
          <button className="btn btn-primary" type="submit" disabled={loading}>
            {loading ? '查询中...' : '查询'}
          </button>
        </form>
      </div>

      {error && <div className="login-error">{error}</div>}

      <div className="card">
        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th style={{ width: 30 }}></th>
                <th>订单号</th>
                <th>商户订单号</th>
                <th>状态</th>
                <th>金额</th>
                <th>积分类型</th>
                <th>主题</th>
                <th>模式</th>
                <th>创建时间</th>
              </tr>
            </thead>
            <tbody>
              {orders.length === 0 && !loading && (
                <tr>
                  <td colSpan={9} style={{ textAlign: 'center', padding: 32, color: '#a0aec0' }}>
                    暂无数据
                  </td>
                </tr>
              )}
              {orders.map(o => (
                <tr key={o.order_no} onClick={() => toggleExpand(o.order_no)}
                  style={{ cursor: 'pointer', background: expanded.has(o.order_no) ? '#f7fafc' : undefined }}>
                  <td style={{ color: '#a0aec0' }}>{expanded.has(o.order_no) ? '▼' : '▶'}</td>
                  <td style={{ fontFamily: 'monospace', fontSize: 13 }}>
                    <span
                      style={{ cursor: 'pointer', userSelect: 'all' }}
                      title="点击复制"
                      onClick={e => { e.stopPropagation(); doCopy(o.order_no) }}
                    >
                      {o.order_no}
                    </span>
                    {copied === o.order_no && (
                      <span style={{ marginLeft: 6, fontSize: 11, color: '#38a169' }}>已复制</span>
                    )}
                  </td>
                  <td style={{ fontFamily: 'monospace', fontSize: 13 }}>{o.merchant_order_no}</td>
                  <td>
                    <span className={`status-badge ${statusMap[o.status]?.cls || ''}`}>
                      {statusMap[o.status]?.label || o.status}
                    </span>
                  </td>
                  <td>{o.amount.toLocaleString()}</td>
                  <td>{o.points_type}</td>
                  <td style={{ maxWidth: 200, overflow: 'hidden', textOverflow: 'ellipsis' }}>
                    {o.subject}
                  </td>
                  <td>{o.mode === 'direct' ? '直付' : '担保'}</td>
                  <td style={{ fontSize: 13, color: '#718096' }}>
                    {fmtTime(o.created_at)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        {orders.map(o => expanded.has(o.order_no) && (
          <div key={o.order_no + '-detail'} style={{
            background: '#f7fafc',
            border: '1px solid #e2e8f0',
            borderRadius: 8,
            padding: 20,
            marginTop: 12
          }}>
            <h4 style={{ marginBottom: 12, fontSize: 15 }}>订单详情 — {o.order_no}</h4>
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(240px, 1fr))', gap: 12, fontSize: 14 }}>
              <div><strong>订单号:</strong> {o.order_no}</div>
              <div><strong>商户订单号:</strong> {o.merchant_order_no}</div>
              <div><strong>状态:</strong> <span className={`status-badge ${statusMap[o.status]?.cls || ''}`}>{statusMap[o.status]?.label || o.status}</span></div>
              <div><strong>金额:</strong> {o.amount.toLocaleString()}</div>
              <div><strong>积分类型:</strong> {o.points_type}</div>
              <div><strong>模式:</strong> {o.mode === 'direct' ? '直接支付' : '担保支付'}</div>
              <div><strong>主题:</strong> {o.subject}</div>
              <div><strong>描述:</strong> {o.body || '-'}</div>
              <div><strong>创建时间:</strong> {fmtTime(o.created_at)}</div>
              <div><strong>支付时间:</strong> {fmtTime(o.paid_at)}</div>
              <div><strong>取消时间:</strong> {fmtTime(o.cancelled_at)}</div>
              <div><strong>过期时间:</strong> {fmtTime(o.expired_at)}</div>
            </div>
            {o.metadata && (
              <div style={{ marginTop: 12 }}>
                <strong style={{ fontSize: 14 }}>元数据:</strong>
                <pre style={{ background: '#edf2f7', padding: 10, borderRadius: 6, fontSize: 12, marginTop: 4, overflow: 'auto', maxHeight: 200 }}>
                  {tryJSON(o.metadata)}
                </pre>
              </div>
            )}
          </div>
        ))}

        {totalPages > 1 && (
          <div className="pagination">
            <button disabled={page <= 1} onClick={() => loadOrders(page - 1)}>上一页</button>
            <span>第 {page} / {totalPages} 页（共 {total} 条）</span>
            <button disabled={page >= totalPages} onClick={() => loadOrders(page + 1)}>下一页</button>
          </div>
        )}
      </div>
    </div>
  )
}
