import { useEffect, useState } from 'react'
import { getTransfers, TransferRecord } from '../api/user'

export default function UserTransfersPage() {
  const [records, setRecords] = useState<TransferRecord[]>([])
  const [page, setPage] = useState(1)
  const [total, setTotal] = useState(0)
  const size = 20

  useEffect(() => {
    getTransfers(page, size).then(r => {
      setRecords(r.records)
      setTotal(r.total)
    })
  }, [page])

  const pages = Math.max(1, Math.ceil(total / size))

  return (
    <section className="card">
      <h3>全部转账记录</h3>
      <div className="table-wrap">
        <table>
          <thead><tr><th>单号</th><th>方向</th><th>对方账号</th><th>类型</th><th>金额</th><th>备注</th><th>时间</th></tr></thead>
          <tbody>
            {records.map(r => (
              <tr key={r.transfer_no}>
                <td>{r.transfer_no}</td>
                <td>{r.direction === 'out' ? '转出' : '转入'}</td>
                <td>{r.counterparty}</td>
                <td>{r.points_type}</td>
                <td>{r.amount.toLocaleString()}</td>
                <td>{r.note || '-'}</td>
                <td>{new Date(r.created_at).toLocaleString('zh-CN')}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <div className="pagination">
        <button onClick={() => setPage(p => Math.max(1, p - 1))} disabled={page === 1}>上一页</button>
        <span>第 {page} / {pages} 页</span>
        <button onClick={() => setPage(p => Math.min(pages, p + 1))} disabled={page >= pages}>下一页</button>
      </div>
    </section>
  )
}

