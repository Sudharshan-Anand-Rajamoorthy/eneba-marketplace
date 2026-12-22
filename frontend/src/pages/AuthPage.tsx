import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'

declare global {
  interface Window {
    google?: {
      accounts: {
        id: {
          initialize: (config: {
            client_id: string
            callback: (response: { credential?: string }) => void
          }) => void
          renderButton: (
            element: HTMLElement,
            options: {
              theme?: 'outline' | 'filled_blue' | 'filled_black'
              size?: 'large' | 'medium' | 'small'
              text?: 'signin_with' | 'signup_with' | 'continue_with' | 'signin'
              shape?: 'rectangular' | 'pill' | 'circle' | 'square'
              width?: number
            }
          ) => void
        }
      }
    }
  }
}

const GOOGLE_CLIENT_ID = import.meta.env.VITE_GOOGLE_CLIENT_ID as string | undefined

function FacebookIcon() {
  return (
    <svg viewBox="0 0 24 24" className="h-4 w-4 fill-current" aria-hidden="true">
      <path d="M13.5 22v-8.2h2.8l.4-3.2h-3.2V8.6c0-.9.3-1.6 1.6-1.6h1.7V4.1c-.3 0-1.3-.1-2.5-.1-2.5 0-4.2 1.5-4.2 4.3v2.3H7.3v3.2h2.8V22h3.4z" />
    </svg>
  )
}

function AppleIcon() {
  return (
    <svg viewBox="0 0 24 24" className="h-4 w-4 fill-current" aria-hidden="true">
      <path d="M16.36 12.68c.02 2.4 2.1 3.2 2.13 3.21-.02.06-.33 1.14-1.1 2.26-.66.97-1.35 1.94-2.44 1.96-1.06.02-1.4-.63-2.62-.63-1.22 0-1.6.61-2.6.65-1.05.04-1.84-1.05-2.51-2.01-1.37-1.97-2.41-5.57-1.01-8 .7-1.21 1.94-1.97 3.29-1.99 1.03-.02 2 .69 2.62.69.62 0 1.79-.86 3.02-.73.51.02 1.96.21 2.89 1.57-.07.05-1.72 1-1.67 3.02zM14.43 6.8c.55-.67.93-1.6.83-2.53-.8.03-1.77.53-2.34 1.2-.51.59-.96 1.54-.84 2.45.89.07 1.8-.45 2.35-1.12z" />
    </svg>
  )
}

function SteamIcon() {
  return (
    <svg viewBox="0 0 24 24" className="h-5 w-5 fill-current" aria-hidden="true">
      <path d="M12 2a10 10 0 0 0-9.95 9.02l5.35 2.21a2.84 2.84 0 0 1 1.6-.49l2.43-3.52v-.05a3.78 3.78 0 1 1 3.78 3.78h-.09l-3.47 2.48a2.84 2.84 0 0 1-5.63.52l-3.82-1.58A10 10 0 1 0 12 2zm3.21 9.69a2.52 2.52 0 1 0 0-5.04 2.52 2.52 0 0 0 0 5.04zm0-4.2a1.68 1.68 0 1 1 0 3.36 1.68 1.68 0 0 1 0-3.36zM8.84 18.1a2.12 2.12 0 0 1-1.95-1.31l.98.41a1.57 1.57 0 1 0 1.21-2.9l-.99-.41a2.12 2.12 0 1 1 .75 4.21z" />
    </svg>
  )
}

function DiscordIcon() {
  return (
    <svg viewBox="0 0 24 24" className="h-5 w-5 fill-current" aria-hidden="true">
      <path d="M19.27 5.33A17.9 17.9 0 0 0 14.85 4a12.3 12.3 0 0 0-.55 1.13 16.6 16.6 0 0 0-4.6 0A12.3 12.3 0 0 0 9.15 4a17.9 17.9 0 0 0-4.42 1.33C1.93 9.5 1.17 13.56 1.55 17.56a18 18 0 0 0 5.42 2.74c.44-.6.83-1.24 1.17-1.92-.64-.24-1.26-.54-1.84-.88.15-.11.3-.23.45-.35a12.8 12.8 0 0 0 10.5 0c.15.12.3.24.45.35-.58.34-1.2.64-1.84.88.34.68.73 1.32 1.17 1.92a18 18 0 0 0 5.42-2.74c.45-4.63-.76-8.65-3.18-12.23zM8.52 15.1c-1.06 0-1.93-.97-1.93-2.16s.85-2.16 1.93-2.16c1.08 0 1.95.97 1.93 2.16 0 1.19-.85 2.16-1.93 2.16zm6.96 0c-1.06 0-1.93-.97-1.93-2.16s.85-2.16 1.93-2.16c1.08 0 1.95.97 1.93 2.16 0 1.19-.85 2.16-1.93 2.16z" />
    </svg>
  )
}

function TwitchIcon() {
  return (
    <svg viewBox="0 0 24 24" className="h-5 w-5 fill-current" aria-hidden="true">
      <path d="M4.2 2 2.5 5.4v14.4h4.8V22h2.4l2.2-2.2h3.6L21.5 14V2H4.2zm15.3 11.2-2.6 2.6h-4.6l-2.2 2.2v-2.2H5.8V3.9h13.7v9.3zM15.6 7v5.2h-1.9V7h1.9zm-4.8 0v5.2H8.9V7h1.9z" />
    </svg>
  )
}

function XIcon() {
  return (
    <svg viewBox="0 0 24 24" className="h-4 w-4 fill-current" aria-hidden="true">
      <path d="M18.244 2.25h3.308l-7.227 8.26 8.502 11.24H16.17l-5.214-6.817L4.99 21.75H1.68l7.73-8.835L1.254 2.25H8.08l4.713 6.231zm-1.161 17.52h1.833L7.084 4.126H5.117z" />
    </svg>
  )
}

export function AuthPage({ mode }: { mode: 'login' | 'register' }) {
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [showPassword, setShowPassword] = useState(false)
  const [offersOptIn, setOffersOptIn] = useState(false)
  const [notice, setNotice] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const googleButtonRef = useRef<HTMLDivElement>(null)
  const { login, loginWithGoogle } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const from = (location.state as { from?: string } | null)?.from || '/orders'

  useEffect(() => {
    if (!GOOGLE_CLIENT_ID || !googleButtonRef.current) return
    let cancelled = false

    const initGoogle = () => {
      if (cancelled || !window.google?.accounts?.id || !googleButtonRef.current) return false
      window.google.accounts.id.initialize({
        client_id: GOOGLE_CLIENT_ID,
        callback: async response => {
          if (!response.credential) {
            setError('Google sign-in did not return a credential.')
            return
          }
          setBusy(true)
          setError('')
          setNotice('')
          try {
            await loginWithGoogle(response.credential)
            navigate(from, { replace: true })
          } catch (err) {
            setError(err instanceof Error ? err.message : 'Google sign-in failed')
          } finally {
            setBusy(false)
          }
        },
      })
      googleButtonRef.current.innerHTML = ''
      window.google.accounts.id.renderButton(googleButtonRef.current, {
        theme: 'outline',
        size: 'large',
        text: mode === 'register' ? 'signup_with' : 'continue_with',
        shape: 'rectangular',
        width: 320,
      })
      return true
    }

    if (!initGoogle()) {
      const timer = window.setInterval(() => {
        if (initGoogle()) window.clearInterval(timer)
      }, 200)
      return () => {
        cancelled = true
        window.clearInterval(timer)
      }
    }
    return () => {
      cancelled = true
    }
  }, [mode, from, loginWithGoogle, navigate])

  async function submit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError('')
    setNotice('')
    try {
      await login(mode, email, password)
      navigate(from, { replace: true })
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Something went wrong')
    } finally {
      setBusy(false)
    }
  }

  function handleProviderPreview(providerName: string) {
    setNotice(`${providerName} sign-in is a preview only. Use Google or email & password above to sign in.`)
  }

  return (
    <main className="auth-page">
      <Link to="/" className="flex w-fit items-center gap-2.5 text-3xl font-black tracking-tight text-white">
        <span className="brand-mark" aria-hidden="true">◆</span>
        <span>gamespace</span>
      </Link>

      <div className="auth-content">
        <h1 className="auth-greeting">
          Hi!<br />
          It’s nice to see you!
        </h1>

        <form onSubmit={submit} className="auth-panel w-full max-w-[400px] justify-self-end">
          <h2 className="text-2xl font-extrabold text-white">
            {mode === 'login' ? 'Login' : 'Create account'}
          </h2>
          <p className="mb-6 mt-1 text-xs font-medium text-[#d8ccf0]">
            {mode === 'login' ? 'New here? ' : 'Already have an account? '}
            <Link
              state={{ from }}
              className="font-bold text-[#FFE500] hover:underline"
              to={mode === 'login' ? '/register' : '/login'}
            >
              {mode === 'login' ? 'Create account' : 'Login'}
            </Link>
          </p>

          <label className="sr-only" htmlFor="auth-email">Email</label>
          <input
            id="auth-email"
            className="field mb-3"
            placeholder="Email"
            type="email"
            required
            maxLength={254}
            autoComplete="email"
            value={email}
            onChange={e => setEmail(e.target.value)}
          />

          <div className="relative mb-2">
            <label className="sr-only" htmlFor="auth-password">Password</label>
            <input
              id="auth-password"
              className="field pr-16"
              placeholder="Password"
              type={showPassword ? 'text' : 'password'}
              required
              minLength={8}
              maxLength={72}
              autoComplete={mode === 'login' ? 'current-password' : 'new-password'}
              value={password}
              onChange={e => setPassword(e.target.value)}
            />
            <button
              type="button"
              onClick={() => setShowPassword(prev => !prev)}
              className="absolute right-3 top-1/2 -translate-y-1/2 text-[11px] font-bold uppercase tracking-wide text-[#cbbceb] hover:text-[#FFE500]"
            >
              {showPassword ? 'Hide' : 'Show'}
            </button>
          </div>

          <p className="mb-4 text-[11px] leading-4 text-[#d8ccf0]">
            {mode === 'register'
              ? 'Minimum 8 characters. Protected with bcrypt & JWT.'
              : 'Sign in with your account email and password.'}
          </p>

          {mode === 'register' && (
            <label className="mb-5 flex cursor-pointer items-start gap-2.5 text-[11px] leading-4 text-[#ece4fa]">
              <input
                type="checkbox"
                checked={offersOptIn}
                onChange={e => setOffersOptIn(e.target.checked)}
                className="mt-0.5 h-4 w-4 shrink-0 accent-[#FFE500]"
              />
              <span>I want to receive custom personalized offers for the very best game deals</span>
            </label>
          )}

          {error && (
            <p role="alert" className="mb-4 border border-red-300/40 bg-red-950/60 px-3 py-2 text-xs text-red-100">
              {error}
            </p>
          )}

          <button disabled={busy} className="action w-full text-sm">
            {busy ? 'Please wait…' : mode === 'login' ? 'Log in' : 'Continue with email'}
          </button>

          <div className="my-5 flex items-center gap-3 text-[11px] text-[#cbbceb]">
            <span className="h-px flex-1 bg-white/15" />
            <span>or</span>
            <span className="h-px flex-1 bg-white/15" />
          </div>

          {GOOGLE_CLIENT_ID && (
            <div ref={googleButtonRef} className="mb-2.5 flex min-h-[42px] w-full justify-center overflow-hidden" />
          )}

          <div className="grid grid-cols-2 gap-2">
            <button
              type="button"
              onClick={() => handleProviderPreview('Facebook')}
              className="flex items-center justify-center gap-1.5 bg-[#1877F2] px-3 py-2.5 text-xs font-bold text-white transition hover:bg-[#166fe5]"
            >
              <FacebookIcon />
              <span>Facebook</span>
            </button>
            <button
              type="button"
              onClick={() => handleProviderPreview('Apple')}
              className="flex items-center justify-center gap-1.5 bg-black px-3 py-2.5 text-xs font-bold text-white transition hover:bg-neutral-900"
            >
              <AppleIcon />
              <span>Apple</span>
            </button>
          </div>

          <div className="mt-2.5 grid grid-cols-4 border border-white/25 bg-transparent">
            <button
              type="button"
              aria-label="Steam"
              onClick={() => handleProviderPreview('Steam')}
              className="flex items-center justify-center py-2.5 text-white transition hover:bg-[#5920BB] hover:text-[#FFE500]"
            >
              <SteamIcon />
            </button>
            <button
              type="button"
              aria-label="Discord"
              onClick={() => handleProviderPreview('Discord')}
              className="flex items-center justify-center border-l border-white/25 py-2.5 text-white transition hover:bg-[#5920BB] hover:text-[#FFE500]"
            >
              <DiscordIcon />
            </button>
            <button
              type="button"
              aria-label="Twitch"
              onClick={() => handleProviderPreview('Twitch')}
              className="flex items-center justify-center border-l border-white/25 py-2.5 text-white transition hover:bg-[#5920BB] hover:text-[#FFE500]"
            >
              <TwitchIcon />
            </button>
            <button
              type="button"
              aria-label="X"
              onClick={() => handleProviderPreview('X')}
              className="flex items-center justify-center border-l border-white/25 py-2.5 text-white transition hover:bg-[#5920BB] hover:text-[#FFE500]"
            >
              <XIcon />
            </button>
          </div>

          {notice && (
            <p role="status" className="mt-3 border border-[#00E6C3]/40 bg-[#180833]/70 px-3 py-2 text-[11px] text-[#00E6C3]">
              {notice}
            </p>
          )}

          <p className="mt-5 text-[11px] leading-4 text-[#d8ccf0]">
            By creating an account I confirm I am at least 16 and agree to the{' '}
            <span className="font-semibold text-[#7ab8ff]">Terms and Conditions</span> and{' '}
            <span className="font-semibold text-[#7ab8ff]">Privacy Notice</span>.
          </p>
        </form>
      </div>

      <footer className="mt-auto flex flex-wrap items-center justify-center gap-x-6 gap-y-2 pt-8 text-xs font-medium text-white/90">
        <span className="flex items-center gap-1.5">
          <svg viewBox="0 0 24 24" className="h-3.5 w-3.5 fill-none stroke-current" strokeWidth="2" aria-hidden="true">
            <circle cx="12" cy="12" r="10" />
            <path d="M2 12h20M12 2a15.3 15.3 0 0 1 0 20M12 2a15.3 15.3 0 0 0 0 20" />
          </svg>
          English EU
        </span>
        <span className="font-bold">Terms &amp; Conditions</span>
        <span className="font-bold">Privacy notice</span>
        <span className="font-bold">Cookie preferences</span>
        <span className="font-bold">Support</span>
        <span className="text-[#cbbceb]">Copyright © 2026 Gamespace. All Rights Reserved.</span>
      </footer>
    </main>
  )
}
