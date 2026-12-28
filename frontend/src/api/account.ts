export interface User {
  id: number
  email: string
}
export interface AuthResult {
  token: string
  user: User
}
export interface QuoteItem {
  offer_id: number
  product_name: string
  seller_name: string
  quantity: number
  unit_price_cents: number
  stock: number
}
export interface Quote {
  items: QuoteItem[]
  total_cents: number
}
export interface OrderItem {
  id: number
  product_name: string
  seller_name: string
  unit_price_cents: number
  quantity: number
  keys: string[]
}
export interface Order {
  id: number
  status: string
  total_cents: number
  created_at: string
  items?: OrderItem[]
}
export interface CheckoutItem {
  offer_id: number
  quantity: number
  unit_price_cents: number
}
export class ApiError extends Error {
  constructor(
    message: string,
    public status: number,
  ) {
    super(message)
  }
}
// Only authenticated requests can invalidate the current session.
let onUnauthorized: ((token: string) => void) | undefined
export function watchUnauthorized(handler: (token: string) => void) {
  onUnauthorized = handler
  return () => {
    if (onUnauthorized === handler) onUnauthorized = undefined
  }
}
async function request<T>(
  path: string,
  options: { token?: string; body?: unknown; key?: string; signal?: AbortSignal } = {},
): Promise<T> {
  const headers: Record<string, string> = {}
  if (options.body !== undefined) headers['Content-Type'] = 'application/json'
  if (options.token) headers.Authorization = `Bearer ${options.token}`
  if (options.key) headers['Idempotency-Key'] = options.key
  const response = await fetch(`/api${path}`, {
    method: options.body === undefined ? 'GET' : 'POST',
    headers,
    body: options.body === undefined ? undefined : JSON.stringify(options.body),
    signal: options.signal,
  })
  if (response.status === 401 && options.token && !options.signal?.aborted) onUnauthorized?.(options.token)
  const data = (await response.json().catch(() => null)) as { error?: string } | null
  if (!response.ok) throw new ApiError(data?.error || `Request failed (${response.status})`, response.status)
  return data as T
}
export const accountApi = {
  auth: (mode: 'login' | 'register', email: string, password: string) =>
    request<AuthResult>(`/auth/${mode}`, { body: { email, password } }),
  google: (credential: string) => request<AuthResult>('/auth/google', { body: { credential } }),
  me: (token: string, signal?: AbortSignal) => request<{ user: User }>('/auth/me', { token, signal }),
  quote: (items: { offer_id: number; quantity: number }[], signal?: AbortSignal) =>
    request<Quote>('/cart/quote', { body: { items }, signal }),
  checkout: (token: string, key: string, items: CheckoutItem[]) =>
    request<Order>('/checkout', { token, key, body: { items } }),
  orders: (token: string, signal?: AbortSignal) => request<{ items: Order[] }>('/orders', { token, signal }),
  order: (token: string, id: string, signal?: AbortSignal) =>
    request<Order>(`/orders/${encodeURIComponent(id)}`, { token, signal }),
}
