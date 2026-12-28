import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { accountApi, ApiError, type CheckoutItem, type Quote } from '../api/account'
import { money } from '../api/marketplace'
import { StateMessage } from '../components/StateMessage'
import { useAuth } from '../context/AuthContext'
import { MAX_OFFERS, useCart } from '../context/CartContext'
type Pending = { userId:number; key:string; items:CheckoutItem[] }
const pendingKey=(userId:number)=>`gamespace-pending-checkout-${userId}`
function readPending(userId:number):Pending|null { try { const data=JSON.parse(localStorage.getItem(pendingKey(userId))||'null') as Pending|null; return data?.userId===userId && typeof data.key==='string' && Array.isArray(data.items) ? data : null } catch { return null } }
export function Checkout() {
 const {token,user}=useAuth(); const {items,removePurchased}=useCart(); const navigate=useNavigate(); const [quote,setQuote]=useState<Quote|null>(null); const [error,setError]=useState(''); const [loading,setLoading]=useState(false); const [busy,setBusy]=useState(false); const [pending,setPending]=useState<Pending|null>(()=>readPending(user!.id)); const [retry,setRetry]=useState(0)
 const overLimit = items.length > MAX_OFFERS
 const cartSignature=JSON.stringify(items.map(item=>({offer_id:item.offerId,quantity:item.quantity})))
 useEffect(()=>{ if(pending || overLimit || !items.length) return; const controller=new AbortController(); setLoading(true); setError(''); setQuote(null); accountApi.quote(JSON.parse(cartSignature),controller.signal).then(setQuote).catch(e=>{if(!controller.signal.aborted)setError(e.message)}).finally(()=>{if(!controller.signal.aborted)setLoading(false)}); return ()=>controller.abort() },[cartSignature,pending,retry])
 async function pay() {
  if(!token || !user || busy) return
  let attempt=pending
  if(!attempt) { if(!quote || overLimit || quote.items.some(line => line.quantity > line.stock)) return; attempt={userId:user.id,key:crypto.randomUUID(),items:quote.items.map(item=>({offer_id:item.offer_id,quantity:item.quantity,unit_price_cents:item.unit_price_cents}))}; try { localStorage.setItem(pendingKey(user.id),JSON.stringify(attempt)) } catch { setError('Unable to save checkout safely. Enable browser storage and try again.'); return }; setPending(attempt) }
  setBusy(true); setError('')
  try { const order=await accountApi.checkout(token,attempt.key,attempt.items); localStorage.removeItem(pendingKey(user.id)); setPending(null); removePurchased(attempt.items); navigate(`/orders/${order.id}`,{replace:true}) }
  catch(e) { if(e instanceof ApiError && (e.status===400 || e.status===409)) { localStorage.removeItem(pendingKey(user.id)); setPending(null) }; setError(e instanceof Error?e.message:'Checkout failed') }
  finally {setBusy(false)}
 }
 return <main className="mx-auto w-full max-w-3xl flex-1 px-5 py-10"><p className="mb-3 text-xs text-[#b8abd2]">Cart / Checkout</p><h1 className="text-3xl font-bold">Checkout</h1><p className="mt-2 text-sm text-[#c2b5d8]">Simulated payment only. No real money is charged.</p><div className="mt-8 space-y-4">{error && <StateMessage error>{error} {pending?'Retry to safely recover the same order.':<button className="underline" onClick={()=>setRetry(n=>n+1)}>Refresh quote</button>}</StateMessage>}{pending ? <div className="border border-white/10 bg-[#2b1755] p-6"><p>A previous checkout is awaiting confirmation. Retry to recover its result without creating a duplicate order.</p><button className="action mt-5" disabled={busy} onClick={pay}>{busy?'Checking…':'Retry checkout'}</button></div> : overLimit ? <StateMessage error>Reduce your cart to {MAX_OFFERS} different offers before checkout.</StateMessage> : !items.length ? <StateMessage>Your cart is empty. <Link className="underline text-[#ffdb45]" to="/store">Browse games</Link></StateMessage> : loading ? <StateMessage>Checking current prices and stock…</StateMessage> : quote?.items.some(line => line.quantity > line.stock) ? <StateMessage error>Insufficient stock. Update your cart.</StateMessage> : quote ? <div className="border border-white/10 bg-[#2b1755] p-6"><h2 className="text-xl font-bold">Review your order</h2>{quote.items.map(item=><div className="flex justify-between gap-4 border-b border-white/10 py-4" key={item.offer_id}><div><p className="font-bold">{item.product_name}</p><p className="text-sm text-[#c2b5d8]">{item.seller_name} · {item.quantity} × {money(item.unit_price_cents)}</p></div><strong>{money(item.quantity*item.unit_price_cents)}</strong></div>)}<div className="flex justify-between py-5 text-lg"><strong>Total</strong><strong>{money(quote.total_cents)}</strong></div><button className="action w-full" onClick={pay} disabled={busy}>{busy?'Processing…':'Confirm simulated payment'}</button><p className="mt-3 text-xs text-[#c2b5d8]">Prices and stock are checked again when you confirm.</p></div> : null}<Link className="inline-block text-sm text-[#ffdb45] underline" to="/cart">Back to cart</Link></div></main>
}
