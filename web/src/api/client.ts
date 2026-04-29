const API_BASE = '/api/v1'

export interface CheckoutPageData {
  order_no: string
  subject: string
  body: string
  amount: number
  points_type: string
  points_balance: number
  csrf_token: string
  expired_at: string
  return_url?: string
}

export interface PaymentConfirmResult {
  order_no: string
  status: string
  amount: number
  balance_after: number
  paid_at: string
  return_sign?: string
  return_ts?: number
}

export interface ApiError {
  code: number
  message: string
}

async function request<T>(url: string, options?: RequestInit): Promise<T> {
  const resp = await fetch(`${API_BASE}${url}`, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  })
  const data = await resp.json()
  if (data.code !== 0) {
    throw { code: data.code, message: data.message } as ApiError
  }
  return data.data as T
}

export function getCheckoutPage(token: string): Promise<CheckoutPageData> {
  return request<CheckoutPageData>(`/checkout/page?token=${encodeURIComponent(token)}`)
}

export function confirmPayment(token: string, csrfToken: string): Promise<PaymentConfirmResult> {
  return request<PaymentConfirmResult>('/checkout/confirm', {
    method: 'POST',
    body: JSON.stringify({ token, csrf_token: csrfToken }),
  })
}
