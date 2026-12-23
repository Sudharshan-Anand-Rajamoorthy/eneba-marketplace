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

export function AuthPage({ mode }: { mode: 'login' | 'register' }) {
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [showPassword, setShowPassword] = useState(false)
  const [offersOptIn, setOffersOptIn] = useState(false)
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
    try {
      await login(mode, email, password)
      navigate(from, { replace: true })
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Something went wrong')
    } finally {
      setBusy(false)
    }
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

          {GOOGLE_CLIENT_ID && (
            <>
              <div className="my-5 flex items-center gap-3 text-[11px] text-[#cbbceb]">
                <span className="h-px flex-1 bg-white/15" /><span>or</span><span className="h-px flex-1 bg-white/15" />
              </div>
              <div ref={googleButtonRef} className="mb-2.5 flex min-h-[42px] w-full justify-center overflow-hidden" />
            </>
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
