import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api, money, type ProductDetails } from '../api/marketplace'
import { ProductArt } from '../components/ProductCard'
import { StateMessage } from '../components/StateMessage'
import { MAX_OFFERS, useCart } from '../context/CartContext'

export function Cart() {
  const { items, remove } = useCart()
  const [details, setDetails] = useState<Record<number, ProductDetails>>({})
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [retry, setRetry] = useState(0)
  const ids = [...new Set(items.map((item) => item.productId))].sort((a, b) => a - b).join(',')
  useEffect(() => {
    if (!ids) {
      setDetails({})
      setError('')
      setLoading(false)
      return
    }
    const controller = new AbortController()
    setLoading(true)
    setError('')
    Promise.all(ids.split(',').map((id) => api.product(Number(id), controller.signal)))
      .then((results) => setDetails(Object.fromEntries(results.map((result) => [result.product.id, result]))))
      .catch((e) => {
        if (!controller.signal.aborted) {
          setDetails({})
          setError(e.message)
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) setLoading(false)
      })
    return () => controller.abort()
  }, [ids, retry])
  const lines = items.map((item) => ({
    item,
    product: details[item.productId]?.product,
    offer: details[item.productId]?.offers.find((offer) => offer.id === item.offerId),
  }))
  const unavailable = lines.some(
    (line) => !line.product || !line.offer || line.offer.stock < line.item.quantity,
  )
  const overLimit = items.length > MAX_OFFERS
  const total = lines.reduce((sum, line) => sum + (line.offer?.price_cents || 0) * line.item.quantity, 0)
  return (
    <main className="mx-auto w-full max-w-[1360px] flex-1 px-4 py-8 sm:px-7">
      <p className="mb-3 text-xs text-[#b8abd2]">Home / Cart</p>
      <h1 className="text-3xl font-bold">Shopping cart</h1>
      {items.length === 0 ? (
        <div className="mt-8">
          <StateMessage>
            Your cart is empty.{' '}
            <Link className="text-[#ffdb45] underline" to="/store">
              Explore the store
            </Link>
          </StateMessage>
        </div>
      ) : (
        <div className="mt-8 grid gap-8 lg:grid-cols-[1fr_320px]">
          <section className="space-y-3">
            {loading && <StateMessage>Refreshing current prices and availability…</StateMessage>}
            {error && (
              <StateMessage error>
                Could not refresh cart: {error}.{' '}
                <button onClick={() => setRetry((n) => n + 1)} className="underline">
                  Try again
                </button>
              </StateMessage>
            )}
            {lines.map(({ item, product, offer }) => (
              <article key={item.offerId} className="flex gap-4 border border-white/10 bg-[#2b1755] p-4">
                <div className="hidden w-28 shrink-0 sm:block">
                  {product && <ProductArt product={product} />}
                </div>
                <div className="min-w-0 flex-1">
                  <Link to={`/products/${item.productId}`} className="font-bold hover:text-[#ffdb45]">
                    {product?.name || `Product #${item.productId}`}
                  </Link>
                  <p className="mt-1 text-sm text-[#c2b5d8]">
                    {offer ? `Sold by ${offer.seller_name}` : 'Offer details unavailable'}
                  </p>
                  <p className="mt-2 text-sm text-[#c2b5d8]">
                    Quantity: {item.quantity}
                    {offer ? ` · ${money(offer.price_cents)} each` : ''}
                  </p>
                  {!loading && !error && (!offer || offer.stock < item.quantity) && (
                    <p className="mt-2 text-sm text-[#ffcf77]">
                      This offer is unavailable or has insufficient stock.
                    </p>
                  )}
                  <button
                    onClick={() => remove(item.offerId)}
                    className="mt-3 text-sm text-[#ffdb45] underline"
                  >
                    Remove
                  </button>
                </div>
                <div className="whitespace-nowrap font-bold">
                  {offer ? money(offer.price_cents * item.quantity) : '—'}
                </div>
              </article>
            ))}
          </section>
          <aside className="h-fit border border-white/10 bg-[#2b1755] p-6">
            <h2 className="text-xl font-bold">Order summary</h2>
            <div className="mt-6 flex justify-between border-t border-white/10 pt-5">
              <span>Estimated total</span>
              <strong>{loading || error || unavailable ? '—' : money(total)}</strong>
            </div>
            <p className="mt-3 text-xs leading-5 text-[#c2b5d8]">
              Prices and availability can change. Checkout will confirm your order total.
            </p>
            {overLimit && (
              <StateMessage error>
                Remove offers until you have at most {MAX_OFFERS} different offers.
              </StateMessage>
            )}
            {loading || error || unavailable || overLimit ? (
              <button className="action mt-6 w-full opacity-50" disabled>
                Continue to checkout
              </button>
            ) : (
              <Link className="action mt-6 w-full" to="/checkout">
                Continue to checkout
              </Link>
            )}
          </aside>
        </div>
      )}
    </main>
  )
}
