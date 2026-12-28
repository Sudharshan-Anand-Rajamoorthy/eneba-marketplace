import { createContext, useContext, useEffect, useState, type ReactNode } from 'react'

export const MAX_OFFERS = 50
export const MAX_QUANTITY = 100
export interface CartItem { productId: number; offerId: number; quantity: number }
type CartContextValue = { items: CartItem[]; add: (productId: number, offerId: number, stock: number) => void; remove: (offerId: number) => void; removePurchased: (purchased: {offer_id:number; quantity:number}[]) => void }
const CartContext = createContext<CartContextValue | null>(null)
const KEY = 'gamespace-cart'
function initialCart(): CartItem[] {
  try {
    const value: unknown = JSON.parse(localStorage.getItem(KEY) || '[]')
    if (!Array.isArray(value)) return []
    return value.filter((item): item is CartItem => Number.isSafeInteger(item?.productId) && item.productId > 0 && Number.isSafeInteger(item?.offerId) && item.offerId > 0 && Number.isSafeInteger(item?.quantity) && item.quantity > 0 && item.quantity <= MAX_QUANTITY)
  } catch { return [] }
}
export function CartProvider({ children }: { children: ReactNode }) {
  const [items, setItems] = useState<CartItem[]>(initialCart)
  useEffect(() => { try { localStorage.setItem(KEY, JSON.stringify(items)) } catch { /* The cart still works for this session. */ } }, [items])
  const add = (productId: number, offerId: number, stock: number) => setItems(previous => {
    const existing = previous.find(item => item.offerId === offerId)
    if (stock <= 0 || (!existing && previous.length >= MAX_OFFERS)) return previous
    if (existing && existing.quantity >= Math.min(stock, MAX_QUANTITY)) return previous
    if (existing) return previous.map(item => item.offerId === offerId ? { ...item, quantity: item.quantity + 1 } : item)
    return [...previous, { productId, offerId, quantity: 1 }]
  })
  const remove = (offerId: number) => setItems(previous => previous.filter(item => item.offerId !== offerId))
  return <CartContext.Provider value={{ items, add, remove, removePurchased: purchased => setItems(previous => previous.map(item => ({ ...item, quantity: Math.max(0, item.quantity - (purchased.find(line => line.offer_id === item.offerId)?.quantity || 0)) })).filter(item => item.quantity > 0)) }}>{children}</CartContext.Provider>
}
export function useCart() { const cart = useContext(CartContext); if (!cart) throw new Error('CartProvider missing'); return cart }
