import { ApiError, request } from './http'

export const POINTS_TYPES = ['points', 'credits'] as const
export type PointsType = typeof POINTS_TYPES[number]

export type { ApiError }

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

export function createTransfer(payload: { to_user_id: string; points_type: PointsType; amount: number; note?: string }) {
  return request<{ transfer_no: string }>('/user/transfers', {
    method: 'POST',
    body: JSON.stringify(payload),
  })
}

export function getTransfers(page = 1, size = 20) {
  return request<TransferListResult>(`/user/transfers?page=${page}&size=${size}`)
}
