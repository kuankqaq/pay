const API_BASE = '/api/v1'

export interface ApiError {
  code: number
  message: string
}

async function request<T>(url: string, options?: RequestInit): Promise<T> {
  const resp = await fetch(`${API_BASE}${url}`, {
    headers: { 'Content-Type': 'application/json' },
    credentials: 'same-origin',
    ...options,
  })
  const data = await resp.json()
  if (data.code !== 0) {
    throw { code: data.code, message: data.message } as ApiError
  }
  return data.data as T
}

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
  points_type: string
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
  return_urls: string[]
  ip_whitelist: string[]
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
  return_urls: string[]
  ip_whitelist: string[]
  rate_limit_qps: number
  status: number
}

// Auth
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

// Orders
export function searchOrders(params: {
  app_id?: string
  user_id?: string
  status?: string
  page?: number
  size?: number
}): Promise<OrderListResult> {
  const qs = new URLSearchParams()
  Object.entries(params).forEach(([k, v]) => {
    if (v !== undefined && v !== '') qs.set(k, String(v))
  })
  return request<OrderListResult>(`/admin/orders?${qs.toString()}`)
}

// Audit Log
export function getAuditLog(params: {
  target_type?: string
  target_id?: string
  page?: number
  size?: number
}): Promise<AuditLogResult> {
  const qs = new URLSearchParams()
  Object.entries(params).forEach(([k, v]) => {
    if (v !== undefined && v !== '') qs.set(k, String(v))
  })
  return request<AuditLogResult>(`/admin/audit?${qs.toString()}`)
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
  points_type: string
  balance: number
  frozen_balance: number
}

// Dashboard
export function getDashboard(): Promise<DashboardStats> {
  return request<DashboardStats>('/admin/dashboard')
}

// Account lookup
export function getAccount(userId: string): Promise<AccountInfo[]> {
  return request<AccountInfo[]>(`/admin/accounts/${encodeURIComponent(userId)}`)
}

// Adjust
export function manualAdjust(data: {
  user_id: string
  points_type: string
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

export function updateMerchantAppStatus(appId: string, status: 0 | 1): Promise<void> {
  return request<void>(`/admin/apps/${encodeURIComponent(appId)}/status`, {
    method: 'POST',
    body: JSON.stringify({ status }),
  })
}
