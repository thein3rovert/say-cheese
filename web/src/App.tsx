import { useEffect, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import Gallery from './components/Gallery'
import { AdminLogin } from './components/AdminLogin'
import { useBatchUpload } from './api/photos'
import { useAuthStatus, useLogout } from './api/auth'

interface AppProps {
  isAdmin?: boolean
}

export default function App({ isAdmin = false }: AppProps) {
  const fileInputRef = useRef<HTMLInputElement>(null)
  const menuRef = useRef<HTMLDivElement>(null)
  const [menuOpen, setMenuOpen] = useState(false)
  const batchUpload = useBatchUpload()
  const authQuery = useAuthStatus(isAdmin)
  const logout = useLogout()

  useEffect(() => {
    if (!menuOpen) return
    const handleClickOutside = (e: MouseEvent) => {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) {
        setMenuOpen(false)
      }
    }
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setMenuOpen(false)
    }
    document.addEventListener('mousedown', handleClickOutside)
    document.addEventListener('keydown', handleKeyDown)
    return () => {
      document.removeEventListener('mousedown', handleClickOutside)
      document.removeEventListener('keydown', handleKeyDown)
    }
  }, [menuOpen])

  if (isAdmin) {
    if (authQuery.isLoading) {
      return (
        <div className="flex min-h-screen w-full items-center justify-center bg-black-base text-sm text-white/40">
          Checking session...
        </div>
      )
    }
    if (!authQuery.data?.authenticated) {
      return <AdminLogin configured={authQuery.data?.configured ?? true} />
    }
  }

  const handleUploadClick = () => {
    batchUpload.clear()
    fileInputRef.current?.click()
  }

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const files = e.target.files ? Array.from(e.target.files) : []
    if (files.length > 0) {
      void batchUpload.uploadFiles(files)
    }
    e.target.value = ''
  }

  const showUploadBanner = batchUpload.total > 0

  return (
    <div className="min-h-screen w-full bg-black-base" style={{ margin: 0, padding: 0 }}>
      {isAdmin && (
        <input
          ref={fileInputRef}
          type="file"
          accept="image/*"
          multiple
          className="hidden"
          onChange={handleFileChange}
        />
      )}
      <header
        className="border-b border-white/5 py-4"
        style={{
          paddingLeft: 'var(--photo-grid-padding-x)',
          paddingRight: 'var(--photo-grid-padding-x)',
        }}
      >
        <div className="flex items-center justify-between">
          <Link
            to={isAdmin ? '/admin' : '/'}
            className="text-lg font-medium tracking-tight text-white/90 transition-colors hover:text-white"
            style={{
              padding: 'var(--spacing-2) var(--spacing-4)',
              borderRadius: 'var(--radius-xs)',
              boxShadow: 'var(--shadow-neu-black-inset)',
              background: 'var(--color-black-base)',
            }}
          >
            say_cheese{isAdmin ? ' · admin' : ''}
          </Link>
          <div className="flex items-center gap-4">
            {isAdmin && (
              <>
                <button
                  onClick={handleUploadClick}
                  className="p-2 text-white/60 transition hover:text-white/90 disabled:opacity-50"
                  style={{
                    borderRadius: 'var(--radius-xs)',
                    boxShadow: 'var(--shadow-neu-black-inset)',
                    background: 'var(--color-black-base)',
                  }}
                  aria-label="Upload"
                  title={
                    batchUpload.isUploading
                      ? `Uploading ${batchUpload.completed}/${batchUpload.total}...`
                      : 'Upload photos (multi-select or drag & drop)'
                  }
                  disabled={batchUpload.isUploading}
                >
                  {batchUpload.isUploading ? (
                    <svg className="h-5 w-5 animate-spin" fill="none" viewBox="0 0 24 24">
                      <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="3" />
                      <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8v4a4 4 0 00-4 4H4z" />
                    </svg>
                  ) : (
                    <svg className="h-5 w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-8l-4-4m0 0L8 8m4-4v12" />
                    </svg>
                  )}
                </button>
                <button
                  onClick={() => logout.mutate()}
                  className="p-2 text-white/60 transition hover:text-white/90 disabled:opacity-50"
                  style={{
                    borderRadius: 'var(--radius-xs)',
                    boxShadow: 'var(--shadow-neu-black-inset)',
                    background: 'var(--color-black-base)',
                  }}
                  aria-label="Log out"
                  title="Log out"
                  disabled={logout.isPending}
                >
                  <svg className="h-5 w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1" />
                  </svg>
                </button>
              </>
            )}
            <a
              href="/rss.xml"
              target="_blank"
              rel="noopener noreferrer"
              className="p-2 text-white/60 transition hover:text-white/90"
              style={{
                borderRadius: 'var(--radius-xs)',
                boxShadow: 'var(--shadow-neu-black-inset)',
                background: 'var(--color-black-base)',
              }}
              aria-label="RSS Feed"
              title="RSS Feed"
            >
              <svg className="h-5 w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 5c7.18 0 13 5.82 13 13M6 11a7 7 0 017 7m-6 0a1 1 0 11-2 0 1 1 0 012 0z" />
              </svg>
            </a>
            <div ref={menuRef} className="relative">
              <button
                onClick={() => setMenuOpen((prev) => !prev)}
                className="p-2 text-white/60 transition hover:text-white/90"
                style={{
                  borderRadius: 'var(--radius-xs)',
                  boxShadow: 'var(--shadow-neu-black-inset)',
                  background: 'var(--color-black-base)',
                }}
                aria-label="Menu"
                aria-expanded={menuOpen}
              >
                <svg className="h-5 w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 6h16M4 12h16M4 18h16" />
                </svg>
              </button>
              {menuOpen && (
                <nav
                  className="absolute right-0 z-50 mt-2 w-44 rounded-md border border-white/5 bg-black-surface py-1"
                  style={{ boxShadow: 'var(--shadow-overlay-md)' }}
                >
                  <Link
                    to="/"
                    onClick={() => setMenuOpen(false)}
                    className="block px-4 py-2 text-sm text-white/80 transition-colors hover:bg-white/5 hover:text-white"
                  >
                    Public Gallery
                  </Link>
                  <Link
                    to="/admin"
                    onClick={() => setMenuOpen(false)}
                    className="block px-4 py-2 text-sm text-white/80 transition-colors hover:bg-white/5 hover:text-white"
                  >
                    Admin Mode
                  </Link>
                  <a
                    href="/rss.xml"
                    target="_blank"
                    rel="noopener noreferrer"
                    onClick={() => setMenuOpen(false)}
                    className="block px-4 py-2 text-sm text-white/80 transition-colors hover:bg-white/5 hover:text-white"
                  >
                    RSS Feed
                  </a>
                  {isAdmin && (
                    <button
                      onClick={() => {
                        setMenuOpen(false)
                        logout.mutate()
                      }}
                      className="block w-full border-t border-white/5 px-4 py-2 text-left text-sm text-red-400 transition-colors hover:bg-white/5 hover:text-red-300"
                    >
                      Log out
                    </button>
                  )}
                </nav>
              )}
            </div>
          </div>
        </div>
        {showUploadBanner && (
          <div
            className={`mt-3 rounded-sm border px-3 py-2 text-xs ${
              batchUpload.errors.length > 0
                ? 'border-red-500/20 bg-red-500/10 text-red-200'
                : batchUpload.isUploading
                  ? 'border-white/10 bg-black-surface text-white/80'
                  : 'border-emerald-500/20 bg-emerald-500/10 text-emerald-300'
            }`}
          >
            <div className="flex items-center justify-between gap-4">
              <span>
                {batchUpload.isUploading
                  ? `Uploading ${batchUpload.completed} / ${batchUpload.total}...`
                  : `Uploaded ${batchUpload.succeeded} of ${batchUpload.total} photo${batchUpload.total === 1 ? '' : 's'}${
                      batchUpload.errors.length > 0
                        ? ` (${batchUpload.errors.length} failed)`
                        : ''
                    }`}
              </span>
              {!batchUpload.isUploading && (
                <button
                  onClick={batchUpload.clear}
                  className="text-white/60 hover:text-white"
                  aria-label="Dismiss"
                >
                  ×
                </button>
              )}
            </div>
            {batchUpload.isUploading && (
              <div className="mt-2 h-1 w-full overflow-hidden rounded-full bg-white/10">
                <div
                  className="h-full bg-white/70 transition-all duration-200"
                  style={{
                    width: `${Math.round((batchUpload.completed / batchUpload.total) * 100)}%`,
                  }}
                />
              </div>
            )}
            {batchUpload.errors.length > 0 && (
              <ul className="mt-1.5 list-disc pl-4 text-red-300">
                {batchUpload.errors.map((err, i) => (
                  <li key={i}>{err}</li>
                ))}
              </ul>
            )}
          </div>
        )}
      </header>
      <main>
        <Gallery
          isAdmin={isAdmin}
          onUploadFiles={isAdmin ? (files) => void batchUpload.uploadFiles(files) : undefined}
        />
      </main>
    </div>
  )
}
