import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { accountApi, type Order } from '../api/account'
import { money } from '../api/marketplace'
import { StateMessage } from '../components/StateMessage'
import { useAuth } from '../context/AuthContext'
export function Orders() {
  const { token } = useAuth()
  const { id } = useParams()
  const [orders, setOrders] = useState<Order[] | null>(null)
  const [order, setOrder] = useState<Order | null>(null)
  const [error, setError] = useState('')
  useEffect(() => {
    if (!token) return
    const controller = new AbortController()
    setOrders(null)
    setOrder(null)
    setError('')
    ;(id
      ? accountApi.order(token, id, controller.signal).then(setOrder)
      : accountApi.orders(token, controller.signal).then((data) => setOrders(data.items))
    ).catch((e) => {
      if (!controller.signal.aborted) setError(e.message)
    })
    return () => controller.abort()
  }, [token, id])
  return (
    <main className="mx-auto w-full max-w-4xl flex-1 px-5 py-10">
      <h1 className="text-3xl font-bold">{id ? 'Order details' : 'Your orders'}</h1>
      <div className="mt-7">
        {error ? (
          <StateMessage error>Could not load orders: {error}</StateMessage>
        ) : id ? (
          !order ? (
            <StateMessage>Loading order…</StateMessage>
          ) : (
            <>
              <div className="border border-white/10 bg-[#2b1755] p-6">
                <p className="font-bold">
                  Order #{order.id} · {order.status}
                </p>
                <p className="mt-1 text-sm text-[#c2b5d8]">
                  {order.created_at} UTC · {money(order.total_cents)}
                </p>
                {order.items?.map((item) => (
                  <div key={item.id} className="mt-5 border-t border-white/10 pt-5">
                    <h2 className="font-bold">{item.product_name}</h2>
                    <p className="mt-1 text-sm text-[#c2b5d8]">
                      {item.seller_name} · {item.quantity} × {money(item.unit_price_cents)}
                    </p>
                    <p className="mt-4 text-sm font-bold">
                      Simulated digital {item.keys.length === 1 ? 'key' : 'keys'}
                    </p>
                    {item.keys.map((key) => (
                      <code key={key} className="mt-2 block break-all bg-[#1f0a4d] p-3 text-[#ffdb45]">
                        {key}
                      </code>
                    ))}
                  </div>
                ))}
              </div>
              <Link to="/orders" className="mt-5 inline-block text-[#ffdb45] underline">
                All orders
              </Link>
            </>
          )
        ) : !orders ? (
          <StateMessage>Loading orders…</StateMessage>
        ) : orders.length === 0 ? (
          <StateMessage>
            No orders yet.{' '}
            <Link className="text-[#ffdb45] underline" to="/store">
              Browse games
            </Link>
          </StateMessage>
        ) : (
          <div className="space-y-3">
            {orders.map((item) => (
              <Link
                className="flex flex-wrap justify-between gap-3 border border-white/10 bg-[#2b1755] p-5 hover:border-[#ffdb45]"
                to={`/orders/${item.id}`}
                key={item.id}
              >
                <span>
                  <strong>Order #{item.id}</strong>
                  <span className="mt-1 block text-sm text-[#c2b5d8]">
                    {item.created_at} UTC · {item.status}
                  </span>
                </span>
                <strong>{money(item.total_cents)} →</strong>
              </Link>
            ))}
          </div>
        )}
      </div>
    </main>
  )
}
