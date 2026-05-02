const API_BASE = '/api/v1'

export interface ApiError {
  code: number
  message: string
}

interface ApiEnvelope<T> {
  code: number
  message?: string
  data: T
}

export async function request<T>(url: string, options?: RequestInit): Promise<T> {
  const response = await fetch(`${API_BASE}${url}`, {
    headers: { 'Content-Type': 'application/json' },
    credentials: 'same-origin',
    ...options,
  })

  let payload: ApiEnvelope<T>
  try {
    payload = await response.json()
  } catch {
    throw { code: response.status, message: '服务器返回了无法解析的响应' } as ApiError
  }

  if (!response.ok || payload.code !== 0) {
    throw {
      code: payload.code || response.status,
      message: payload.message || '请求处理失败',
    } as ApiError
  }

  return payload.data
}
