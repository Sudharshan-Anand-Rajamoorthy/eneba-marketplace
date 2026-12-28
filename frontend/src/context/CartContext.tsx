import { createContext, useContext, useEffect, useState, type ReactNode } from 'react'

export const MAX_OFFERS = 50
export const MAX_QUANTITY = 100
export interface CartItem {
  productId: number
  offerId: number
  quantity: number
}

type CartContextValue = {
  items: CartItem[]
  add: (productId: number, offerId: number, stock: number) => void
  remove: (offerId: number) => void
  clearPurchasedCart: (signature: string) => void
}

const CartContext = createContext<CartContextValue | null>(null)
const KEY = 'gamespace-cart'

export function cartSignature(items: CartItem[]) {
  return JSON.stringify(items.map(({ offerId, quantity }) => ({ offer_id: offerId, quantity })))
}

export function readCart(): CartItem[] {
  try {
    const value: unknown = JSON.parse(localStorage.getItem(KEY) || '[]')
    if (!Array.isArray(value)) return []
    return value.filter(
      (item): item is CartItem =>
        Number.isSafeInteger(item?.productId) &&
        item.productId > 0 &&
        Number.isSafeInteger(item?.offerId) &&
        item.offerId > 0 &&
        Number.isSafeInteger(item?.quantity) &&
        item.quantity > 0 &&
        item.quantity <= MAX_QUANTITY,
    )
  } catch {
    return []
  }
}

export function CartProvider({ children }: { children: ReactNode }) {
  const [items, setItems] = useState<CartItem[]>(readCart)

  // Only local actions write storage. Receiving a storage event must not echo stale data.
  useEffect(() => {
    function sync(event: StorageEvent) {
      if (event.key === KEY || event.key === null) setItems(readCart())
    }
    window.addEventListener('storage', sync)
    return () => window.removeEventListener('storage', sync)
  }, [])

  function save(next: CartItem[]) {
    try {
      localStorage.setItem(KEY, JSON.stringify(next))
    } catch {
      // The cart can still be displayed for this session.
    }
    setItems(next)
  }

  function add(productId: number, offerId: number, stock: number) {
    const existing = items.find((item) => item.offerId === offerId)
    if (stock <= 0 || (!existing && items.length >= MAX_OFFERS)) return
    if (existing) {
      if (existing.quantity >= Math.min(stock, MAX_QUANTITY)) return
      save(items.map((item) => (item.offerId === offerId ? { ...item, quantity: item.quantity + 1 } : item)))
    } else {
      save([...items, { productId, offerId, quantity: 1 }])
    }
  }

  function remove(offerId: number) {
    save(items.filter((item) => item.offerId !== offerId))
  }

  function clearPurchasedCart(signature: string) {
    // A cart edited while the payment was in flight belongs to the buyer to review.
    if (cartSignature(readCart()) === signature) save([])
  }

  return (
    <CartContext.Provider value={{ items, add, remove, clearPurchasedCart }}>{children}</CartContext.Provider>
  )
}

export function useCart() {
  const cart = useContext(CartContext)
  if (!cart) throw new Error('CartProvider missing')
  return cart
}
