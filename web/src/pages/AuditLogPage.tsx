import { FormEvent, useEffect, useState } from 'react'
import { Search } from 'lucide-react'
import { AuditLogRecord, getAuditLog } from '../api/admin'
import { Button, EmptyState, ErrorNotice, Field, PageHeader, Pagination, Panel, StatusBadge } from '../components/ui'
import { formatDateTime, prettyJson } from '../lib/format'

const PAGE_SIZE = 20

export default function AuditLogPage() {
  const [logs, setLogs] = useState<AuditLogRecord[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [filters, setFilters] = useState({ target_type: '', target_id: '' })
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const loadLogs = async (nextPage: number) => {
    setLoading(true)
    setError('')
    try {
      const result = await getAuditLog({ ...filters, page: nextPage, size: PAGE_SIZE })
      setLogs(result.records || [])
      setTotal(result.total || 0)
      setPage(result.page || nextPage)
    } catch (err) {
      setError((err as { message?: string })?.message || '加载审计日志失败')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    loadLogs(1)
  }, [])

  const submit = (event: FormEvent) => {
    event.preventDefault()
    loadLogs(1)
  }

  return (
    <>
      <PageHeader title="审计日志" description="追踪管理员操作、目标对象和变更内容" />
      <Panel>
        <form className="filter-grid" onSubmit={submit}>
          <Field label="目标类型">
            <select value={filters.target_type} onChange={event => setFilters({ ...filters, target_type: event.target.value })}>
              <option value="">全部类型</option>
              <option value="account">账户</option>
              <option value="order">订单</option>
              <option value="app">商户应用</option>
            </select>
          </Field>
          <Field label="目标 ID">
            <input value={filters.target_id} onChange={event => setFilters({ ...filters, target_id: event.target.value })} placeholder="target_id" />
          </Field>
          <Button tone="primary" icon={Search} loading={loading} type="submit">查询</Button>
        </form>
      </Panel>

      {error && <ErrorNotice message={error} />}

      <Panel>
        {logs.length === 0 && !loading ? (
          <EmptyState description="没有匹配的审计记录。" />
        ) : (
          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>ID</th>
                  <th>管理员</th>
                  <th>操作</th>
                  <th>目标类型</th>
                  <th>目标 ID</th>
                  <th>旧值</th>
                  <th>新值</th>
                  <th>IP</th>
                  <th>时间</th>
                </tr>
              </thead>
              <tbody>
                {logs.map(log => (
                  <tr key={log.id}>
                    <td>{log.id}</td>
                    <td>{log.admin_id}</td>
                    <td><StatusBadge label={log.action} tone="info" /></td>
                    <td>{log.target_type}</td>
                    <td>{log.target_id}</td>
                    <td><pre className="cell-pre">{prettyJson(log.old_value)}</pre></td>
                    <td><pre className="cell-pre">{prettyJson(log.new_value)}</pre></td>
                    <td className="mono">{log.ip_address}</td>
                    <td>{formatDateTime(log.created_at)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
        {total > PAGE_SIZE && <Pagination page={page} total={total} size={PAGE_SIZE} onPageChange={loadLogs} />}
      </Panel>
    </>
  )
}
