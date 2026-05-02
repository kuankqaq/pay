export const orderStatusMap: Record<string, { label: string; tone: 'neutral' | 'success' | 'warning' | 'danger' | 'info' }> = {
  pending: { label: '待支付', tone: 'warning' },
  paid: { label: '已支付', tone: 'success' },
  expired: { label: '已过期', tone: 'neutral' },
  cancelled: { label: '已取消', tone: 'neutral' },
  authorized: { label: '已冻结', tone: 'info' },
  capturing: { label: '担保中', tone: 'warning' },
  captured: { label: '已结算', tone: 'success' },
  refunded: { label: '已退款', tone: 'neutral' },
  part_refund: { label: '部分退款', tone: 'warning' },
  partial_refunded: { label: '部分退款', tone: 'warning' },
}

export function statusMeta(status: string) {
  return orderStatusMap[status] || { label: status || '-', tone: 'neutral' as const }
}

export function roleLabel(role: string) {
  if (role === 'super_admin') return '超级管理员'
  if (role === 'operator') return '运营人员'
  return '只读账号'
}

export function paymentModeLabel(mode: string) {
  return mode === 'direct' ? '直接支付' : '担保支付'
}
