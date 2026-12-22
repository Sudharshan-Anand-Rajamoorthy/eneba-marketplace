import { Link } from 'react-router-dom'
export function Footer() {
 return <footer className="mt-auto border-t border-white/10 bg-[#18053e]"><div className="mx-auto flex max-w-7xl flex-col justify-between gap-6 px-5 py-10 text-sm text-muted sm:flex-row lg:px-8"><div><p className="mb-2 text-lg font-bold text-white">gamespace</p><p>A digital marketplace project.</p></div><div className="flex gap-6"><Link className="hover:text-white" to="/store">Store</Link><Link className="hover:text-white" to="/login">Account</Link><Link className="hover:text-white" to="/orders">Orders</Link></div><p>English EU · EUR</p></div></footer>
}
