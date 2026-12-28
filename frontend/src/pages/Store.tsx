import { useEffect, useState, type FormEvent } from 'react'
import { useSearchParams } from 'react-router-dom'
import { api, type FilterFacets, type FilterOption, type ProductList } from '../api/marketplace'
import { ProductGrid } from '../components/ProductCard'
import { StateMessage } from '../components/StateMessage'

function getList(params: URLSearchParams, key: string): string[] {
  const raw = params.get(key)
  if (!raw) return []
  return raw.split(',').map(v => v.trim()).filter(Boolean)
}

function MultiSelectFilter({
  title,
  options,
  selected,
  onToggle,
  defaultOpen = true,
}: {
  title: string
  options: FilterOption[]
  selected: string[]
  onToggle: (value: string) => void
  defaultOpen?: boolean
}) {
  const [open, setOpen] = useState(defaultOpen)
  const selectedLower = new Set(selected.map(s => s.toLowerCase()))

  return (
    <div className="border border-white/12 bg-[#230B50]">
      <button
        type="button"
        onClick={() => setOpen(prev => !prev)}
        aria-expanded={open}
        className="flex w-full items-center justify-between px-4 py-3 text-left text-sm font-bold text-white transition hover:bg-[#2D0D65]"
      >
        <span className="flex items-center gap-2">
          <span>{title}</span>
          {selected.length > 0 && (
            <span className="rounded-full bg-[#FFE500] px-1.5 py-0.5 text-[11px] font-extrabold leading-none text-[#180833]">
              {selected.length}
            </span>
          )}
        </span>
        <span className={`text-xs text-[#CBBCEB] transition-transform ${open ? 'rotate-180' : ''}`}>▼</span>
      </button>

      {open && (
        <div className="max-h-60 space-y-1 overflow-y-auto border-t border-white/10 p-2">
          {options.length === 0 ? (
            <p className="px-2 py-1.5 text-xs text-[#CBBCEB]">No options available</p>
          ) : (
            options.map(opt => {
              const checked = selectedLower.has(opt.value.toLowerCase())
              return (
                <label
                  key={opt.value}
                  className={`flex cursor-pointer items-center justify-between gap-2 px-2 py-1.5 text-sm transition ${
                    checked ? 'bg-[#42139A] text-white' : 'text-[#e3d9f5] hover:bg-[#2D0D65]'
                  }`}
                >
                  <span className="flex min-w-0 items-center gap-2.5">
                    <input
                      type="checkbox"
                      checked={checked}
                      onChange={() => onToggle(opt.value)}
                      className="h-4 w-4 shrink-0 accent-[#FFE500]"
                    />
                    <span className="truncate">{opt.value}</span>
                  </span>
                  <span className="shrink-0 text-xs text-[#CBBCEB]">({opt.count})</span>
                </label>
              )
            })
          )}
        </div>
      )}
    </div>
  )
}

export function Store() {
  const [params, setParams] = useSearchParams()
  const [data, setData] = useState<ProductList | null>(null)
  const [facets, setFacets] = useState<FilterFacets>({ platforms: [], regions: [], categories: [] })
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const queryString = params.toString()

  useEffect(() => {
    const controller = new AbortController()
    api.filters(controller.signal)
      .then(setFacets)
      .catch(() => { /* keep empty facets if unavailable */ })
    return () => controller.abort()
  }, [])

  useEffect(() => {
    const controller = new AbortController()
    const request = new URLSearchParams(queryString)
    request.set('page_size', '10')
    setLoading(true)
    setError('')
    api.products(request, controller.signal)
      .then(setData)
      .catch(e => { if (!controller.signal.aborted) setError(e.message) })
      .finally(() => { if (!controller.signal.aborted) setLoading(false) })
    return () => controller.abort()
  }, [queryString])

  function update(key: string, value: string) {
    const next = new URLSearchParams(params)
    if (value) next.set(key, value)
    else next.delete(key)
    next.delete('page')
    setParams(next)
  }

  function toggleFilter(key: string, value: string) {
    const current = getList(params, key)
    const exists = current.some(v => v.toLowerCase() === value.toLowerCase())
    const updated = exists
      ? current.filter(v => v.toLowerCase() !== value.toLowerCase())
      : [...current, value]
    update(key, updated.join(','))
  }

  function priceFilter(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = new FormData(e.currentTarget)
    const next = new URLSearchParams(params)
    for (const [field, key] of [['min', 'min_price'], ['max', 'max_price']]) {
      const value = String(form.get(field) || '')
      if (value) next.set(key, String(Math.round(Number(value) * 100)))
      else next.delete(key)
    }
    next.delete('page')
    setParams(next)
  }

  function page(value: number) {
    const next = new URLSearchParams(params)
    next.set('page', String(value))
    setParams(next)
    window.scrollTo(0, 0)
  }

  const query = params.get('q')
  const selectedPlatforms = getList(params, 'platform')
  const selectedCategories = getList(params, 'category')
  const selectedRegions = getList(params, 'region')
  const hasFilters =
    selectedPlatforms.length > 0 ||
    selectedCategories.length > 0 ||
    selectedRegions.length > 0 ||
    Boolean(params.get('min_price') || params.get('max_price'))
  const totalPages = data ? Math.ceil(data.total / data.page_size) : 0

  return (
    <main className="mx-auto w-full max-w-[1440px] flex-1 px-4 py-8 sm:px-7">
      <p className="mb-3 text-xs text-[#CBBCEB]">Home / Store</p>
      <h1 className="text-3xl font-bold">{query ? `Search results for “${query}”` : 'Explore games'}</h1>
      <p className="mt-2 text-sm text-[#CBBCEB]">Offers, reference prices and discounts are simulated demonstration data.</p>

      <div className="mt-8 grid gap-8 lg:grid-cols-[260px_1fr]">
        <aside className="space-y-4">
          <div className="flex items-center justify-between">
            <h2 className="text-lg font-bold">Filters</h2>
            {hasFilters && (
              <button
                type="button"
                className="text-xs font-bold text-[#FFE500] hover:underline"
                onClick={() => setParams(query ? { q: query } : {})}
              >
                Clear all
              </button>
            )}
          </div>

          <MultiSelectFilter
            title="Platform"
            options={facets.platforms}
            selected={selectedPlatforms}
            onToggle={val => toggleFilter('platform', val)}
            defaultOpen
          />

          <MultiSelectFilter
            title="Category"
            options={facets.categories}
            selected={selectedCategories}
            onToggle={val => toggleFilter('category', val)}
            defaultOpen
          />

          <MultiSelectFilter
            title="Region"
            options={facets.regions}
            selected={selectedRegions}
            onToggle={val => toggleFilter('region', val)}
            defaultOpen
          />

          <form
            onSubmit={priceFilter}
            key={`${params.get('min_price')}-${params.get('max_price')}`}
            className="border border-white/12 bg-[#230B50] p-4"
          >
            <p className="mb-3 text-sm font-bold text-white">Price (EUR)</p>
            <div className="flex gap-2">
              <label className="sr-only" htmlFor="min-price">Minimum price</label>
              <input
                id="min-price"
                className="field min-w-0"
                name="min"
                type="number"
                min="0"
                max="10000000"
                step="0.01"
                placeholder="Min"
                defaultValue={params.get('min_price') ? Number(params.get('min_price')) / 100 : ''}
              />
              <label className="sr-only" htmlFor="max-price">Maximum price</label>
              <input
                id="max-price"
                className="field min-w-0"
                name="max"
                type="number"
                min="0"
                max="10000000"
                step="0.01"
                placeholder="Max"
                defaultValue={params.get('max_price') ? Number(params.get('max_price')) / 100 : ''}
              />
            </div>
            <button
              className="mt-3 w-full border border-white/30 bg-[#2D0D65] px-4 py-2 text-sm font-bold text-white transition hover:border-[#FFE500] hover:text-[#FFE500]"
              type="submit"
            >
              Apply price
            </button>
          </form>
        </aside>

        <section>
          <div className="mb-5 flex flex-wrap items-center justify-between gap-4">
            <p className="text-sm text-[#CBBCEB]">
              {data && !loading && !error ? `${data.total} ${data.total === 1 ? 'result' : 'results'}` : 'Browse the catalogue'}
            </p>
            <label className="flex items-center gap-3 text-sm">
              Sort by{' '}
              <select
                value={params.get('sort') || (query?.trim() ? 'relevance' : 'name_asc')}
                onChange={e => update('sort', e.target.value)}
                className="field w-auto"
              >
                {query?.trim() && <option value="relevance">Relevance</option>}
                <option value="name_asc">Name: A to Z</option>
                <option value="price_asc">Price: low to high</option>
                <option value="price_desc">Price: high to low</option>
              </select>
            </label>
          </div>

          {hasFilters && (
            <div className="mb-5 flex flex-wrap gap-2">
              {selectedPlatforms.map(val => (
                <button
                  key={`p-${val}`}
                  type="button"
                  onClick={() => toggleFilter('platform', val)}
                  className="inline-flex items-center gap-1.5 border border-[#00E6C3]/40 bg-[#2D0D65] px-2.5 py-1 text-xs font-semibold text-white hover:border-[#FFE500]"
                >
                  <span>{val}</span>
                  <span className="text-[#00E6C3]">×</span>
                </button>
              ))}
              {selectedCategories.map(val => (
                <button
                  key={`c-${val}`}
                  type="button"
                  onClick={() => toggleFilter('category', val)}
                  className="inline-flex items-center gap-1.5 border border-[#00E6C3]/40 bg-[#2D0D65] px-2.5 py-1 text-xs font-semibold text-white hover:border-[#FFE500]"
                >
                  <span>{val}</span>
                  <span className="text-[#00E6C3]">×</span>
                </button>
              ))}
              {selectedRegions.map(val => (
                <button
                  key={`r-${val}`}
                  type="button"
                  onClick={() => toggleFilter('region', val)}
                  className="inline-flex items-center gap-1.5 border border-[#00E6C3]/40 bg-[#2D0D65] px-2.5 py-1 text-xs font-semibold text-white hover:border-[#FFE500]"
                >
                  <span>{val}</span>
                  <span className="text-[#00E6C3]">×</span>
                </button>
              ))}
            </div>
          )}

          {loading ? (
            <StateMessage>Loading products…</StateMessage>
          ) : error ? (
            <StateMessage error>Could not load products: {error}</StateMessage>
          ) : data && data.items.length ? (
            <>
              <ProductGrid products={data.items} />
              <div className="mt-8 flex items-center justify-center gap-5">
                <button
                  className="border border-white/30 bg-[#2D0D65] px-4 py-2 text-sm font-semibold transition hover:border-[#FFE500] disabled:opacity-40"
                  disabled={data.page <= 1}
                  onClick={() => page(data.page - 1)}
                >
                  Previous
                </button>
                <span className="text-sm text-[#CBBCEB]">Page {data.page} of {totalPages}</span>
                <button
                  className="border border-white/30 bg-[#2D0D65] px-4 py-2 text-sm font-semibold transition hover:border-[#FFE500] disabled:opacity-40"
                  disabled={data.page >= totalPages}
                  onClick={() => page(data.page + 1)}
                >
                  Next
                </button>
              </div>
            </>
          ) : (
            <StateMessage>No products found. Try a different search or filter.</StateMessage>
          )}
        </section>
      </div>
    </main>
  )
}
