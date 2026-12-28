export interface Product {
  id: number
  name: string
  slug: string
  description: string
  image_url: string
  platform: string
  launcher: string
  region: string
  original_price_cents: number | null
  price_cents: number | null
  discount_percent: number
  genres?: string
}
export interface Offer { id: number; seller_id: number; seller_name: string; price_cents: number; stock: number }
export interface ProductDetails { product: Product; offers: Offer[] }
export interface HomeBlock { id: number; type: string; title: string; description: string; position: number; image_url: string | null; link_url: string | null; products: Product[] }
export interface Promotion { tagline: string; primary_label: string; secondary_label: string; secondary_url: string }
export interface HomePlatform { platform: string; label: string; description: string }
export interface ProductList { items: Product[]; total: number; page: number; page_size: number }
export interface FilterOption { value: string; count: number }
export interface FilterFacets { platforms: FilterOption[]; regions: FilterOption[]; categories: FilterOption[] }

async function get<T>(path: string, signal?: AbortSignal): Promise<T> {
  const response = await fetch(`/api${path}`, { signal })
  if (!response.ok) {
    const body = await response.json().catch(() => null) as { error?: string } | null
    throw new Error(body?.error || `Request failed (${response.status})`)
  }
  return response.json() as Promise<T>
}
export const api = {
  home: (signal?: AbortSignal) => get<{items: HomeBlock[]; platforms: HomePlatform[]; promotion: Promotion}>('/home', signal),
  trending: (signal?: AbortSignal) => get<{items: string[]}>('/trending-searches', signal),
  filters: (signal?: AbortSignal) => get<FilterFacets>('/filters', signal),
  products: (params: URLSearchParams, signal?: AbortSignal) => get<ProductList>(`/products?${params}`, signal),
  product: (id: number, signal?: AbortSignal) => get<ProductDetails>(`/products/${id}`, signal),
}
export const money = (cents: number) => new Intl.NumberFormat('en-IE', { style: 'currency', currency: 'EUR' }).format(cents / 100)
