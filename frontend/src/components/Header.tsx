import { useEffect, useMemo, useRef, useState, type FormEvent, type KeyboardEvent } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { api, money, type Product } from '../api/marketplace'
import { useCart } from '../context/CartContext'
import { useAuth } from '../context/AuthContext'

function Highlight({ text, query }: { text: string; query: string }) {
  const q = query.trim()
  if (!q) return <>{text}</>
  const idx = text.toLowerCase().indexOf(q.toLowerCase())
  if (idx === -1) return <>{text}</>
  return (
    <>
      {text.slice(0, idx)}
      <mark className="bg-transparent font-extrabold text-[#FFE500]">
        {text.slice(idx, idx + q.length)}
      </mark>
      {text.slice(idx + q.length)}
    </>
  )
}

type NavOption = { kind: 'query'; value: string } | { kind: 'product'; product: Product }

export function Header() {
  const [params] = useSearchParams()
  const [search, setSearch] = useState(params.get('q') || '')
  const [open, setOpen] = useState(false)
  const [loading, setLoading] = useState(false)
  const [completedQuery, setCompletedQuery] = useState('')
  const [searchError, setSearchError] = useState(false)
  const [results, setResults] = useState<Product[]>([])
  const [total, setTotal] = useState(0)
  const [activeIndex, setActiveIndex] = useState(-1)
  const containerRef = useRef<HTMLDivElement>(null)
  const inputRef = useRef<HTMLInputElement>(null)
  const navigate = useNavigate()
  const { items } = useCart()
  const { user, logout } = useAuth()

  useEffect(() => {
    setSearch(params.get('q') || '')
  }, [params])

  useEffect(() => {
    function handleOutside(e: MouseEvent) {
      if (containerRef.current && !containerRef.current.contains(e.target as Node)) {
        setOpen(false)
      }
    }
    document.addEventListener('mousedown', handleOutside)
    return () => document.removeEventListener('mousedown', handleOutside)
  }, [])

  const trimmed = search.trim()
  const [trending, setTrending] = useState<string[] | null>(null)
  useEffect(() => {
    if (!open || trimmed || trending) return
    const controller = new AbortController()
    api.trending(controller.signal).then(data => setTrending(data.items))
      .catch(() => { if (!controller.signal.aborted) setTrending([]) })
    return () => controller.abort()
  }, [open, trimmed, trending])

  useEffect(() => {
    if (!open || !trimmed) {
      setResults([])
      setTotal(0)
      setLoading(false)
      setCompletedQuery('')
      setSearchError(false)
      return
    }
    const controller = new AbortController()
    setLoading(true)
    setSearchError(false)
    const timer = window.setTimeout(() => {
      const q = new URLSearchParams({ q: trimmed, page_size: '6' })
      api.products(q, controller.signal)
        .then(data => {
          if (controller.signal.aborted) return
          setResults(data.items)
          setTotal(data.total)
          setActiveIndex(-1)
        })
        .catch(() => {
          if (!controller.signal.aborted) {
            setResults([])
            setTotal(0)
            setSearchError(true)
          }
        })
        .finally(() => {
          if (!controller.signal.aborted) {
            setCompletedQuery(trimmed)
            setLoading(false)
          }
        })
    }, 250)
    return () => {
      window.clearTimeout(timer)
      controller.abort()
    }
  }, [trimmed, open])

  const isSearching = !!trimmed && (loading || completedQuery !== trimmed)

  const querySuggestions = useMemo(() => {
    if (!trimmed) return trending ?? []
    if (isSearching || searchError) return []
    const seen = new Set<string>()
    const list: string[] = []
    for (const p of results) {
      const key = p.name.toLowerCase()
      if (!seen.has(key) && list.length < 4) {
        seen.add(key)
        list.push(p.name)
      }
    }
    return list
  }, [trimmed, results, isSearching, searchError, trending])

  const navOptions: NavOption[] = useMemo(() => {
    const opts: NavOption[] = querySuggestions.map(value => ({ kind: 'query', value }))
    if (trimmed && !isSearching && !searchError) {
      for (const p of results) {
        opts.push({ kind: 'product', product: p })
      }
    }
    return opts
  }, [querySuggestions, results, trimmed, isSearching, searchError])

  function goToQuery(q: string) {
    const value = q.trim()
    setSearch(value)
    setOpen(false)
    setActiveIndex(-1)
    navigate(value ? `/store?q=${encodeURIComponent(value)}` : '/store')
  }

  function submit(e: FormEvent) {
    e.preventDefault()
    if (activeIndex >= 0 && activeIndex < navOptions.length) {
      const chosen = navOptions[activeIndex]
      if (chosen.kind === 'query') {
        goToQuery(chosen.value)
      } else {
        setOpen(false)
        setActiveIndex(-1)
        navigate(`/products/${chosen.product.id}`)
      }
      return
    }
    goToQuery(search)
  }

  function onKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key === 'Escape') {
      setOpen(false)
      setActiveIndex(-1)
      return
    }
    if (e.key === 'ArrowDown') {
      if (!navOptions.length) return
      e.preventDefault()
      setOpen(true)
      setActiveIndex(prev => (prev + 1 < navOptions.length ? prev + 1 : 0))
      return
    }
    if (e.key === 'ArrowUp') {
      if (!navOptions.length) return
      e.preventDefault()
      setActiveIndex(prev => (prev - 1 >= 0 ? prev - 1 : navOptions.length - 1))
    }
  }

  return (
    <header className="border-b border-white/15 bg-[#230B50]">
      <div className="mx-auto flex max-w-[1440px] flex-wrap items-center gap-x-6 gap-y-4 px-4 py-4 sm:px-7 lg:flex-nowrap">
        <Link to="/" className="flex shrink-0 items-center gap-2 text-2xl font-black tracking-tight text-white" aria-label="Gamespace home">
          <span className="brand-mark" aria-hidden="true">◆</span>gamespace
        </Link>

        <div ref={containerRef} className="relative order-3 w-full max-w-3xl lg:order-none">
          <form
            onSubmit={submit}
            role="search"
            className="flex w-full items-center border border-white/60 bg-[#2D0D65] transition focus-within:border-[#FFE500]"
          >
            <label htmlFor="global-search" className="sr-only">Search for games</label>
            <input
              ref={inputRef}
              id="global-search"
              role="combobox"
              aria-autocomplete="list"
              aria-expanded={open}
              aria-controls={open ? 'search-suggestions' : undefined}
              aria-activedescendant={open && activeIndex >= 0 && activeIndex < navOptions.length ? `search-option-${activeIndex}` : undefined}
              value={search}
              onFocus={() => setOpen(true)}
              onChange={e => {
                setSearch(e.target.value)
                setOpen(true)
                setActiveIndex(-1)
              }}
              onKeyDown={onKeyDown}
              maxLength={64}
              autoComplete="off"
              placeholder="Search for games, editions and platforms"
              className="min-w-0 flex-1 bg-transparent px-4 py-3 text-sm text-white outline-none placeholder:text-[#CBBCEB]"
            />
            {search && (
              <button
                type="button"
                aria-label="Clear search"
                onClick={() => {
                  setSearch('')
                  setResults([])
                  setTotal(0)
                  setActiveIndex(-1)
                  inputRef.current?.focus()
                }}
                className="px-2 py-2 text-lg leading-none text-[#CBBCEB] hover:text-white"
              >
                ×
              </button>
            )}
            <button aria-label="Search" className="px-4 py-3 text-xl text-white hover:text-[#FFE500]" type="submit">⌕</button>
          </form>

          {open && (
            <div
              id="search-suggestions"
              role="listbox"
              aria-label="Search suggestions"
              className="absolute left-0 right-0 top-full z-50 mt-1 max-h-[70vh] overflow-y-auto border border-white/20 bg-[#4B18A8] shadow-2xl"
            >
              {!trimmed ? (
                <div className="p-3">
                  <p className="mb-2 px-2 text-xs font-bold uppercase tracking-wider text-[#00E6C3]">
                    {!trending ? 'Loading suggestions…' : trending.length ? 'Trending searches' : 'Type to search games'}
                  </p>
                  <ul className="space-y-0.5">
                    {querySuggestions.map((term, idx) => (
                      <li key={term}>
                        <button
                          type="button"
                          role="option"
                          id={`search-option-${idx}`}
                          aria-selected={activeIndex === idx}
                          tabIndex={-1}
                          onMouseDown={e => e.preventDefault()}
                          onClick={() => goToQuery(term)}
                          className={`flex w-full items-center justify-between px-3 py-2 text-left text-sm text-white transition ${activeIndex === idx ? 'bg-[#5920BB] text-[#FFE500]' : 'hover:bg-[#5920BB]'}`}
                        >
                          <span>{term}</span>
                          <span className="text-xs text-[#CBBCEB]">↗</span>
                        </button>
                      </li>
                    ))}
                  </ul>
                </div>
              ) : isSearching ? (
                <div role="status" className="p-5 text-sm text-[#CBBCEB]">Searching catalogue…</div>
              ) : searchError ? (
                <div role="alert" className="p-5 text-sm text-[#CBBCEB]">Could not load suggestions. Please try again.</div>
              ) : results.length === 0 ? (
                <div className="p-5 text-sm text-[#CBBCEB]">
                  No games found for “{trimmed}”. Try a different title or check spelling.
                </div>
              ) : (
                <div className="divide-y divide-white/15">
                  {querySuggestions.length > 0 && (
                    <div className="p-2">
                      <p className="mb-1 px-2 text-xs font-bold uppercase tracking-wider text-[#00E6C3]">
                        Suggestions
                      </p>
                      {querySuggestions.map((term, idx) => (
                        <button
                          key={term}
                          type="button"
                          role="option"
                          id={`search-option-${idx}`}
                          aria-selected={activeIndex === idx}
                          tabIndex={-1}
                          onMouseDown={e => e.preventDefault()}
                          onClick={() => goToQuery(term)}
                          className={`flex w-full items-center gap-2 px-3 py-2 text-left text-sm text-white transition ${activeIndex === idx ? 'bg-[#5920BB]' : 'hover:bg-[#5920BB]'}`}
                        >
                          <span className="text-[#CBBCEB]">⌕</span>
                          <span><Highlight text={term} query={trimmed} /></span>
                        </button>
                      ))}
                    </div>
                  )}

                  <div className="p-2">
                    <p className="mb-1 px-2 text-xs font-bold uppercase tracking-wider text-[#00E6C3]">
                      Matching products
                    </p>
                    {results.map((p, idx) => {
                      const optIdx = querySuggestions.length + idx
                      return (
                        <button
                          key={p.id}
                          type="button"
                          role="option"
                          id={`search-option-${optIdx}`}
                          aria-selected={activeIndex === optIdx}
                          tabIndex={-1}
                          onMouseDown={e => e.preventDefault()}
                          onClick={() => {
                            setOpen(false)
                            setActiveIndex(-1)
                            navigate(`/products/${p.id}`)
                          }}
                          className={`flex w-full items-center gap-3 px-2 py-2 text-left transition ${activeIndex === optIdx ? 'bg-[#5920BB]' : 'hover:bg-[#5920BB]'}`}
                        >
                          <div className="h-12 w-9 shrink-0 overflow-hidden bg-[#2D0D65]">
                            {p.image_url ? (
                              <img src={p.image_url} alt="" className="h-full w-full object-cover" />
                            ) : (
                              <div className="grid h-full w-full place-items-center text-xs font-bold text-white/40">
                                {p.name.slice(0, 1)}
                              </div>
                            )}
                          </div>
                          <div className="min-w-0 flex-1">
                            <p className="truncate text-sm font-semibold text-white">
                              <Highlight text={p.name} query={trimmed} />
                            </p>
                            <p className="truncate text-xs text-[#CBBCEB]">{p.platform}</p>
                          </div>
                          <span className="shrink-0 text-sm font-bold text-[#FFE500]">
                            {p.price_cents === null ? 'Unavailable' : money(p.price_cents)}
                          </span>
                        </button>
                      )
                    })}
                  </div>

                  <button
                    type="button"
                    onMouseDown={e => e.preventDefault()}
                    onClick={() => goToQuery(trimmed)}
                    className="block w-full bg-[#42139A] px-4 py-3 text-center text-sm font-bold text-[#FFE500] hover:bg-[#5920BB]"
                  >
                    View all {total} results for “{trimmed}” →
                  </button>
                </div>
              )}
            </div>
          )}
        </div>

        <div className="ml-auto flex items-center gap-5 text-sm font-semibold">
          <span className="hidden whitespace-nowrap text-[#CBBCEB] xl:inline">English EU | EUR</span>
          {user ? (
            <button className="whitespace-nowrap hover:text-[#FFE500]" onClick={logout}>Log out</button>
          ) : (
            <Link className="whitespace-nowrap hover:text-[#FFE500]" to="/login">Log in</Link>
          )}
          <Link className="whitespace-nowrap hover:text-[#FFE500]" to="/cart">
            Cart <span className="ml-1 rounded-full bg-[#FFE500] px-2 py-1 text-xs font-extrabold text-[#180833]">{items.reduce((sum, item) => sum + item.quantity, 0)}</span>
          </Link>
        </div>
      </div>

      <nav aria-label="Main navigation" className="border-t border-white/10 bg-[#2D0D65]">
        <div className="mx-auto flex max-w-[1440px] gap-8 overflow-x-auto px-4 py-3 text-sm font-semibold text-white/95 sm:px-7">
          <Link className="whitespace-nowrap hover:text-[#FFE500]" to="/store">All games</Link>
          <Link className="whitespace-nowrap hover:text-[#FFE500]" to="/store?platform=PC">PC</Link>
          <Link className="whitespace-nowrap hover:text-[#FFE500]" to="/store?platform=PlayStation%204">PlayStation</Link>
          <Link className="whitespace-nowrap hover:text-[#FFE500]" to="/store?platform=Xbox%20One">Xbox</Link>
          <Link className="whitespace-nowrap hover:text-[#FFE500]" to="/store?platform=Nintendo%20Switch">Nintendo Switch</Link>
          <Link className="whitespace-nowrap text-[#00E6C3] hover:text-[#FFE500]" to="/orders">My orders</Link>
        </div>
      </nav>
    </header>
  )
}
