import { ReactNode, useCallback, useEffect, useState } from 'react'
import { AlertTriangle, ArrowRight, CheckCircle2, CreditCard, RefreshCw, ShieldCheck } from 'lucide-react'
import { ApiError, CheckoutPageData, confirmPayment, getCheckoutPage, PaymentConfirmResult } from '../api/client'
import { Button, ErrorNotice, LoadingBlock, StatusBadge } from '../components/ui'
import { formatDateTime, formatPoints } from '../lib/format'

type CheckoutState =
  | { type: 'loading' }
  | { type: 'error'; message: string }
  | { type: 'expired' }
  | { type: 'insufficient'; data: CheckoutPageData }
  | { type: 'ready'; data: CheckoutPageData }
  | { type: 'confirming'; data: CheckoutPageData }
  | { type: 'success'; data: CheckoutPageData; result: PaymentConfirmResult; countdown: number }

export default function CheckoutPage() {
  const token = new URLSearchParams(window.location.search).get('token')
  const [state, setState] = useState<CheckoutState>({ type: 'loading' })

  const load = useCallback(async () => {
    if (!token) {
      setState({ type: 'error', message: '缺少支付 token，请从商户订单页重新发起支付。' })
      return
    }
    setState({ type: 'loading' })
    try {
      const data = await getCheckoutPage(token)
      if (new Date(data.expired_at) < new Date()) {
        setState({ type: 'expired' })
      } else if (data.points_balance < data.amount) {
        setState({ type: 'insufficient', data })
      } else {
        setState({ type: 'ready', data })
      }
    } catch (err) {
      const error = err as ApiError
      setState({ type: 'error', message: error.message || '订单加载失败' })
    }
  }, [token])

  useEffect(() => {
    load()
  }, [load])

  const confirm = async () => {
    if (state.type !== 'ready' || !token) return
    setState({ type: 'confirming', data: state.data })
    try {
      const result = await confirmPayment(token, state.data.csrf_token)
      setState({ type: 'success', data: state.data, result, countdown: 3 })
    } catch (err) {
      const error = err as ApiError
      setState({ type: 'error', message: error.message || '支付失败，请稍后重试' })
    }
  }

  useEffect(() => {
    if (state.type !== 'success' || !state.data.return_url) return
    if (state.countdown <= 0) {
      const url = new URL(state.data.return_url)
      url.searchParams.set('order_no', state.result.order_no)
      url.searchParams.set('status', state.result.status)
      if (state.result.return_ts) url.searchParams.set('ts', String(state.result.return_ts))
      if (state.result.return_sign) url.searchParams.set('sign', state.result.return_sign)
      window.location.href = url.toString()
      return
    }
    const timer = window.setTimeout(() => {
      setState(current => current.type === 'success' ? { ...current, countdown: current.countdown - 1 } : current)
    }, 1000)
    return () => window.clearTimeout(timer)
  }, [state])

  return (
    <main className="checkout-page">
      <section className="checkout-card">
        <div className="checkout-brand">
          <div className="brand-mark">PP</div>
          <div>
            <span>Points Pay</span>
            <strong>积分收银台</strong>
          </div>
          <StatusBadge label="安全校验" tone="success" />
        </div>
        {renderCheckoutState(state, load, confirm)}
      </section>
    </main>
  )
}

function renderCheckoutState(state: CheckoutState, load: () => void, confirm: () => void): ReactNode {
  if (state.type === 'loading') return <LoadingBlock label="正在加载订单..." />
  if (state.type === 'error') {
    return (
      <div className="checkout-state">
        <ErrorNotice message={state.message} />
        <Button icon={RefreshCw} onClick={load}>重新加载</Button>
      </div>
    )
  }
  if (state.type === 'expired') {
    return (
      <div className="checkout-state centered">
        <AlertTriangle className="state-icon danger" />
        <h1>支付链接已过期</h1>
        <p>请返回商户页面重新创建订单。</p>
      </div>
    )
  }
  if (state.type === 'insufficient') {
    return (
      <>
        <OrderInfo data={state.data} />
        <div className="notice notice-danger">
          <AlertTriangle className="icon" />
          <span>当前积分余额不足，无法完成本次支付。</span>
        </div>
      </>
    )
  }
  if (state.type === 'confirming') {
    return (
      <>
        <OrderInfo data={state.data} />
        <LoadingBlock label="正在确认扣减积分..." />
      </>
    )
  }
  if (state.type === 'success') {
    return (
      <div className="checkout-state centered">
        <CheckCircle2 className="state-icon success" />
        <h1>支付成功</h1>
        <p>订单 {state.result.order_no} 已完成积分扣减。</p>
        <div className="checkout-result-grid">
          <span>支付积分</span><strong>{formatPoints(state.result.amount)} {state.data.points_type}</strong>
          <span>支付后余额</span><strong>{formatPoints(state.result.balance_after)} {state.data.points_type}</strong>
          <span>完成时间</span><strong>{formatDateTime(state.result.paid_at)}</strong>
        </div>
        {state.data.return_url && (
          <Button tone="primary" icon={ArrowRight} onClick={() => redirectToMerchant(state)}>
            {state.countdown} 秒后返回商户
          </Button>
        )}
      </div>
    )
  }
  return (
    <>
      <OrderInfo data={state.data} />
      <Button tone="primary" icon={CreditCard} onClick={confirm}>确认支付</Button>
    </>
  )

}

function redirectToMerchant(state: Extract<CheckoutState, { type: 'success' }>) {
  if (!state.data.return_url) return
  const url = new URL(state.data.return_url)
  url.searchParams.set('order_no', state.result.order_no)
  url.searchParams.set('status', state.result.status)
  if (state.result.return_ts) url.searchParams.set('ts', String(state.result.return_ts))
  if (state.result.return_sign) url.searchParams.set('sign', state.result.return_sign)
  window.location.href = url.toString()
}

function OrderInfo({ data }: { data: CheckoutPageData }) {
  return (
    <div className="checkout-order">
      <div className="checkout-amount">
        <span>需支付</span>
        <strong>{formatPoints(data.amount)} <small>{data.points_type}</small></strong>
      </div>
      <h1>{data.subject || '积分支付订单'}</h1>
      {data.body && <p>{data.body}</p>}
      <div className="detail-list">
        <div><span>订单号</span><strong>{data.order_no}</strong></div>
        <div><span>可用余额</span><strong>{formatPoints(data.points_balance)} {data.points_type}</strong></div>
        <div><span>过期时间</span><strong>{formatDateTime(data.expired_at)}</strong></div>
      </div>
      <div className="checkout-assurance">
        <ShieldCheck className="icon" />
        <span>积分变动将写入账本记录，确认后不可直接回滚。</span>
      </div>
    </div>
  )
}
