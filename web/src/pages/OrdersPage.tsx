import { Fragment, FormEvent, useEffect, useState } from 'react'
import { ChevronDown, ChevronRight, ClipboardCopy, Search } from 'lucide-react'
import { OrderRecord, searchOrders } from '../api/admin'
import { Button, EmptyState, ErrorNotice, Field, PageHeader, Pagination, Panel, StatusBadge, SuccessNotice } from '../components/ui'
import { compactId, formatDateTime, formatPoints, prettyJson } from '../lib/format'
import { paymentModeLabel, statusMeta } from '../lib/status'

const PAGE_SIZE = 20

export default function OrdersPage() {
  const [orders, setOrders] = useState<OrderRecord[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [filters, setFilters] = useState({ app_id: '', user_id: '', status: '' })
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [expanded, setExpanded] = useState<Set<string>>(new Set())
  const [copied, setCopied] = useState('')

  const loadOrders = async (nextPage: number) => {
    setLoading(true)
    setError('')
    try {
      const result = await searchOrders({ ...filters, page: nextPage, size: PAGE_SIZE })
      setOrders(result.records || [])
      setTotal(result.total || 0)
      setPage(result.page || nextPage)
    } catch (err) {
      setError((err as { message?: string })?.message || '加载订单失败')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    loadOrders(1)
  }, [])

  const onSearch = (event: FormEvent) => {
    event.preventDefault()
    loadOrders(1)
  }

  const toggleExpand = (orderNo: string) => {
    setExpanded(current => {
      const next = new Set(current)
      next.has(orderNo) ? next.delete(orderNo) : next.add(orderNo)
      return next
    })
  }

  const copy = (text: string) => {
    navigator.clipboard.writeText(text).catch(() => undefined)
    setCopied(text)
    window.setTimeout(() => setCopied(''), 1500)
  }

  return (
    <>
      <PageHeader title="订单查询" description="查询支付订单、状态和商户侧元数据" />
      <Panel>
        <form className="filter-grid" onSubmit={onSearch}>
          <Field label="应用 ID">
            <input value={filters.app_id} onChange={event => setFilters({ ...filters, app_id: event.target.value })} placeholder="app_id" />
          </Field>
          <Field label="用户 ID">
            <input value={filters.user_id} onChange={event => setFilters({ ...filters, user_id: event.target.value })} placeholder="user_id" />
          </Field>
          <Field label="状态">
            <select value={filters.status} onChange={event => setFilters({ ...filters, status: event.target.value })}>
              <option value="">全部状态</option>
              <option value="pending">待支付</option>
              <option value="paid">已支付</option>
              <option value="expired">已过期</option>
              <option value="cancelled">已取消</option>
              <option value="authorized">已冻结</option>
              <option value="refunded">已退款</option>
            </select>
          </Field>
          <Button tone="primary" icon={Search} loading={loading} type="submit">查询</Button>
        </form>
      </Panel>

      {error && <ErrorNotice message={error} />}
      {copied && <SuccessNotice message={`已复制订单号 ${compactId(copied)}`} />}

      <Panel>
        {orders.length === 0 && !loading ? (
          <EmptyState description="没有匹配的订单记录。" />
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th className="narrow"></th>
                  <th>订单号</th>
                  <th>商户订单号</th>
                  <th>状态</th>
                  <th>积分</th>
                  <th>积分类型</th>
                  <th>主题</th>
                  <th>模式</th>
                  <th>创建时间</th>
                  <th>操作</th>
                </tr>
              </thead>
              <tbody>
                {orders.map(order => {
                  const status = statusMeta(order.status)
                  const isOpen = expanded.has(order.order_no)
                  return (
                    <Fragment key={order.order_no}>
                      <tr className={isOpen ? 'row-open' : ''}>
                        <td>
                          <button className="icon-button" onClick={() => toggleExpand(order.order_no)}>
                            {isOpen ? <ChevronDown /> : <ChevronRight />}
                          </button>
                        </td>
                        <td className="mono">{order.order_no}</td>
                        <td className="mono">{order.merchant_order_no}</td>
                        <td><StatusBadge label={status.label} tone={status.tone} /></td>
                        <td>{formatPoints(order.amount)}</td>
                        <td>{order.points_type}</td>
                        <td className="truncate">{order.subject || '-'}</td>
                        <td>{paymentModeLabel(order.mode)}</td>
                        <td>{formatDateTime(order.created_at)}</td>
                        <td>
                          <button className="icon-button" title="复制订单号" onClick={() => copy(order.order_no)}>
                            <ClipboardCopy />
                          </button>
                        </td>
                      </tr>
                      {isOpen && (
                        <tr className="detail-row">
                          <td colSpan={10}><OrderDetail order={order} /></td>
                        </tr>
                      )}
                    </Fragment>
                  )
                })}
              </tbody>
            </table>
          </div>
        )}
        {total > PAGE_SIZE && <Pagination page={page} total={total} size={PAGE_SIZE} onPageChange={loadOrders} />}
      </Panel>
    </>
  )
}

function OrderDetail({ order }: { order: OrderRecord }) {
  return (
    <div className="detail-panel">
      <div><span>订单号</span><strong>{order.order_no}</strong></div>
      <div><span>商户订单号</span><strong>{order.merchant_order_no}</strong></div>
      <div><span>支付时间</span><strong>{formatDateTime(order.paid_at)}</strong></div>
      <div><span>取消时间</span><strong>{formatDateTime(order.cancelled_at)}</strong></div>
      <div><span>过期时间</span><strong>{formatDateTime(order.expired_at)}</strong></div>
      <div><span>描述</span><strong>{order.body || '-'}</strong></div>
      <div className="detail-wide">
        <span>元数据</span>
        <pre>{prettyJson(order.metadata)}</pre>
      </div>
    </div>
  )
}
