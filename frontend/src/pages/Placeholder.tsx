import { Link, useLocation } from 'react-router-dom'
const names: Record<string, string> = { '/store': 'Store', '/cart': 'Your cart', '/login': 'Log in', '/register': 'Create an account', '/checkout': 'Checkout', '/orders': 'Your orders' }
export function Placeholder() {
 const { pathname } = useLocation()
 const title = names[pathname] ?? (pathname.startsWith('/products/') ? 'Product details' : pathname.startsWith('/orders/') ? 'Order details' : 'Page not found')
 return <main className="mx-auto w-full max-w-7xl flex-1 px-5 py-16 lg:px-8"><p className="mb-3 text-sm text-muted"><Link to="/" className="hover:text-white">Home</Link> / {title}</p><h1 className="text-3xl font-bold">{title}</h1><div className="mt-8 max-w-2xl rounded-sm border border-white/10 bg-panel p-8"><p className="text-lg font-semibold">This page is coming soon.</p><p className="mt-2 text-sm leading-6 text-muted">The marketplace foundation is being built. This feature is not available yet.</p><Link to="/" className="mt-6 inline-block text-sm font-bold text-accent hover:underline">Back to home →</Link></div></main>
}
