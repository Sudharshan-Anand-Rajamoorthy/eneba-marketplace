import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { accountApi, ApiError, type CheckoutItem, type Quote } from '../api/account'
import { money } from '../api/marketplace'
import { StateMessage } from '../components/StateMessage'
import { useAuth } from '../context/AuthContext'
import { cartSignature, MAX_OFFERS, readCart, useCart } from '../context/CartContext'

type ReviewLine = CheckoutItem & { product_name?: string; seller_name?: string }
type Pending = { userId: number; key: string; items: ReviewLine[] }

function readPending(storageKey: string, userId: number): Pending | null {
  try {
    const data = JSON.parse(localStorage.getItem(storageKey) || 'null')
    if (data?.userId !== userId || typeof data.key !== 'string' || !Array.isArray(data.items)) return null
    if (
      !data.items.length ||
      !data.items.every(
        (line: ReviewLine) =>
          Number.isSafeInteger(line?.offer_id) &&
          line.offer_id > 0 &&
          Number.isSafeInteger(line.quantity) &&
          line.quantity > 0 &&
          Number.isSafeInteger(line.unit_price_cents) &&
          line.unit_price_cents >= 0,
      )
    )
      return null
    return data
  } catch {
    return null
  }
}

function signatureOf(lines: CheckoutItem[]) {
  return JSON.stringify(lines.map(({ offer_id, quantity }) => ({ offer_id, quantity })))
}

function Summary({ lines }: { lines: ReviewLine[] }) {
  const total = lines.reduce((sum, line) => sum + line.quantity * line.unit_price_cents, 0)
  return (
    <>
      {lines.map((line) => (
        <div className="flex justify-between gap-4 border-b border-white/10 py-4" key={line.offer_id}>
          <div>
            <p className="font-bold">{line.product_name || `Offer #${line.offer_id}`}</p>
            <p className="text-sm text-[#c2b5d8]">
              {line.seller_name || 'Seller unavailable'} · {line.quantity} × {money(line.unit_price_cents)}
            </p>
          </div>
          <strong>{money(line.quantity * line.unit_price_cents)}</strong>
        </div>
      ))}
      <div className="flex justify-between py-5 text-lg">
        <strong>Total</strong>
        <strong>{money(total)}</strong>
      </div>
    </>
  )
}

export function Checkout() {
  const { token, user } = useAuth()
  const userId = user!.id
  const storageKey = `gamespace-pending-checkout-${userId}`
  const { items, clearPurchasedCart } = useCart()
  const navigate = useNavigate()
  const [pending, setPending] = useState(() => readPending(storageKey, userId))
  const [quote, setQuote] = useState<Quote | null>(null)
  const [quoteError, setQuoteError] = useState('')
  const [paymentError, setPaymentError] = useState('')
  const [busy, setBusy] = useState(false)
  const [retry, setRetry] = useState(0)
  const signature = cartSignature(items)
  const changed = pending && signatureOf(pending.items) !== signature
  const overLimit = items.length > MAX_OFFERS
  const legacy = pending?.items.some((line) => !line.product_name || !line.seller_name)

  useEffect(() => {
    function sync(event: StorageEvent) {
      if (event.key === storageKey || event.key === null) setPending(readPending(storageKey, userId))
    }
    window.addEventListener('storage', sync)
    return () => window.removeEventListener('storage', sync)
  }, [storageKey, userId])

  useEffect(() => {
    setQuote(null)
    setQuoteError('')
    if (pending ? !legacy : overLimit || !items.length) return
    const controller = new AbortController()
    // Older saved attempts lack labels. Look up names without changing the saved prices.
    const request = pending ? signatureOf(pending.items) : signature
    accountApi
      .quote(JSON.parse(request), controller.signal)
      .then((result) => {
        if (!controller.signal.aborted) setQuote(result)
      })
      .catch((error) => {
        if (!controller.signal.aborted) setQuoteError(error.message)
      })
    return () => controller.abort()
  }, [signature, pending, legacy, overLimit, items.length, retry])

  const currentQuote = quote && signatureOf(quote.items) === signature ? quote : null
  const lines = pending
    ? pending.items.map((line) => {
        const labels = quote?.items.find((item) => item.offer_id === line.offer_id)
        return { ...labels, ...line }
      })
    : currentQuote?.items

  async function submit(discard = false) {
    if (!token || busy) return
    setBusy(true)
    setPaymentError('')
    try {
      if (!navigator.locks)
        throw new Error('Checkout requires a browser supporting Web Locks on HTTPS or localhost.')
      await navigator.locks.request('gamespace-checkout', { ifAvailable: true }, async (lock) => {
        if (!lock) throw new Error('Another tab is processing checkout. Wait for it to finish.')
        // Recheck shared state under the lock, even if a storage event has not arrived yet.
        const saved = readPending(storageKey, userId)
        if (saved?.key !== pending?.key || cartSignature(readCart()) !== signature) {
          setPending(saved)
          throw new Error('Your cart or checkout changed in another tab. Review it before continuing.')
        }
        if (discard) {
          localStorage.removeItem(storageKey)
          setPending(null)
          return
        }
        if (changed || overLimit || !lines?.length) return
        const attempt = saved ?? { userId, key: crypto.randomUUID(), items: lines }
        if (!saved) {
          localStorage.setItem(storageKey, JSON.stringify(attempt))
          setPending(attempt)
        }
        const payload = attempt.items.map(({ offer_id, quantity, unit_price_cents }) => ({
          offer_id,
          quantity,
          unit_price_cents,
        }))
        try {
          const order = await accountApi.checkout(token, attempt.key, payload)
          clearPurchasedCart(signature)
          localStorage.removeItem(storageKey)
          navigate(`/orders/${order.id}`, { replace: true })
        } catch (error) {
          // A definitive rejection needs a new quote. Ambiguous failures keep the same key.
          if (error instanceof ApiError && (error.status === 400 || error.status === 409)) {
            localStorage.removeItem(storageKey)
            setPending(null)
            setRetry((n) => n + 1)
          }
          throw error
        }
      })
    } catch (error) {
      setPaymentError(error instanceof Error ? error.message : 'Checkout failed')
    } finally {
      setBusy(false)
    }
  }

  return (
    <main className="mx-auto w-full max-w-3xl flex-1 px-5 py-10">
      <p className="mb-3 text-xs text-[#b8abd2]">Cart / Checkout</p>
      <h1 className="text-3xl font-bold">Checkout</h1>
      <p className="mt-2 text-sm text-[#c2b5d8]">Simulated payment only. No real money is charged.</p>
      <div className="mt-8 space-y-4">
        {paymentError && <StateMessage error>{paymentError}</StateMessage>}
        {quoteError && (
          <StateMessage error>
            {quoteError}{' '}
            <button className="underline" onClick={() => setRetry((n) => n + 1)}>
              Refresh quote
            </button>
          </StateMessage>
        )}
        {pending && (
          <StateMessage>
            {changed
              ? 'Your cart changed. This earlier checkout cannot be retried with the new cart.'
              : 'A previous checkout is awaiting confirmation. Retry uses the same order request.'}{' '}
            Check{' '}
            <Link className="underline" to="/orders">
              order history
            </Link>{' '}
            before discarding an attempt. Discarding does not cancel a paid order.
          </StateMessage>
        )}
        {!pending && overLimit ? (
          <StateMessage error>
            Reduce your cart to {MAX_OFFERS} different offers before checkout.
          </StateMessage>
        ) : !pending && !items.length ? (
          <StateMessage>
            Your cart is empty.{' '}
            <Link className="underline text-[#ffdb45]" to="/store">
              Browse games
            </Link>
          </StateMessage>
        ) : !lines || (legacy && !quote && !quoteError) ? (
          !quoteError && <StateMessage>Checking current prices and stock…</StateMessage>
        ) : !pending && currentQuote?.items.some((line) => line.quantity > line.stock) ? (
          <StateMessage error>Insufficient stock. Update your cart.</StateMessage>
        ) : (
          <div className="border border-white/10 bg-[#2b1755] p-6">
            <h2 className="text-xl font-bold">{pending ? 'Pending checkout' : 'Review your order'}</h2>
            <Summary lines={lines} />
            {!changed && !overLimit && (
              <button className="action w-full" onClick={() => submit()} disabled={busy}>
                {busy ? 'Processing…' : pending ? 'Retry checkout' : 'Confirm simulated payment'}
              </button>
            )}
            {pending && (
              <button disabled={busy} className="mt-4 underline" onClick={() => submit(true)}>
                Discard pending attempt and review current cart
              </button>
            )}
            <p className="mt-3 text-xs text-[#c2b5d8]">
              Prices and stock are checked again when you confirm.
            </p>
          </div>
        )}
        <Link className="inline-block text-sm text-[#ffdb45] underline" to="/cart">
          Back to cart
        </Link>
      </div>
    </main>
  )
}
