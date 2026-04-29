import { useState, useEffect, useCallback } from 'react'
import { getCheckoutPage, confirmPayment, CheckoutPageData, PaymentConfirmResult, ApiError } from '../api/client'

type PageState =
  | { type: 'loading' }
  | { type: 'error'; message: string }
  | { type: 'expired' }
  | { type: 'alreadyPaid'; orderNo: string }
  | { type: 'insufficient'; data: CheckoutPageData }
  | { type: 'ready'; data: CheckoutPageData }
  | { type: 'confirming'; data: CheckoutPageData }
  | { type: 'success'; result: PaymentConfirmResult; returnUrl?: string | null }
  | { type: 'payError'; data: CheckoutPageData; message: string }

export default function CheckoutPage() {
  const [state, setState] = useState<PageState>({ type: 'loading' })
  const token = new URLSearchParams(window.location.search).get('token')

  const loadPage = useCallback(async () => {
    if (!token) {
      setState({ type: 'error', message: '缺少支付凭证 (token)' })
      return
    }
    try {
      const data = await getCheckoutPage(token)
      // Check expiry
      if (new Date(data.expired_at) < new Date()) {
        setState({ type: 'expired' })
        return
      }
      // Check balance
      if (data.points_balance < data.amount) {
        setState({ type: 'insufficient', data })
        return
      }
      setState({ type: 'ready', data })
    } catch (err) {
      const apiErr = err as ApiError
      if (apiErr.message?.includes('expired') || apiErr.message?.includes('token')) {
        setState({ type: 'expired' })
      } else if (apiErr.message?.includes('not_payable') || apiErr.message?.includes('already')) {
        setState({ type: 'alreadyPaid', orderNo: '' })
      } else {
        setState({ type: 'error', message: apiErr.message || '加载失败，请重试' })
      }
    }
  }, [token])

  useEffect(() => {
    loadPage()
  }, [loadPage])

  const handleConfirm = async () => {
    if (state.type !== 'ready' || !token) return
    const { data } = state
    setState({ type: 'confirming', data })

    try {
      const result = await confirmPayment(token, data.csrf_token)
      const params = new URLSearchParams(window.location.search)
      const returnUrl = params.get('return_url')
      setState({ type: 'success', result, returnUrl })

      // Redirect after 3 seconds if return_url provided
      if (returnUrl) {
        const url = new URL(returnUrl)
        url.searchParams.set('order_no', result.order_no)
        url.searchParams.set('status', result.status)
        setTimeout(() => {
          window.location.href = url.toString()
        }, 3000)
      }
    } catch (err) {
      const apiErr = err as ApiError
      setState({
        type: 'payError',
        data,
        message: apiErr.message || '支付失败，请重试',
      })
    }
  }

  return (
    <div style={styles.container}>
      <div style={styles.card}>
        <h1 style={styles.title}>积分支付</h1>

        {state.type === 'loading' && <LoadingState />}
        {state.type === 'error' && <ErrorState message={state.message} onRetry={loadPage} />}
        {state.type === 'expired' && <ExpiredState />}
        {state.type === 'alreadyPaid' && <AlreadyPaidState orderNo={state.orderNo} />}
        {state.type === 'insufficient' && <InsufficientState data={state.data} />}
        {state.type === 'ready' && <ReadyState data={state.data} onConfirm={handleConfirm} />}
        {state.type === 'confirming' && <ConfirmingState data={state.data} />}
        {state.type === 'success' && <SuccessState result={state.result} />}
        {state.type === 'payError' && <PayErrorState data={state.data} message={state.message} onRetry={loadPage} />}
      </div>
    </div>
  )
}

function LoadingState() {
  return (
    <div style={styles.center}>
      <div style={styles.spinner} />
      <p>正在加载订单信息...</p>
    </div>
  )
}

function ErrorState({ message, onRetry }: { message: string; onRetry: () => void }) {
  return (
    <div style={styles.center}>
      <p style={{ color: '#e53e3e' }}>{message}</p>
      <button style={styles.button} onClick={onRetry}>重试</button>
    </div>
  )
}

function ExpiredState() {
  return (
    <div style={styles.center}>
      <p style={{ color: '#e53e3e', fontSize: '18px' }}>该支付链接已过期</p>
      <p style={{ color: '#718096' }}>请返回业务页面重新发起支付</p>
    </div>
  )
}

function AlreadyPaidState({ orderNo }: { orderNo?: string }) {
  return (
    <div style={styles.center}>
      <p style={{ color: '#38a169', fontSize: '18px' }}>该订单已支付</p>
      {orderNo && <p style={{ color: '#718096' }}>订单号: {orderNo}</p>}
    </div>
  )
}

function InsufficientState({ data }: { data: CheckoutPageData }) {
  return (
    <div>
      <OrderInfo data={data} />
      <div style={{ ...styles.alert, backgroundColor: '#fff5f5', color: '#c53030' }}>
        积分不足！当前余额 {data.points_balance.toLocaleString()} {data.points_type}，
        需要 {data.amount.toLocaleString()} {data.points_type}
      </div>
    </div>
  )
}

function ReadyState({ data, onConfirm }: { data: CheckoutPageData; onConfirm: () => void }) {
  const afterBalance = data.points_balance - data.amount
  return (
    <div>
      <OrderInfo data={data} />
      <div style={styles.balanceRow}>
        <span>当前积分</span>
        <span style={{ fontWeight: 'bold' }}>{data.points_balance.toLocaleString()} {data.points_type}</span>
      </div>
      <div style={styles.balanceRow}>
        <span>支付后余额</span>
        <span style={{ color: '#e53e3e' }}>{afterBalance.toLocaleString()} {data.points_type}</span>
      </div>
      <button
        style={{ ...styles.button, ...styles.confirmButton }}
        onClick={onConfirm}
      >
        确认支付 {data.amount.toLocaleString()} {data.points_type}
      </button>
    </div>
  )
}

function ConfirmingState({ data }: { data: CheckoutPageData }) {
  return (
    <div style={styles.center}>
      <div style={styles.spinner} />
      <p>支付处理中...</p>
      <p style={{ color: '#718096', fontSize: '14px' }}>
        {data.amount.toLocaleString()} {data.points_type}
      </p>
    </div>
  )
}

function SuccessState({ result }: { result: PaymentConfirmResult; returnUrl?: string | null }) {
  return (
    <div style={styles.center}>
      <div style={{ fontSize: '48px', marginBottom: '12px' }}>✓</div>
      <p style={{ color: '#38a169', fontSize: '18px', fontWeight: 'bold' }}>支付成功</p>
      <div style={{ marginTop: '16px', textAlign: 'left' }}>
        <div style={styles.balanceRow}>
          <span>订单号</span>
          <span>{result.order_no}</span>
        </div>
        <div style={styles.balanceRow}>
          <span>支付金额</span>
          <span>{result.amount.toLocaleString()} 积分</span>
        </div>
        <div style={styles.balanceRow}>
          <span>剩余积分</span>
          <span style={{ fontWeight: 'bold' }}>{result.balance_after.toLocaleString()}</span>
        </div>
      </div>
    </div>
  )
}

function PayErrorState({ data, message, onRetry }: { data: CheckoutPageData; message: string; onRetry: () => void }) {
  return (
    <div>
      <OrderInfo data={data} />
      <div style={{ ...styles.alert, backgroundColor: '#fff5f5', color: '#c53030' }}>
        {message}
      </div>
      <button style={styles.button} onClick={onRetry}>重新加载</button>
    </div>
  )
}

function OrderInfo({ data }: { data: CheckoutPageData }) {
  return (
    <div style={styles.orderBox}>
      <h3 style={{ margin: '0 0 8px' }}>{data.subject}</h3>
      {data.body && <p style={{ color: '#718096', margin: '0 0 12px' }}>{data.body}</p>}
      <div style={styles.amountRow}>
        <span>支付积分</span>
        <span style={{ fontSize: '24px', fontWeight: 'bold', color: '#2d3748' }}>
          {data.amount.toLocaleString()} {data.points_type}
        </span>
      </div>
    </div>
  )
}

const styles: Record<string, React.CSSProperties> = {
  container: {
    minHeight: '100vh',
    display: 'flex',
    justifyContent: 'center',
    alignItems: 'center',
    backgroundColor: '#f7fafc',
    padding: '16px',
    fontFamily: '-apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif',
  },
  card: {
    width: '100%',
    maxWidth: '420px',
    backgroundColor: '#fff',
    borderRadius: '12px',
    padding: '32px 24px',
    boxShadow: '0 4px 24px rgba(0,0,0,0.08)',
  },
  title: {
    textAlign: 'center',
    fontSize: '20px',
    fontWeight: '600',
    marginBottom: '24px',
    color: '#1a202c',
  },
  center: {
    textAlign: 'center',
  },
  spinner: {
    width: '36px',
    height: '36px',
    border: '3px solid #e2e8f0',
    borderTopColor: '#3182ce',
    borderRadius: '50%',
    animation: 'spin 0.8s linear infinite',
    margin: '0 auto 12px',
  },
  orderBox: {
    backgroundColor: '#f7fafc',
    borderRadius: '8px',
    padding: '16px',
    marginBottom: '16px',
  },
  amountRow: {
    display: 'flex',
    justifyContent: 'space-between',
    alignItems: 'center',
  },
  balanceRow: {
    display: 'flex',
    justifyContent: 'space-between',
    padding: '8px 0',
    borderBottom: '1px solid #edf2f7',
    fontSize: '14px',
  },
  button: {
    width: '100%',
    padding: '12px 16px',
    borderRadius: '8px',
    border: 'none',
    fontSize: '16px',
    cursor: 'pointer',
    marginTop: '12px',
    backgroundColor: '#edf2f7',
    color: '#2d3748',
  },
  confirmButton: {
    backgroundColor: '#3182ce',
    color: '#fff',
    fontWeight: '600',
    fontSize: '16px',
  },
  alert: {
    padding: '12px 16px',
    borderRadius: '8px',
    fontSize: '14px',
    marginTop: '8px',
  },
}
