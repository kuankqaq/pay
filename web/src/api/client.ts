import { ApiError, request } from './http'

export type { ApiError }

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

export function getCheckoutPage(token: string): Promise<CheckoutPageData> {
  return request<CheckoutPageData>(`/checkout/page?token=${encodeURIComponent(token)}`)
}

export function confirmPayment(token: string, csrfToken: string): Promise<PaymentConfirmResult> {
  return request<PaymentConfirmResult>('/checkout/confirm', {
    method: 'POST',
    body: JSON.stringify({ token, csrf_token: csrfToken }),
  })
}
