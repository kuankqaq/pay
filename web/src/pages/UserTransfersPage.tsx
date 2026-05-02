import { useEffect, useState } from 'react'
import { getTransfers, TransferRecord } from '../api/user'
import { EmptyState, ErrorNotice, PageHeader, Pagination, Panel } from '../components/ui'
import { TransferTable } from './UserDashboardPage'

const PAGE_SIZE = 20

export default function UserTransfersPage() {
  const [records, setRecords] = useState<TransferRecord[]>([])
  const [page, setPage] = useState(1)
  const [total, setTotal] = useState(0)
  const [error, setError] = useState('')

  const load = async (nextPage: number) => {
    setError('')
    try {
      const result = await getTransfers(nextPage, PAGE_SIZE)
      setRecords(result.records || [])
      setTotal(result.total || 0)
      setPage(result.page || nextPage)
    } catch (err) {
      setError((err as { message?: string })?.message || '加载转账记录失败')
    }
  }

  useEffect(() => {
    load(page)
  }, [])

  return (
    <>
      <PageHeader title="转账记录" description="查看所有转入、转出和备注信息" />
      {error && <ErrorNotice message={error} />}
      <Panel>
        {records.length === 0 ? <EmptyState description="暂无转账记录。" /> : <TransferTable records={records} />}
        {total > PAGE_SIZE && <Pagination page={page} total={total} size={PAGE_SIZE} onPageChange={load} />}
      </Panel>
    </>
  )
}
