import { Link } from 'react-router-dom'
import { money, type Product } from '../api/marketplace'

export function ProductArt({ product }: { product: Product }) {
 return <div className="product-art">{product.image_url ? <img src={product.image_url} alt="" loading="lazy" onError={e => { e.currentTarget.style.display = 'none' }} /> : null}<span className="art-fallback" aria-hidden="true">{product.name.slice(0, 1)}</span><span className="art-platform">{product.platform}</span></div>
}
export function ProductCard({ product }: { product: Product }) {
 return <Link to={`/products/${product.id}`} className="product-card group"><ProductArt product={product}/><div className="flex flex-1 flex-col p-4"><p className="mb-1 text-xs font-semibold uppercase tracking-wide text-[#a993d4]">{product.platform} · {product.region}</p><h3 className="line-clamp-2 min-h-12 font-bold leading-6 group-hover:text-[#ffdb45]">{product.name}</h3><div className="mt-auto pt-5 text-xs text-[#b8abd2]">From</div><div className="mt-1 text-xl font-bold text-white">{product.price_cents === null ? 'Unavailable' : money(product.price_cents)}</div><p className="mt-2 text-xs text-[#a993d4]">Digital key</p></div></Link>
}
export function ProductGrid({ products }: { products: Product[] }) { return <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 sm:gap-5 lg:grid-cols-4 xl:grid-cols-5">{products.map(product => <ProductCard key={product.id} product={product}/>)}</div> }
