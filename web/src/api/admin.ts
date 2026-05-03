import { POINTS_TYPES, PointsType } from './user'
import { ApiError, request } from './http'

export { POINTS_TYPES }

export type { ApiError }

export interface LoginResult {
  token: string
  username: string
  role: string
  expires_in: number
}

export interface AdminUser {
  id: number
  username: string
  role: string
}

export interface OrderRecord {
  order_no: string
  merchant_order_no: string
  status: string
  amount: number
  points_type: PointsType
  mode: string
  subject: string
  body: string
  metadata: string
  paid_at: string
  cancelled_at: string
  expired_at: string
  created_at: string
}

export interface OrderListResult {
  total: number
  page: number
  size: number
  records: OrderRecord[]
}

export interface AuditLogRecord {
  id: number
  admin_id: number
  action: string
  target_type: string
  target_id: number
  old_value: string
  new_value: string
  ip_address: string
  created_at: string
}

export interface AuditLogResult {
  total: number
  page: number
  size: number
  records: AuditLogRecord[]
}

export interface MerchantApp {
  app_id: string
  app_name: string
  status: number
  notify_url: string
  return_urls: string[] | null
  ip_whitelist: string[] | null
  rate_limit_qps: number
  created_at: string
  updated_at: string
}

export interface CreatedMerchantApp {
  app_id: string
  app_name: string
  app_secret: string
  notify_secret: string
  notify_url: string
  return_urls: string[] | null
  ip_whitelist: string[] | null
  rate_limit_qps: number
  status: number
}

export interface DashboardStats {
  today_orders: number
  today_revenue: number
  pending_orders: number
  total_accounts: number
  recent_orders: OrderRecord[]
}

export interface AccountInfo {
  user_id: string
  points_type: PointsType
  balance: number
  frozen_balance: number
}

function toQuery(params: Record<string, string | number | undefined>) {
  const query = new URLSearchParams()
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== '') query.set(key, String(value))
  })
  return query.toString()
}

export function login(username: string, password: string): Promise<LoginResult> {
  return request<LoginResult>('/admin/login', {
    method: 'POST',
    body: JSON.stringify({ username, password }),
  })
}

export function logout(): Promise<void> {
  return request<void>('/admin/logout', { method: 'POST' })
}

export function getCurrentUser(): Promise<AdminUser> {
  return request<AdminUser>('/admin/me')
}

export function searchOrders(params: {
  app_id?: string
  user_id?: string
  status?: string
  page?: number
  size?: number
}): Promise<OrderListResult> {
  return request<OrderListResult>(`/admin/orders?${toQuery(params)}`)
}

export function getAuditLog(params: {
  target_type?: string
  target_id?: string
  page?: number
  size?: number
}): Promise<AuditLogResult> {
  return request<AuditLogResult>(`/admin/audit?${toQuery(params)}`)
}

export function getDashboard(): Promise<DashboardStats> {
  return request<DashboardStats>('/admin/dashboard')
}

export function getAccount(userId: string): Promise<AccountInfo[]> {
  return request<AccountInfo[]>(`/admin/accounts/${encodeURIComponent(userId)}`)
}

export function manualAdjust(data: {
  user_id: string
  points_type: PointsType
  amount: number
  reason: string
}): Promise<void> {
  return request<void>('/admin/adjust', {
    method: 'POST',
    body: JSON.stringify(data),
  })
}

export function listMerchantApps(): Promise<MerchantApp[]> {
  return request<MerchantApp[]>('/admin/apps')
}

export function createMerchantApp(data: {
  app_name: string
  notify_url: string
  return_urls: string[]
  ip_whitelist: string[]
  rate_limit_qps?: number
}): Promise<CreatedMerchantApp> {
  return request<CreatedMerchantApp>('/admin/apps', {
    method: 'POST',
    body: JSON.stringify(data),
  })
}

export function updateMerchantApp(appId: string, data: {
  app_name: string
  notify_url: string
  return_urls: string[]
  ip_whitelist: string[]
  rate_limit_qps?: number
}): Promise<void> {
  return request<void>(`/admin/apps/${encodeURIComponent(appId)}`, {
    method: 'PUT',
    body: JSON.stringify(data),
  })
}

export function updateMerchantAppStatus(appId: string, status: 0 | 1): Promise<void> {
  return request<void>(`/admin/apps/${encodeURIComponent(appId)}/status`, {
    method: 'POST',
    body: JSON.stringify({ status }),
  })
}

export function deleteMerchantApp(appId: string): Promise<void> {
  return request<void>(`/admin/apps/${encodeURIComponent(appId)}`, {
    method: 'DELETE',
  })
}
