import { useEffect, useState } from 'react'
import { ArrowRight, Clock3, Landmark, LucideIcon, ReceiptText, UsersRound } from 'lucide-react'
import { useNavigate } from 'react-router-dom'
import { DashboardStats, getDashboard } from '../api/admin'
import { Button, EmptyState, ErrorNotice, LoadingBlock, PageHeader, Panel, StatusBadge } from '../components/ui'
import { formatDateTime, formatPoints } from '../lib/format'
import { paymentModeLabel, statusMeta } from '../lib/status'

export default function DashboardPage() {
  const navigate = useNavigate()
  const [stats, setStats] = useState<DashboardStats | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    getDashboard()
      .then(setStats)
      .catch(err => setError((err as { message?: string })?.message || '加载运营看板失败'))
      .finally(() => setLoading(false))
  }, [])

  if (loading) return <LoadingBlock label="正在加载运营看板..." />
  if (error) return <ErrorNotice message={error} />
  if (!stats) return <EmptyState title="暂无看板数据" />

  return (
    <>
      <PageHeader title="运营看板" description="积分支付系统的交易、订单和账户概览" />
      <div className="metric-grid">
        <Metric title="今日订单" value={formatPoints(stats.today_orders)} icon={ReceiptText} />
        <Metric title="今日交易额" value={formatPoints(stats.today_revenue)} icon={Landmark} />
        <Metric title="待处理订单" value={formatPoints(stats.pending_orders)} icon={Clock3} alert={stats.pending_orders > 0} />
        <Metric title="积分账户" value={formatPoints(stats.total_accounts)} icon={UsersRound} />
      </div>

      <Panel
        title="最近订单"
        description="最新支付订单和状态流转"
        action={<Button icon={ArrowRight} onClick={() => navigate('/admin/orders')}>查看全部</Button>}
      >
        {stats.recent_orders.length === 0 ? (
          <EmptyState description="当前还没有订单记录。" />
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>订单号</th>
                  <th>商户订单号</th>
                  <th>状态</th>
                  <th>积分</th>
                  <th>类型</th>
                  <th>模式</th>
                  <th>创建时间</th>
                </tr>
              </thead>
              <tbody>
                {stats.recent_orders.map(order => {
                  const status = statusMeta(order.status)
                  return (
                    <tr key={order.order_no} className="clickable-row" onClick={() => navigate('/admin/orders')}>
                      <td className="mono">{order.order_no}</td>
                      <td className="mono">{order.merchant_order_no}</td>
                      <td><StatusBadge label={status.label} tone={status.tone} /></td>
                      <td>{formatPoints(order.amount)}</td>
                      <td>{order.points_type}</td>
                      <td>{paymentModeLabel(order.mode)}</td>
                      <td>{formatDateTime(order.created_at)}</td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
        )}
      </Panel>
    </>
  )
}

function Metric({ title, value, icon: Icon, alert = false }: {
  title: string
  value: string
  icon: LucideIcon
  alert?: boolean
}) {
  return (
    <section className={`metric-card ${alert ? 'metric-alert' : ''}`}>
      <div>
        <span>{title}</span>
        <strong>{value}</strong>
      </div>
      <Icon className="metric-icon" />
    </section>
  )
}
