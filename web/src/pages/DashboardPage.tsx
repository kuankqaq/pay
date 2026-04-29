import { useState, useEffect } from 'react'
import { useNavigate } from 'react-router-dom'
import { getDashboard, DashboardStats } from '../api/admin'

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

export default function DashboardPage() {
  const navigate = useNavigate()
  const [stats, setStats] = useState<DashboardStats | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    getDashboard()
      .then(setStats)
      .catch(err => setError(err?.message || '加载失败'))
      .finally(() => setLoading(false))
  }, [])

  if (loading) {
    return (
      <div>
        <div className="page-header">
          <h1>管理后台首页</h1>
        </div>
        <p style={{ color: '#718096' }}>加载中...</p>
      </div>
    )
  }

  if (error) {
    return (
      <div>
        <div className="page-header">
          <h1>管理后台首页</h1>
        </div>
        <div className="login-error">{error}</div>
      </div>
    )
  }

  const s = stats!

  return (
    <div>
      <div className="page-header">
        <h1>管理后台首页</h1>
        <p>积分支付系统运行概览</p>
      </div>

      <div className="stat-grid">
        <div className="stat-card">
          <h3>今日订单</h3>
          <div className="stat-value">{s.today_orders.toLocaleString()}</div>
        </div>
        <div className="stat-card">
          <h3>今日交易额</h3>
          <div className="stat-value">{s.today_revenue.toLocaleString()}</div>
        </div>
        <div className="stat-card">
          <h3>待处理订单</h3>
          <div className="stat-value" style={{ color: s.pending_orders > 0 ? '#e53e3e' : '#22543d' }}>
            {s.pending_orders.toLocaleString()}
          </div>
        </div>
        <div className="stat-card">
          <h3>积分账户数</h3>
          <div className="stat-value">{s.total_accounts.toLocaleString()}</div>
        </div>
      </div>

      <div className="card">
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
          <h3 style={{ margin: 0 }}>最近订单</h3>
          <button className="btn btn-primary" style={{ width: 'auto', padding: '6px 16px', fontSize: 13 }}
            onClick={() => navigate('/admin/orders')}>
            查看全部
          </button>
        </div>
        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th>订单号</th>
                <th>商户订单号</th>
                <th>状态</th>
                <th>金额</th>
                <th>积分类型</th>
                <th>模式</th>
                <th>创建时间</th>
              </tr>
            </thead>
            <tbody>
              {s.recent_orders.length === 0 && (
                <tr>
                  <td colSpan={7} style={{ textAlign: 'center', padding: 32, color: '#a0aec0' }}>
                    暂无数据
                  </td>
                </tr>
              )}
              {s.recent_orders.map(o => (
                <tr key={o.order_no} style={{ cursor: 'pointer' }}
                  onClick={() => navigate('/admin/orders')}>
                  <td style={{ fontFamily: 'monospace', fontSize: 13 }}>{o.order_no}</td>
                  <td style={{ fontFamily: 'monospace', fontSize: 13 }}>{o.merchant_order_no}</td>
                  <td>
                    <span className={`status-badge ${statusMap[o.status]?.cls || ''}`}>
                      {statusMap[o.status]?.label || o.status}
                    </span>
                  </td>
                  <td>{o.amount.toLocaleString()}</td>
                  <td>{o.points_type}</td>
                  <td>{o.mode === 'direct' ? '直付' : '担保'}</td>
                  <td style={{ fontSize: 13, color: '#718096' }}>
                    {new Date(o.created_at).toLocaleString('zh-CN')}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>

      <div style={{ display: 'flex', gap: 12, flexWrap: 'wrap' }}>
        <button className="btn btn-primary" style={{ width: 'auto' }}
          onClick={() => navigate('/admin/orders')}>
          订单查询
        </button>
        <button className="btn" style={{ width: 'auto', background: '#764ba2', color: '#fff' }}
          onClick={() => navigate('/admin/audit')}>
          审计日志
        </button>
      </div>
    </div>
  )
}
