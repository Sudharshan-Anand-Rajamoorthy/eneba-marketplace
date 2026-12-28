import { useEffect, useMemo, useState, type FormEvent } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { api, money, type Product, type ProductDetails } from '../api/marketplace'
import { ProductArt, ProductGrid } from '../components/ProductCard'
import { StateMessage } from '../components/StateMessage'
import { useGameMetadata } from '../api/metadata'
import { MAX_OFFERS, MAX_QUANTITY, useCart } from '../context/CartContext'
import {
  PAYMENT_BADGES,
  getActivationSteps,
  getDemoCashbackPercent,
  loadLocalReviews,
  loadWishlist,
  parseGenres,
  saveLocalReview,
  toggleWishlist,
  type LocalReview,
} from '../data/productMock'

function RatingStars({ value }: { value: number }) {
  return (
    <span className="inline-flex gap-0.5 text-sm" aria-label={`${value.toFixed(1)} out of 5 stars`}>
      {[1, 2, 3, 4, 5].map(star => (
        <span key={star} className={star <= Math.round(value) ? 'text-[#FFE500]' : 'text-white/25'}>
          ★
        </span>
      ))}
    </span>
  )
}

export function ProductPage() {
  const { id } = useParams()
  const navigate = useNavigate()
  const [data, setData] = useState<ProductDetails | null>(null)
  const [related, setRelated] = useState<Product[]>([])
  const [error, setError] = useState('')
  const [selected, setSelected] = useState<number | null>(null)
  const [added, setAdded] = useState(false)
  const [wishlist, setWishlist] = useState<{ liked: boolean }>({ liked: false })
  const [tab, setTab] = useState<'description' | 'activation'>('description')
  const [expandedDesc, setExpandedDesc] = useState(false)
  const [reviews, setReviews] = useState<LocalReview[]>([])
  const [showReviewForm, setShowReviewForm] = useState(false)
  const [reviewAuthor, setReviewAuthor] = useState('')
  const [reviewComment, setReviewComment] = useState('')
  const [reviewScore, setReviewScore] = useState(5)
  const { add, items } = useCart()

  useEffect(() => {
    const controller = new AbortController()
    const numericId = Number(id)
    setData(null)
    setRelated([])
    setError('')
    setAdded(false)
    setExpandedDesc(false)
    setTab('description')
    setShowReviewForm(false)
    setWishlist(loadWishlist(numericId))
    setReviews(loadLocalReviews(numericId))

    api.product(numericId, controller.signal)
      .then(result => {
        setData(result)
        setSelected(result.offers.find(offer => offer.stock > 0)?.id ?? null)
        const relParams = new URLSearchParams({
          platform: result.product.platform,
          page_size: '6',
        })
        api.products(relParams, controller.signal)
          .then(list => {
            setRelated(list.items.filter(p => p.id !== result.product.id).slice(0, 5))
          })
          .catch(() => {})
      })
      .catch(e => {
        if (!controller.signal.aborted) setError(e.message)
      })
    return () => controller.abort()
  }, [id])

  const metadata = useGameMetadata(data?.product.image_url ? '' : (data?.product.name || ''))
  const offer = data?.offers.find(item => item.id === selected)
  const lowestInStockOffer = data?.offers.find(item => item.stock > 0)
  const otherOffers = data?.offers.filter(item => item.id !== selected) ?? []
  const inCart = items.find(item => item.offerId === selected)?.quantity || 0
  const genres = useMemo(() => parseGenres(data?.product.genres), [data?.product.genres])
  const activation = useMemo(() => getActivationSteps(data?.product.launcher || data?.product.platform || ''), [data?.product.launcher, data?.product.platform])
  const descriptionText = metadata.summary || data?.product.description || ''
  const reference = data?.product.original_price_cents
  const discount = offer && reference && reference > offer.price_cents
    ? Math.round((reference - offer.price_cents) * 100 / reference) : 0
  const cashbackPercent = getDemoCashbackPercent(discount)
  const cartFull = items.length >= MAX_OFFERS
  const blocked = (id: number) => cartFull && !items.some(item => item.offerId === id)

  const avgScores = useMemo(() => {
    if (reviews.length === 0) {
      return { gameplay: 0, story: 0, graphics: 0, soundtrack: 0 }
    }
    const sum = reviews.reduce(
      (acc, r) => ({
        gameplay: acc.gameplay + r.gameplay,
        story: acc.story + r.story,
        graphics: acc.graphics + r.graphics,
        soundtrack: acc.soundtrack + r.soundtrack,
      }),
      { gameplay: 0, story: 0, graphics: 0, soundtrack: 0 }
    )
    const n = reviews.length
    return {
      gameplay: sum.gameplay / n,
      story: sum.story / n,
      graphics: sum.graphics / n,
      soundtrack: sum.soundtrack / n,
    }
  }, [reviews])

  function handleBuyNow(targetOfferId?: number, targetStock?: number) {
    if (!data) return
    const chosenId = targetOfferId ?? offer?.id
    const chosenStock = targetStock ?? offer?.stock ?? 0
    if (!chosenId || chosenStock <= 0 || blocked(chosenId)) return
    const qtyInCart = items.find(item => item.offerId === chosenId)?.quantity || 0
    if (qtyInCart < chosenStock) {
      add(data.product.id, chosenId, chosenStock)
    }
    navigate('/cart')
  }

  function handleAddToCart() {
    if (!data || !offer || blocked(offer.id) || Math.min(offer.stock, MAX_QUANTITY) <= inCart) return
    add(data.product.id, offer.id, offer.stock)
    setAdded(true)
  }

  function submitReview(e: FormEvent) {
    e.preventDefault()
    if (!data || !reviewAuthor.trim() || !reviewComment.trim()) return
    const entry: LocalReview = {
      id: `${Date.now()}`,
      author: reviewAuthor.trim(),
      gameplay: reviewScore,
      story: reviewScore,
      graphics: reviewScore,
      soundtrack: reviewScore,
      comment: reviewComment.trim(),
      createdAt: new Date().toLocaleDateString('en-IE'),
    }
    setReviews(saveLocalReview(data.product.id, entry))
    setReviewAuthor('')
    setReviewComment('')
    setReviewScore(5)
    setShowReviewForm(false)
  }

  return (
    <main className="mx-auto w-full max-w-[1440px] flex-1 px-4 py-6 sm:px-7">
      {error ? (
        <StateMessage error>Could not load product: {error}</StateMessage>
      ) : !data ? (
        <StateMessage>Loading product…</StateMessage>
      ) : (
        <>
          <nav aria-label="Breadcrumb" className="mb-5 flex flex-wrap items-center gap-2 text-xs text-[#CBBCEB]">
            <Link to="/store" className="hover:text-white">Store</Link>
            <span>›</span>
            <Link to={`/store?platform=${encodeURIComponent(data.product.platform)}`} className="hover:text-white">
              {data.product.platform}
            </Link>
            <span>›</span>
            <span className="text-white">{data.product.name}</span>
          </nav>

          {/* 3-Column Hero */}
          <div className="grid gap-6 lg:grid-cols-[240px_1fr_320px] xl:grid-cols-[280px_1fr_340px]">
            {/* Left: Cover art */}
            <div>
              <div className="overflow-hidden border border-white/15 bg-[#2D0D65] shadow-xl">
                <ProductArt product={data.product} />
              </div>
              <p className="mt-3 text-center text-xs text-[#CBBCEB]">
                Works on: <span className="font-semibold text-white">{data.product.platform}</span>
              </p>
            </div>

            {/* Center: Product identity, attributes & notice */}
            <div className="flex flex-col">
              <div className="flex items-start justify-between gap-4">
                <div>
                  <div className="mb-2 flex flex-wrap items-center gap-2">
                    {discount > 0 && (
                      <span className="rounded-full border border-[#00E6C3]/50 bg-[#00E6C3]/15 px-3 py-0.5 text-xs font-bold text-[#00E6C3]">
                        Simulated deal -{discount}%
                      </span>
                    )}
                    <span className="border border-white/25 bg-[#2D0D65] px-2 py-0.5 text-[11px] font-bold uppercase text-white">
                      Digital Key
                    </span>
                  </div>
                  <h1 className="text-2xl font-black leading-tight text-white sm:text-4xl">
                    {data.product.name}
                  </h1>
                </div>

                <button
                  type="button"
                  onClick={() => setWishlist(toggleWishlist(data.product.id))}
                  aria-label={wishlist.liked ? 'Remove from wishlist' : 'Add to wishlist'}
                  className={`flex shrink-0 flex-col items-center border px-3 py-2 text-xs font-bold transition ${
                    wishlist.liked
                      ? 'border-[#FFE500] bg-[#42139A] text-[#FFE500]'
                      : 'border-white/20 bg-[#2D0D65] text-white hover:border-[#FFE500]'
                  }`}
                >
                  <span className="text-base leading-none">{wishlist.liked ? '♥' : '♡'}</span>
                </button>
              </div>

              {/* 2x2 Key Attributes */}
              <div className="mt-6 grid gap-4 border-y border-white/15 py-5 sm:grid-cols-2">
                <div className="flex items-start gap-3">
                  <span className="grid h-9 w-9 shrink-0 place-items-center rounded-full bg-[#351078] text-sm font-bold text-[#00E6C3]">◎</span>
                  <div>
                    <p className="text-sm font-bold text-white">{data.product.region}</p>
                    <p className="text-xs text-[#CBBCEB]">Simulated region availability</p>
                  </div>
                </div>
                <div className="flex items-start gap-3">
                  <span className="grid h-9 w-9 shrink-0 place-items-center rounded-full bg-[#351078] text-sm font-bold text-[#FFE500]">◆</span>
                  <div>
                    <p className="text-sm font-bold text-white">{activation.launcher}</p>
                    <p className="text-xs text-[#CBBCEB]">
                      Redeem on {data.product.platform}.{' '}
                      <button
                        type="button"
                        onClick={() => {
                          setTab('activation')
                          document.getElementById('product-details-tabs')?.scrollIntoView({ behavior: 'smooth' })
                        }}
                        className="font-semibold text-[#FFE500] hover:underline"
                      >
                        Activation guide
                      </button>
                    </p>
                  </div>
                </div>
                <div className="flex items-start gap-3">
                  <span className="grid h-9 w-9 shrink-0 place-items-center rounded-full bg-[#351078] text-sm font-bold text-[#00E6C3]">🔑</span>
                  <div>
                    <p className="text-sm font-bold text-white">Digital key</p>
                    <p className="text-xs text-[#00E6C3]">Instant simulated delivery</p>
                  </div>
                </div>
                <div className="flex items-start gap-3">
                  <span className="grid h-9 w-9 shrink-0 place-items-center rounded-full bg-[#351078] text-sm font-bold text-[#FFE500]">↺</span>
                  <div>
                    <p className="text-sm font-bold text-white">Demo purchase safety</p>
                    <p className="text-xs text-[#CBBCEB]">No real charge or payment made</p>
                  </div>
                </div>
              </div>

              {/* Important Notice Box */}
              <div className="mt-5 border border-[#FFE500]/60 bg-[#230B50] p-4">
                <p className="flex items-center gap-2 text-sm font-bold text-[#FFE500]">
                  <span>ⓘ</span>
                  <span>Important Notice</span>
                </p>
                <p className="mt-1.5 text-xs leading-5 text-[#e4daf5]">
                  All prices, sellers, stock levels, cashback labels and digital keys on this marketplace are{' '}
                  <strong>simulated demonstration data</strong> for the internship assignment. Generated keys appear in your private order history after checkout and cannot redeem real games.
                </p>
              </div>
            </div>

            {/* Right: Sticky Purchase Panel */}
            <aside className="space-y-4 lg:sticky lg:top-6 lg:self-start">
              <div className="border border-white/15 bg-[#42139A] p-5 shadow-xl">
                <p className="text-[11px] font-bold uppercase tracking-wider text-[#CBBCEB]">Featured Offer</p>
                {offer ? (
                  <>
                    <div className="mt-2 flex flex-wrap items-baseline gap-2.5">
                      <span className="text-3xl font-black text-white">{money(offer.price_cents)}</span>
                      {data.product.original_price_cents && data.product.original_price_cents > offer.price_cents && (
                        <s className="text-sm text-[#CBBCEB]">{money(data.product.original_price_cents)}</s>
                      )}
                      {discount > 0 && (
                        <span className="text-xs font-extrabold text-[#a6e84c]">-{discount}%</span>
                      )}
                    </div>
                    <p className="mt-2 flex items-center gap-2 text-xs text-[#00E6C3]">
                      <span className="font-bold">+{cashbackPercent}% Demo cashback</span>
                      <span className="rounded-full border border-[#00E6C3]/40 px-2 py-0.5 text-[10px]">Simulated</span>
                    </p>
                    <p className="mt-2 text-xs text-[#e0d5f5]">
                      Seller: <strong className="text-white">{offer.seller_name}</strong> ·{' '}
                      <span>{offer.stock} in stock</span>
                    </p>
                  </>
                ) : (
                  <p className="mt-2 text-lg font-bold text-white">Currently unavailable</p>
                )}

                <div className="mt-5 flex gap-2">
                  <button
                    type="button"
                    disabled={!offer || blocked(offer.id) || offer.stock <= 0}
                    onClick={() => handleBuyNow()}
                    className="action flex-1 text-sm"
                  >
                    Buy now
                  </button>
                  <button
                    type="button"
                    aria-label="Add to cart"
                    disabled={!offer || blocked(offer.id) || Math.min(offer.stock, MAX_QUANTITY) <= inCart}
                    onClick={handleAddToCart}
                    className="grid h-12 w-12 shrink-0 place-items-center border border-white/40 bg-[#2D0D65] text-lg text-white transition hover:border-[#FFE500] hover:text-[#FFE500] disabled:opacity-40"
                  >
                    +🛒
                  </button>
                </div>

                {offer && Math.min(offer.stock, MAX_QUANTITY) <= inCart && (
                  <p className="mt-2 text-xs text-[#FFE500]">Maximum available quantity already in your cart.</p>
                )}
                {cartFull && (
                  <p className="mt-2 text-xs text-[#FFE500]">Cart limit reached ({MAX_OFFERS} different offers). <Link className="underline" to="/cart">Review cart</Link></p>
                )}
                {added && (
                  <p role="status" className="mt-2 text-xs text-[#00E6C3]">
                    Added to cart. <Link className="font-bold underline" to="/cart">View cart</Link>
                  </p>
                )}
              </div>

              <div className="border border-white/15 bg-[#230B50] p-4">
                <p className="text-xs font-bold text-white">Safe Checkout Guaranteed (Simulated)</p>
                <p className="mt-1 text-[11px] text-[#CBBCEB]">Accepted demo payment methods:</p>
                <div className="mt-3 grid grid-cols-3 gap-1.5">
                  {PAYMENT_BADGES.map(badge => (
                    <span
                      key={badge.name}
                      className={`grid place-items-center py-1.5 text-[10px] font-extrabold ${badge.bg}`}
                    >
                      {badge.name}
                    </span>
                  ))}
                </div>
              </div>
            </aside>
          </div>

          {/* Seller Offers Comparison */}
          <section className="mt-12">
            <h2 className="mb-1 text-xl font-bold text-white">Recommended offer</h2>
            <p className="mb-4 text-xs text-[#CBBCEB]">All sellers, prices and stock are simulated demonstration data.</p>

            {offer ? (() => {
              return (
                <div className="flex flex-wrap items-center justify-between gap-4 border border-[#FFE500] bg-[#351078] p-5">
                  <div className="min-w-44">
                    <p className="text-base font-bold text-white">
                      {offer.seller_name}
                    </p>
                    <p className="mt-1 text-xs text-[#e0d5f5]">
                      {offer.stock} in stock
                    </p>
                  </div>
                  <div className="flex items-center gap-5">
                    <div className="text-right">
                      <p className="text-xl font-black text-white">{money(offer.price_cents)}</p>
                      <p className="text-[11px] font-semibold text-[#00E6C3]">+{cashbackPercent}% Demo cashback</p>
                    </div>
                    <button
                      type="button"
                      disabled={blocked(offer.id) || offer.stock <= 0}
                      onClick={() => handleBuyNow(offer.id, offer.stock)}
                      className="action px-5 py-2.5 text-sm"
                    >
                      Buy now
                    </button>
                  </div>
                </div>
              )
            })() : (
              <StateMessage>No in-stock offers available for this product.</StateMessage>
            )}

            {otherOffers.length > 0 && (
              <div className="mt-6">
                <h3 className="mb-3 text-base font-bold text-white">
                  {otherOffers.length} other {otherOffers.length === 1 ? 'offer' : 'offers'}
                </h3>
                <div className="space-y-2">
                  {otherOffers.map(item => {
                    const isLowest = lowestInStockOffer?.id === item.id
                    return (
                      <div
                        key={item.id}
                        className={`flex flex-wrap items-center justify-between gap-4 border border-white/15 bg-[#230B50] p-4 transition hover:bg-[#2D0D65] ${item.stock === 0 ? 'opacity-60' : ''}`}
                      >
                        <label className="flex min-w-44 flex-1 cursor-pointer items-center gap-3">
                          <input
                            type="radio"
                            name="offer"
                            checked={item.id === selected}
                            disabled={item.stock === 0}
                            onChange={() => {
                              setSelected(item.id)
                              setAdded(false)
                            }}
                            className="h-4 w-4 accent-[#FFE500]"
                          />
                          <div>
                            <p className="text-sm font-bold text-white">
                              {item.seller_name}
                              {isLowest && (
                                <span className="ml-2 border border-[#00E6C3]/50 bg-[#00E6C3]/10 px-1.5 py-0.5 text-[10px] font-bold uppercase text-[#00E6C3]">
                                  Lowest price
                                </span>
                              )}
                            </p>
                            <p className="text-xs text-[#CBBCEB]">
                              {item.stock > 0 ? `${item.stock} available` : 'Out of stock'}
                            </p>
                          </div>
                        </label>
                        <div className="flex items-center gap-4">
                          <strong className="text-lg text-white">{money(item.price_cents)}</strong>
                          <button
                            type="button"
                            disabled={blocked(item.id) || item.stock === 0}
                            onClick={() => handleBuyNow(item.id, item.stock)}
                            className="border border-white/40 bg-[#2D0D65] px-4 py-2 text-xs font-bold text-white transition hover:border-[#FFE500] hover:text-[#FFE500] disabled:opacity-40"
                          >
                            Buy now
                          </button>
                        </div>
                      </div>
                    )
                  })}
                </div>
              </div>
            )}
          </section>

          {/* Gamers Also Viewed */}
          {related.length > 0 && (
            <section className="mt-14">
              <div className="mb-5 flex items-center justify-between gap-4">
                <h2 className="text-2xl font-bold text-white">Gamers also viewed</h2>
                <Link
                  to={`/store?platform=${encodeURIComponent(data.product.platform)}`}
                  className="text-sm font-bold text-[#FFE500] hover:underline"
                >
                  Show all →
                </Link>
              </div>
              <ProductGrid products={related} />
            </section>
          )}

          {/* Reviews Summary (Mock local storage) */}
          <section className="mt-14 border border-white/15 bg-[#230B50] p-6">
            <div className="flex flex-wrap items-center justify-between gap-4">
              <div>
                <h2 className="text-xl font-bold text-white">Reviews: {reviews.length}</h2>
                <p className="text-xs text-[#CBBCEB]">Local browser demo reviews (not persisted to the backend).</p>
              </div>
              <button
                type="button"
                onClick={() => setShowReviewForm(prev => !prev)}
                className="border border-white/40 bg-[#2D0D65] px-4 py-2 text-xs font-bold text-white transition hover:border-[#FFE500] hover:text-[#FFE500]"
              >
                {showReviewForm ? 'Cancel' : 'Review now'}
              </button>
            </div>

            <div className="mt-5 grid grid-cols-2 gap-4 sm:grid-cols-4">
              {[
                ['Gameplay', avgScores.gameplay],
                ['Story', avgScores.story],
                ['Graphics', avgScores.graphics],
                ['Soundtrack', avgScores.soundtrack],
              ].map(([label, val]) => (
                <div key={String(label)}>
                  <p className="text-xs text-[#CBBCEB]">{label}</p>
                  <RatingStars value={Number(val)} />
                </div>
              ))}
            </div>

            {showReviewForm && (
              <form onSubmit={submitReview} className="mt-6 space-y-3 border-t border-white/10 pt-5">
                <div className="grid gap-3 sm:grid-cols-2">
                  <input
                    className="field"
                    placeholder="Your display name"
                    required
                    maxLength={40}
                    value={reviewAuthor}
                    onChange={e => setReviewAuthor(e.target.value)}
                  />
                  <select
                    className="field"
                    value={reviewScore}
                    onChange={e => setReviewScore(Number(e.target.value))}
                  >
                    <option value={5}>5 / 5 — Excellent</option>
                    <option value={4}>4 / 5 — Very good</option>
                    <option value={3}>3 / 5 — Good</option>
                    <option value={2}>2 / 5 — Fair</option>
                    <option value={1}>1 / 5 — Poor</option>
                  </select>
                </div>
                <textarea
                  className="field min-h-20"
                  placeholder="Share your thoughts about this game..."
                  required
                  maxLength={400}
                  value={reviewComment}
                  onChange={e => setReviewComment(e.target.value)}
                />
                <button type="submit" className="action px-5 py-2 text-sm">Submit demo review</button>
              </form>
            )}

            {reviews.length > 0 && (
              <div className="mt-6 space-y-3 border-t border-white/10 pt-5">
                {reviews.map(r => (
                  <div key={r.id} className="border border-white/10 bg-[#2D0D65] p-4">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <p className="text-sm font-bold text-white">{r.author}</p>
                      <span className="text-xs text-[#CBBCEB]">{r.createdAt}</span>
                    </div>
                    <RatingStars value={r.gameplay} />
                    <p className="mt-2 text-sm text-[#e6dcf7]">{r.comment}</p>
                  </div>
                ))}
              </div>
            )}
          </section>

          {/* Product Details Tabs */}
          <section id="product-details-tabs" className="mt-12">
            <h2 className="mb-4 text-xl font-bold text-white">Product Details</h2>

            {genres.length > 0 && (
              <div className="mb-5 flex flex-wrap gap-2">
                {genres.map(g => (
                  <Link
                    key={g}
                    to={`/store?category=${encodeURIComponent(g)}`}
                    className="border border-white/20 bg-[#2D0D65] px-3 py-1 text-xs font-semibold text-[#e6dcf7] transition hover:border-[#FFE500] hover:text-[#FFE500]"
                  >
                    {g}
                  </Link>
                ))}
              </div>
            )}

            <div className="border border-white/15 bg-[#230B50]">
              <div className="flex border-b border-white/15 bg-[#2D0D65]">
                <button
                  type="button"
                  onClick={() => setTab('description')}
                  className={`px-5 py-3 text-sm font-bold transition ${
                    tab === 'description'
                      ? 'border-b-2 border-[#FFE500] text-white'
                      : 'text-[#CBBCEB] hover:text-white'
                  }`}
                >
                  Description
                </button>
                <button
                  type="button"
                  onClick={() => setTab('activation')}
                  className={`px-5 py-3 text-sm font-bold transition ${
                    tab === 'activation'
                      ? 'border-b-2 border-[#FFE500] text-white'
                      : 'text-[#CBBCEB] hover:text-white'
                  }`}
                >
                  Activation guide
                </button>
              </div>

              <div className="p-6">
                {tab === 'description' ? (
                  <div>
                    <h3 className="text-lg font-bold text-white">{data.product.name} ({data.product.platform})</h3>
                    <p className={`mt-3 max-w-3xl text-sm leading-7 text-[#e0d5f5] ${!expandedDesc ? 'line-clamp-5' : ''}`}>
                      {descriptionText}
                    </p>
                    {descriptionText.length > 260 && (
                      <button
                        type="button"
                        onClick={() => setExpandedDesc(prev => !prev)}
                        className="mt-3 text-xs font-bold text-[#FFE500] hover:underline"
                      >
                        {expandedDesc ? 'Show less' : 'Read more'}
                      </button>
                    )}
                  </div>
                ) : (
                  <div>
                    <h3 className="text-lg font-bold text-white">How to activate on {activation.launcher}</h3>
                    <ol className="mt-3 list-decimal space-y-2 pl-5 text-sm leading-6 text-[#e0d5f5]">
                      {activation.steps.map(step => (
                        <li key={step}>{step}</li>
                      ))}
                    </ol>
                    <p className="mt-4 text-xs text-[#CBBCEB]">
                      Note: keys generated by this marketplace are simulated demonstration codes and cannot be redeemed on real storefronts.
                    </p>
                  </div>
                )}
              </div>
            </div>
          </section>

          {/* Other Details */}
          <section className="mt-8 border border-white/15 bg-[#230B50] p-6">
            <h2 className="mb-4 text-lg font-bold text-white">Other details</h2>
            <dl className="grid gap-3 text-sm sm:grid-cols-2 lg:grid-cols-4">
              <div>
                <dt className="text-xs text-[#CBBCEB]">Platform</dt>
                <dd className="mt-0.5 font-semibold text-white">{data.product.platform}</dd>
              </div>
              <div>
                <dt className="text-xs text-[#CBBCEB]">Region</dt>
                <dd className="mt-0.5 font-semibold text-white">{data.product.region}</dd>
              </div>
              <div>
                <dt className="text-xs text-[#CBBCEB]">Delivery</dt>
                <dd className="mt-0.5 font-semibold text-[#00E6C3]">Instant simulated digital key</dd>
              </div>
              <div>
                <dt className="text-xs text-[#CBBCEB]">Categories</dt>
                <dd className="mt-0.5 font-semibold text-white">{genres.length ? genres.join(', ') : 'General'}</dd>
              </div>
            </dl>
          </section>
        </>
      )}
    </main>
  )
}
