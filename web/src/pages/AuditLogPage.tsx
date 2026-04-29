import { useState, useEffect } from 'react'
import { getAuditLog, AuditLogRecord } from '../api/admin'

export default function AuditLogPage() {
  const [logs, setLogs] = useState<AuditLogRecord[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [filters, setFilters] = useState({ target_type: '', target_id: '' })
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const loadLogs = async (p: number) => {
    setLoading(true)
    setError('')
    try {
      const result = await getAuditLog({ ...filters, page: p, size: 20 })
      setLogs(result.records || [])
      setTotal(result.total || 0)
      setPage(result.page || p)
    } catch (err: any) {
      setError(err?.message || '加载失败')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    loadLogs(1)
  }, [])

  const handleSearch = (e: React.FormEvent) => {
    e.preventDefault()
    loadLogs(1)
  }

  const totalPages = Math.ceil(total / 20)

  const renderJSON = (raw?: string | null) => {
    if (!raw) return '-'
    try {
      const obj = JSON.parse(raw)
      return <pre style={{ fontSize: 12, margin: 0, whiteSpace: 'pre-wrap' }}>{JSON.stringify(obj, null, 2)}</pre>
    } catch {
      return raw
    }
  }

  return (
    <div>
      <div className="page-header">
        <h1>审计日志</h1>
        <p>管理员操作记录</p>
      </div>

      <div className="card">
        <form className="filter-bar" onSubmit={handleSearch}>
          <div className="form-group">
            <label>目标类型</label>
            <select
              className="form-input"
              value={filters.target_type}
              onChange={e => setFilters({ ...filters, target_type: e.target.value })}
            >
              <option value="">全部</option>
              <option value="account">账户</option>
              <option value="order">订单</option>
            </select>
          </div>
          <div className="form-group">
            <label>目标ID</label>
            <input
              className="form-input"
              value={filters.target_id}
              onChange={e => setFilters({ ...filters, target_id: e.target.value })}
              placeholder="target_id"
            />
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
                <th>ID</th>
                <th>管理员ID</th>
                <th>操作</th>
                <th>目标类型</th>
                <th>目标ID</th>
                <th>旧值</th>
                <th>新值</th>
                <th>IP</th>
                <th>时间</th>
              </tr>
            </thead>
            <tbody>
              {logs.length === 0 && !loading && (
                <tr>
                  <td colSpan={9} style={{ textAlign: 'center', padding: 32, color: '#a0aec0' }}>
                    暂无数据
                  </td>
                </tr>
              )}
              {logs.map(l => (
                <tr key={l.id}>
                  <td>{l.id}</td>
                  <td>{l.admin_id}</td>
                  <td>
                    <span className="status-badge status-pending">{l.action}</span>
                  </td>
                  <td>{l.target_type}</td>
                  <td>{l.target_id}</td>
                  <td style={{ maxWidth: 180 }}>{renderJSON(l.old_value)}</td>
                  <td style={{ maxWidth: 180 }}>{renderJSON(l.new_value)}</td>
                  <td style={{ fontFamily: 'monospace', fontSize: 12 }}>{l.ip_address}</td>
                  <td style={{ fontSize: 13, color: '#718096' }}>
                    {new Date(l.created_at).toLocaleString('zh-CN')}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        {totalPages > 1 && (
          <div className="pagination">
            <button disabled={page <= 1} onClick={() => loadLogs(page - 1)}>上一页</button>
            <span>第 {page} / {totalPages} 页（共 {total} 条）</span>
            <button disabled={page >= totalPages} onClick={() => loadLogs(page + 1)}>下一页</button>
          </div>
        )}
      </div>
    </div>
  )
}
