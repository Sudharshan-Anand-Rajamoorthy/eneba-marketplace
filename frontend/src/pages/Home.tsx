import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api, type HomeBlock, type HomePlatform, type Promotion } from '../api/marketplace'
import { ProductGrid } from '../components/ProductCard'
import { StateMessage } from '../components/StateMessage'

const PLATFORM_COLORS: Record<string, string> = {
  PC: 'from-[#35207c] to-[#1e1147]', 'PlayStation 4': 'from-[#1a3365] to-[#161a3f]',
  'Xbox One': 'from-[#1b4d2e] to-[#152922]', 'Nintendo Switch': 'from-[#6d1f2f] to-[#2e1131]',
}

export function Home() {
  const [blocks, setBlocks] = useState<HomeBlock[] | null>(null)
  const [platforms, setPlatforms] = useState<HomePlatform[]>([])
  const [promo, setPromo] = useState<Promotion>()
  const [error, setError] = useState('')
  useEffect(() => {
    const controller = new AbortController()
    api.home(controller.signal)
      .then(data => { setBlocks(data.items); setPromo(data.promotion); setPlatforms(data.platforms ?? []) })
      .catch(e => { if (!controller.signal.aborted) setError(e.message) })
    return () => controller.abort()
  }, [])

  const renderPlatformRow = () => (
    <section aria-labelledby="explore-platforms-heading">
      <div className="mb-5 flex items-center justify-between gap-4">
        <h2 id="explore-platforms-heading" className="text-2xl font-bold">Explore by platform</h2>
        <Link to="/store" className="text-sm font-bold text-[#ffdb45] hover:underline">Show all →</Link>
      </div>
      <div className="grid grid-cols-2 gap-3 sm:gap-5 lg:grid-cols-4">
        {platforms.map(p => (
          <Link
            key={p.platform}
            to={`/store?platform=${encodeURIComponent(p.platform)}`}
            className={`group flex flex-col justify-between border border-white/10 bg-gradient-to-br ${PLATFORM_COLORS[p.platform] || 'from-[#35207c] to-[#1e1147]'} p-5 transition duration-200 hover:-translate-y-0.5 hover:border-[#ffdb45]`}
          >
            <span className="text-xs font-bold uppercase tracking-wider text-[#ffdb45]">Platform</span>
            <div className="mt-4">
              <h3 className="text-lg font-extrabold text-white group-hover:text-[#ffdb45]">{p.label}</h3>
              <p className="mt-1 text-xs text-[#d6cae9]">{p.description}</p>
            </div>
          </Link>
        ))}
      </div>
    </section>
  )

  return (
    <main className="mx-auto w-full max-w-[1440px] flex-1 px-4 py-8 sm:px-7">
      <p className="mb-5 text-sm text-[#c2b5d8]">All offers, reference prices and discounts are simulated demonstration data.</p>
      {error ? (
        <StateMessage error>Could not load the homepage: {error}</StateMessage>
      ) : !blocks ? (
        <StateMessage>Loading homepage…</StateMessage>
      ) : blocks.length === 0 ? (
        <StateMessage>No collections are available yet.</StateMessage>
      ) : (
        <div className="space-y-12">
          {blocks.map(block => {
            if (block.type === 'banner') {
              return (
                <div key={block.id} className="space-y-10">
                  <section
                    className="hero-banner border border-white/10"
                    style={block.image_url ? { backgroundImage: `linear-gradient(90deg, rgba(28,8,66,.96), rgba(54,24,107,.5)), url(${JSON.stringify(block.image_url)})` } : undefined}
                  >
                    <div className="relative max-w-2xl">
                      <p className="mb-3 text-xs font-bold uppercase tracking-[.2em] text-[#ffdb45]">{promo?.tagline}</p>
                      <h1 className="text-3xl font-black leading-tight sm:text-5xl">{block.title}</h1>
                      <p className="mt-4 max-w-xl text-sm text-[#e0d6f2] sm:text-base">
                        {block.description}
                      </p>
                      <div className="mt-7 flex flex-wrap gap-3">
                        {promo?.primary_label && block.link_url?.startsWith('/') && !block.link_url.startsWith('//') && (
                          <Link className="action" to={block.link_url}>{promo.primary_label}</Link>
                        )}
                        {promo?.secondary_label && promo.secondary_url.startsWith('/') && !promo.secondary_url.startsWith('//') && (
                          <Link className="inline-flex items-center justify-center border border-white/30 px-5 py-3 text-sm font-bold text-white transition hover:border-[#ffdb45] hover:text-[#ffdb45]" to={promo.secondary_url}>
                            {promo.secondary_label}
                          </Link>
                        )}
                      </div>
                    </div>
                  </section>
                  {renderPlatformRow()}
                </div>
              )
            }
            if (block.type === 'products') {
              return (
                <section key={block.id}>
                  <div className="mb-5 flex items-center justify-between gap-4">
                    <div>
                      <h2 className="text-2xl font-bold">{block.title}</h2>
                    </div>
                    {block.link_url?.startsWith('/') && !block.link_url.startsWith('//') && (
                      <Link to={block.link_url} className="text-sm font-bold text-[#ffdb45] hover:underline">Show all →</Link>
                    )}
                  </div>
                  {block.products.length ? (
                    <ProductGrid products={block.products} />
                  ) : (
                    <StateMessage>No products in this collection yet.</StateMessage>
                  )}
                </section>
              )
            }
            return null
          })}
        </div>
      )}
      <p className="mt-10 text-xs text-[#b8abd2]">
        Game artwork and descriptions provided by <a className="underline" href="https://www.igdb.com/">IGDB</a> when available.
      </p>
    </main>
  )
}
