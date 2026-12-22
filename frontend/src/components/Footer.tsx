import { Link } from 'react-router-dom'
export function Footer() {
 return <footer className="mt-auto border-t border-white/15 bg-[#230B50]"><div className="mx-auto flex max-w-[1440px] flex-col justify-between gap-6 px-4 py-10 text-sm text-[#CBBCEB] sm:flex-row sm:px-7"><div><p className="mb-2 text-lg font-bold text-white">gamespace</p><p>A digital marketplace demonstration project.</p></div><div className="flex gap-6"><Link className="hover:text-[#FFE500]" to="/store">Store</Link><Link className="hover:text-[#FFE500]" to="/login">Account</Link><Link className="hover:text-[#FFE500]" to="/orders">Orders</Link></div><p>English EU · EUR</p></div></footer>
}
