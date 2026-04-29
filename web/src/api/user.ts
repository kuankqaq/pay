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
  if (data.code !== 0) throw { code: data.code, message: data.message } as ApiError
  return data.data as T
}

export interface UserProfile {
  id: number
  username: string
}

export interface UserAccountBalance {
  user_id: string
  points_type: string
  balance: number
  frozen_balance: number
}

export interface TransferRecord {
  transfer_no: string
  direction: 'in' | 'out'
  counterparty: string
  points_type: string
  amount: number
  note?: string
  created_at: string
}

export interface TransferListResult {
  total: number
  page: number
  size: number
  records: TransferRecord[]
}

export function userRegister(username: string, password: string) {
  return request<{ id: number; username: string }>('/user/register', {
    method: 'POST',
    body: JSON.stringify({ username, password }),
  })
}

export function userLogin(username: string, password: string) {
  return request<{ id: number; username: string; expires_in: number }>('/user/login', {
    method: 'POST',
    body: JSON.stringify({ username, password }),
  })
}

export function userLogout() {
  return request<void>('/user/logout', { method: 'POST' })
}

export function userMe() {
  return request<UserProfile>('/user/me')
}

export function getUserAccounts() {
  return request<UserAccountBalance[]>('/user/accounts')
}

export function createTransfer(payload: { to_user_id: string; points_type: string; amount: number; note?: string }) {
  return request<{ transfer_no: string }>('/user/transfers', {
    method: 'POST',
    body: JSON.stringify(payload),
  })
}

export function getTransfers(page = 1, size = 20) {
  return request<TransferListResult>(`/user/transfers?page=${page}&size=${size}`)
}

