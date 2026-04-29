import { ReactNode, useCallback, useEffect, useState } from 'react'
import { ApiError, CheckoutPageData, confirmPayment, getCheckoutPage, PaymentConfirmResult } from '../api/client'

type State =
  | { type: 'loading' }
  | { type: 'error'; message: string }
  | { type: 'expired' }
  | { type: 'insufficient'; data: CheckoutPageData }
  | { type: 'ready'; data: CheckoutPageData }
  | { type: 'confirming'; data: CheckoutPageData }
  | { type: 'success'; data: CheckoutPageData; result: PaymentConfirmResult; countdown: number }

export default function CheckoutPage() {
  const token = new URLSearchParams(window.location.search).get('token')
  const [state, setState] = useState<State>({ type: 'loading' })

  const load = useCallback(async () => {
    if (!token) {
      setState({ type: 'error', message: '缺少 token 参数' })
      return
    }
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
      const e = err as ApiError
      setState({ type: 'error', message: e.message || '加载失败' })
    }
  }, [token])

  useEffect(() => { load() }, [load])

  const confirm = async () => {
    if (state.type !== 'ready' || !token) return
    setState({ type: 'confirming', data: state.data })
    try {
      const result = await confirmPayment(token, state.data.csrf_token)
      setState({ type: 'success', data: state.data, result, countdown: 3 })
    } catch (err) {
      const e = err as ApiError
      setState({ type: 'error', message: e.message || '支付失败' })
    }
  }

  useEffect(() => {
    if (state.type !== 'success') return
    if (!state.data.return_url) return
    if (state.countdown <= 0) {
      const url = new URL(state.data.return_url)
      url.searchParams.set('order_no', state.result.order_no)
      url.searchParams.set('status', state.result.status)
      if (state.result.return_ts) url.searchParams.set('ts', String(state.result.return_ts))
      if (state.result.return_sign) url.searchParams.set('sign', state.result.return_sign)
      window.location.href = url.toString()
      return
    }
    const t = window.setTimeout(() => setState(s => s.type === 'success' ? { ...s, countdown: s.countdown - 1 } : s), 1000)
    return () => clearTimeout(t)
  }, [state])

  const card = (content: ReactNode) => (
    <div className="checkout-shell"><div className="checkout-card">{content}</div></div>
  )

  if (state.type === 'loading') return card(<p>正在加载订单...</p>)
  if (state.type === 'error') return card(<><p className="error">{state.message}</p><button className="btn" onClick={load}>重试</button></>)
  if (state.type === 'expired') return card(<p className="error">支付链接已过期</p>)
  if (state.type === 'insufficient') return card(<><OrderInfo data={state.data} /><p className="error">积分不足，无法完成支付</p></>)
  if (state.type === 'confirming') return card(<><OrderInfo data={state.data} /><p>支付处理中...</p></>)
  if (state.type === 'success') {
    return card(
      <>
        <h2>支付成功</h2>
        <p>订单号：{state.result.order_no}</p>
        <p>支付金额：{state.result.amount.toLocaleString()}</p>
        <p>支付后余额：{state.result.balance_after.toLocaleString()}</p>
        {state.data.return_url && (
          <>
            <p>{state.countdown} 秒后返回商户页面</p>
            <button className="btn btn-primary" onClick={() => setState(s => s.type === 'success' ? { ...s, countdown: 0 } : s)}>立即返回</button>
          </>
        )}
      </>
    )
  }
  return card(<><OrderInfo data={state.data} /><button className="btn btn-primary" onClick={confirm}>确认支付</button></>)
}

function OrderInfo({ data }: { data: CheckoutPageData }) {
  return (
    <div className="checkout-order">
      <h2>积分收银台</h2>
      <p>{data.subject}</p>
      <div className="checkout-row"><span>订单号</span><span>{data.order_no}</span></div>
      <div className="checkout-row"><span>支付积分</span><strong>{data.amount.toLocaleString()} {data.points_type}</strong></div>
      <div className="checkout-row"><span>当前余额</span><span>{data.points_balance.toLocaleString()} {data.points_type}</span></div>
    </div>
  )
}
