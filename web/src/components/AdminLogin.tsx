import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useLogin } from '../api/auth'

interface AdminLoginProps {
  configured: boolean
}

export function AdminLogin({ configured }: AdminLoginProps) {
  const [password, setPassword] = useState('')
  const login = useLogin()

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    if (!password) return
    login.mutate(password)
  }

  return (
    <div className="flex min-h-screen w-full items-center justify-center bg-black-base p-4">
      <div
        className="w-full max-w-sm bg-black-surface p-6"
        style={{
          borderRadius: 'var(--radius-lg)',
          boxShadow: 'var(--shadow-neu-black)',
        }}
      >
        <div className="mb-6 flex items-center justify-between">
          <h1 className="text-lg font-medium tracking-tight text-white/90">
            say_cheese · admin
          </h1>
          <Link
            to="/"
            className="text-xs text-white/50 transition-colors hover:text-white/80"
          >
            Gallery
          </Link>
        </div>

        {!configured ? (
          <div className="rounded-md border border-amber-500/20 bg-amber-500/10 p-3 text-xs text-amber-200/90">
            Admin login is not configured on the server. Set{' '}
            <code className="mono text-amber-100">ADMIN_PASSWORD</code> and restart the server.
          </div>
        ) : (
          <form onSubmit={handleSubmit} className="space-y-4">
            <div>
              <label
                htmlFor="admin-password"
                className="mb-2 block text-xs uppercase tracking-wider text-white/50"
              >
                Password
              </label>
              <input
                id="admin-password"
                type="password"
                autoFocus
                autoComplete="current-password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="Enter admin password"
                className="w-full rounded-sm border border-white/5 bg-black-raised px-3 py-2 text-sm text-white/90 placeholder:text-white/30 focus:border-white/15 focus:outline-none"
                style={{ boxShadow: 'var(--shadow-neu-black-inset-sm)' }}
              />
            </div>

            {login.isError && (
              <p className="text-xs text-red-400">
                {login.error instanceof Error ? login.error.message : 'Login failed'}
              </p>
            )}

            <button
              type="submit"
              disabled={login.isPending || !password}
              className="w-full rounded-sm bg-black-raised px-4 py-2 text-sm font-medium text-white/90 transition-colors hover:text-white disabled:opacity-50"
              style={{ boxShadow: 'var(--shadow-neu-black-sm)' }}
            >
              {login.isPending ? 'Signing in...' : 'Sign in'}
            </button>
          </form>
        )}
      </div>
    </div>
  )
}
