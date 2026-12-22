import { Link } from 'react-router-dom'
import { money, type Product } from '../api/marketplace'
import { useGameMetadata } from '../api/metadata'

export function ProductArt({ product }: { product: Product }) {
 const { image } = useGameMetadata(product.name)
 return <div className="product-art">{(product.image_url || image) && <img src={product.image_url || image} alt="" loading="lazy" onError={e => { e.currentTarget.style.display = 'none' }} />}<span className="art-fallback" aria-hidden="true">{product.name.slice(0, 1)}</span><span className="art-platform">{product.platform}</span></div>
}
export function ProductCard({ product }: { product: Product }) {
 const discount = product.original_price_cents && product.price_cents !== null && product.original_price_cents > product.price_cents ? Math.round((1 - product.price_cents / product.original_price_cents) * 100) : 0
 return <Link to={`/products/${product.id}`} className="product-card group"><ProductArt product={product}/><div className="flex flex-1 flex-col p-4"><h3 className="line-clamp-2 min-h-12 font-bold leading-6 group-hover:text-[#ffdb45]">{product.name}</h3><p className="mt-2 text-xs font-bold uppercase text-[#72e1c2]">{product.region}</p><div className="mt-auto pt-4 text-xs text-[#b8abd2]">From {discount > 0 && <><s>{money(product.original_price_cents!)}</s> <span className="font-bold text-[#a6e84c]">-{discount}%</span></>}</div><div className="mt-1 text-xl font-bold text-white">{product.price_cents === null ? 'Unavailable' : money(product.price_cents)}</div><p className="mt-2 text-xs text-[#a993d4]">Digital key · {product.platform}</p></div></Link>
}
export function ProductGrid({ products }: { products: Product[] }) { return <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 sm:gap-5 lg:grid-cols-4 xl:grid-cols-5">{products.map(product => <ProductCard key={product.id} product={product}/>)}</div> }
