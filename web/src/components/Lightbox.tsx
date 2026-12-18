import { useCallback, useEffect, useRef, useState } from 'react'
import type { Photo } from '../api/photos'

function photoUrl(path: string) {
  return `/${path}`
}

function cleanCaption(caption?: string): string {
  if (!caption) return ''
  return caption.replace(/\s*\(\s*\d+\s+of\s+\d+\s*\)\s*$/i, '').trim()
}

function getStageFrameStyle(photo: Photo): React.CSSProperties | undefined {
  if (photo.width > 0 && photo.height > 0) {
    return {
      aspectRatio: `${photo.width} / ${photo.height}`,
      width: `min(92vw, calc(75vh * ${photo.width} / ${photo.height}))`,
      maxHeight: '75vh',
    }
  }
  return undefined
}

type NavDirection = 'initial' | 'next' | 'prev'

interface LightboxProps {
  photos: Photo[]
  currentIndex: number
  onSelectIndex: (index: number) => void
  onClose: () => void
  onDelete?: (id: string) => void
  onEdit?: (photo: Photo) => void
  onTagClick?: (tagName: string) => void
  isAdmin?: boolean
  isDeleting?: boolean
  deleteError?: string | null
}

export function Lightbox({
  photos,
  currentIndex,
  onSelectIndex,
  onClose,
  onDelete,
  onEdit,
  onTagClick,
  isAdmin = false,
  isDeleting = false,
  deleteError = null,
}: LightboxProps) {
  const photo = photos[currentIndex]
  const [entered, setEntered] = useState(false)
  const [closing, setClosing] = useState(false)
  const [confirmingDelete, setConfirmingDelete] = useState(false)
  const [fullLoaded, setFullLoaded] = useState(false)
  const [showInfo, setShowInfo] = useState(true)
  const [navDir, setNavDir] = useState<NavDirection>('initial')
  const [outgoingPhoto, setOutgoingPhoto] = useState<Photo | null>(null)
  const [backdropPhoto, setBackdropPhoto] = useState<Photo | null>(null)

  const touchStartRef = useRef<{ x: number; y: number } | null>(null)
  const previewImgRef = useRef<HTMLImageElement | null>(null)
  const closeTimerRef = useRef<number | null>(null)
  const outgoingTimerRef = useRef<number | null>(null)

  const hasPrev = currentIndex > 0
  const hasNext = currentIndex < photos.length - 1

  const navigateTo = useCallback(
    (targetIndex: number) => {
      if (targetIndex === currentIndex || targetIndex < 0 || targetIndex >= photos.length) return
      const currentPhoto = photos[currentIndex]
      const dir: NavDirection = targetIndex > currentIndex ? 'next' : 'prev'
      setNavDir(dir)
      if (currentPhoto) {
        setOutgoingPhoto(currentPhoto)
        setBackdropPhoto(currentPhoto)
      }
      if (outgoingTimerRef.current) window.clearTimeout(outgoingTimerRef.current)
      outgoingTimerRef.current = window.setTimeout(() => {
        setOutgoingPhoto(null)
      }, 300)
      onSelectIndex(targetIndex)
    },
    [currentIndex, photos, onSelectIndex],
  )

  const requestClose = useCallback(() => {
    if (closing) return
    setClosing(true)
    closeTimerRef.current = window.setTimeout(() => {
      onClose()
    }, 200)
  }, [closing, onClose])

  // Trigger entrance transition after first paint so backdrop & photo fade/scale in smoothly
  useEffect(() => {
    let raf1 = 0
    let raf2 = 0
    raf1 = requestAnimationFrame(() => {
      raf2 = requestAnimationFrame(() => {
        setEntered(true)
      })
    })
    return () => {
      cancelAnimationFrame(raf1)
      cancelAnimationFrame(raf2)
      if (closeTimerRef.current) window.clearTimeout(closeTimerRef.current)
      if (outgoingTimerRef.current) window.clearTimeout(outgoingTimerRef.current)
    }
  }, [])

  // Reset per-photo load state; if preview is already cached, still transition smoothly on next frame
  useEffect(() => {
    setConfirmingDelete(false)
    setFullLoaded(false)
    let raf = 0
    if (previewImgRef.current?.complete && previewImgRef.current.naturalWidth > 0) {
      raf = requestAnimationFrame(() => setFullLoaded(true))
    }
    return () => cancelAnimationFrame(raf)
  }, [photo?.id])

  // Preload adjacent fast previews only after the current photo finishes loading
  // so neighbor fetches never compete with the image the user is waiting on.
  useEffect(() => {
    if (!fullLoaded) return
    const preload = (idx: number) => {
      const target = photos[idx]
      if (!target) return
      const img = new Image()
      img.src = photoUrl(target.preview_path || target.path)
    }
    if (hasNext) preload(currentIndex + 1)
    if (hasPrev) preload(currentIndex - 1)
  }, [fullLoaded, photos, currentIndex, hasNext, hasPrev])

  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        if (confirmingDelete) {
          setConfirmingDelete(false)
        } else {
          requestClose()
        }
      } else if (e.key === 'ArrowLeft' && hasPrev) {
        navigateTo(currentIndex - 1)
      } else if (e.key === 'ArrowRight' && hasNext) {
        navigateTo(currentIndex + 1)
      } else if (e.key === 'i' || e.key === 'I') {
        setShowInfo((prev) => !prev)
      }
    }
    document.addEventListener('keydown', handleKeyDown)
    document.body.style.overflow = 'hidden'
    return () => {
      document.removeEventListener('keydown', handleKeyDown)
      document.body.style.overflow = ''
    }
  }, [requestClose, confirmingDelete, hasPrev, hasNext, currentIndex, navigateTo])

  if (!photo) return null

  const hasMeta = Boolean(
    photo.caption ||
      photo.description ||
      photo.camera ||
      photo.lens ||
      photo.aperture ||
      photo.shutter_speed ||
      photo.iso ||
      photo.location ||
      photo.date_taken ||
      (photo.tags && photo.tags.length > 0),
  )

  const handleTouchStart = (e: React.TouchEvent) => {
    if (e.touches.length !== 1) return
    touchStartRef.current = {
      x: e.touches[0].clientX,
      y: e.touches[0].clientY,
    }
  }

  const handleTouchEnd = (e: React.TouchEvent) => {
    if (!touchStartRef.current || e.changedTouches.length !== 1) return
    const dx = e.changedTouches[0].clientX - touchStartRef.current.x
    const dy = e.changedTouches[0].clientY - touchStartRef.current.y
    touchStartRef.current = null

    // Only treat primarily horizontal swipes > 50px as navigation
    if (Math.abs(dx) > 50 && Math.abs(dx) > Math.abs(dy) * 1.2) {
      if (dx < 0 && hasNext) {
        navigateTo(currentIndex + 1)
      } else if (dx > 0 && hasPrev) {
        navigateTo(currentIndex - 1)
      }
    }
  }

  const isVisible = entered && !closing
  const hasThumb = Boolean(photo.thumbnail_path)
  const hasDims = photo.width > 0 && photo.height > 0
  const stageFrameStyle = getStageFrameStyle(photo)

  const incomingAnimClass =
    navDir === 'next'
      ? 'animate-lightbox-in-next'
      : navDir === 'prev'
        ? 'animate-lightbox-in-prev'
        : 'animate-lightbox-frame'

  const outgoingAnimClass =
    navDir === 'next' ? 'animate-lightbox-out-next' : 'animate-lightbox-out-prev'

  return (
    <div
      className={`fixed inset-0 z-50 flex flex-col items-center justify-center overflow-hidden bg-black/50 p-2 backdrop-blur-2xl transition-opacity duration-300 ease-out motion-reduce:transition-none sm:p-6 ${
        isVisible ? 'opacity-100' : 'opacity-0'
      }`}
      onClick={(e) => {
        if (e.target === e.currentTarget) requestClose()
      }}
      onTouchStart={handleTouchStart}
      onTouchEnd={handleTouchEnd}
    >
      {/* Crossfading ambient blurred backdrop derived from cached thumbnails */}
      <div className="pointer-events-none absolute inset-0 -z-10 overflow-hidden" aria-hidden="true">
        {backdropPhoto && backdropPhoto.id !== photo.id && (
          <img
            src={photoUrl(
              backdropPhoto.thumbnail_path || backdropPhoto.preview_path || backdropPhoto.path,
            )}
            alt=""
            className="absolute inset-0 h-full w-full scale-110 object-cover opacity-35 blur-3xl saturate-125"
          />
        )}
        <img
          key={photo.id}
          src={photoUrl(photo.thumbnail_path || photo.preview_path || photo.path)}
          alt=""
          className="animate-lightbox-backdrop absolute inset-0 h-full w-full scale-110 object-cover opacity-35 blur-3xl saturate-125"
        />
        <div className="absolute inset-0 bg-black/30" />
      </div>

      {/* Top toolbar */}
      <div
        className={`relative z-10 mb-2 flex w-full max-w-[94vw] items-center justify-between gap-2 transition-all duration-300 ease-out sm:mb-3 sm:max-w-[90vw] ${
          isVisible ? 'translate-y-0 opacity-100' : '-translate-y-2 opacity-0'
        }`}
      >
        <div className="flex items-center gap-2">
          {photos.length > 1 && (
            <span className="mono rounded-full border border-white/10 bg-black/40 px-3 py-1 text-xs text-white/75 backdrop-blur-md">
              {currentIndex + 1} / {photos.length}
            </span>
          )}
          {isAdmin && onDelete && (
            <>
              {!confirmingDelete ? (
                <button
                  onClick={() => setConfirmingDelete(true)}
                  aria-label="Delete photo"
                  title="Delete photo"
                  className="flex h-9 w-9 items-center justify-center rounded-full border border-white/10 bg-black/40 text-red-400 backdrop-blur-md transition-colors hover:bg-black/60 hover:text-red-300"
                >
                  <svg className="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                  </svg>
                </button>
              ) : (
                <div className="flex items-center gap-2 rounded-full border border-red-500/30 bg-black/55 px-3 py-1 text-xs backdrop-blur-md">
                  <span className="text-white/85">Delete?</span>
                  <button
                    onClick={() => onDelete(photo.id)}
                    disabled={isDeleting}
                    className="rounded-full bg-red-500/25 px-2.5 py-0.5 font-medium text-red-200 hover:bg-red-500/35 disabled:opacity-50"
                  >
                    {isDeleting ? 'Deleting...' : 'Confirm'}
                  </button>
                  <button
                    onClick={() => setConfirmingDelete(false)}
                    disabled={isDeleting}
                    className="rounded-full px-2 py-0.5 text-white/65 hover:text-white"
                  >
                    Cancel
                  </button>
                </div>
              )}
            </>
          )}
        </div>

        <div className="flex items-center gap-2">
          <a
            href={photoUrl(photo.path)}
            download={photo.filename}
            aria-label="Download original"
            title="Download full-resolution original"
            className="flex h-9 w-9 items-center justify-center rounded-full border border-white/10 bg-black/40 text-white/70 backdrop-blur-md transition-colors hover:bg-black/60 hover:text-white"
          >
            <svg className="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-4l-4 4m0 0l-4-4m4 4V4" />
            </svg>
          </a>
          {hasMeta && (
            <button
              onClick={() => setShowInfo((prev) => !prev)}
              aria-label={showInfo ? 'Hide details' : 'Show details'}
              title="Toggle photo info (I)"
              className={`flex h-9 w-9 items-center justify-center rounded-full border border-white/10 bg-black/40 backdrop-blur-md transition-colors hover:bg-black/60 ${
                showInfo ? 'text-white' : 'text-white/55 hover:text-white/85'
              }`}
            >
              <svg className="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
            </button>
          )}
          {isAdmin && onEdit && (
            <button
              onClick={() => onEdit(photo)}
              aria-label="Edit photo"
              title="Edit photo"
              className="flex h-9 w-9 items-center justify-center rounded-full border border-white/10 bg-black/40 text-white/75 backdrop-blur-md transition-colors hover:bg-black/60 hover:text-white"
            >
              <svg className="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
              </svg>
            </button>
          )}
          <button
            onClick={requestClose}
            aria-label="Close"
            title="Close (Esc)"
            className="flex h-9 w-9 items-center justify-center rounded-full border border-white/10 bg-black/40 text-white/75 backdrop-blur-md transition-colors hover:bg-black/60 hover:text-white"
          >
            <svg className="h-4 w-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>
      </div>

      {deleteError && (
        <div className="relative z-10 mb-2 w-full max-w-[90vw] rounded-sm border border-red-500/30 bg-red-500/15 px-3 py-2 text-xs text-red-200 backdrop-blur-md">
          {deleteError}
        </div>
      )}

      {/* Stage with prev/next buttons, directional slide transitions, and zero-jump blur-up crossfade */}
      <div
        className={`relative z-10 flex max-h-[75vh] w-full max-w-[94vw] flex-1 items-center justify-center transition-all duration-300 ease-out motion-reduce:transition-none sm:max-w-[90vw] ${
          isVisible ? 'scale-100 translate-y-0 opacity-100' : 'scale-[0.95] translate-y-2 opacity-0'
        }`}
        onClick={(e) => {
          if (e.target === e.currentTarget) requestClose()
        }}
      >
        {hasPrev && (
          <button
            onClick={() => navigateTo(currentIndex - 1)}
            aria-label="Previous photo"
            className="absolute left-1 z-20 flex h-10 w-10 items-center justify-center rounded-full border border-white/10 bg-black/40 text-white/85 backdrop-blur-md transition hover:bg-black/65 hover:text-white sm:left-3"
          >
            <svg className="h-5 w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M15 19l-7-7 7-7" />
            </svg>
          </button>
        )}

        {/* Outgoing photo gliding away smoothly in the opposite direction */}
        {outgoingPhoto && outgoingPhoto.id !== photo.id && (
          <div
            key={`out-${outgoingPhoto.id}`}
            style={getStageFrameStyle(outgoingPhoto)}
            aria-hidden="true"
            className={`${outgoingAnimClass} pointer-events-none absolute flex items-center justify-center overflow-hidden rounded-lg shadow-2xl ring-1 ring-white/10 ${
              outgoingPhoto.width > 0 && outgoingPhoto.height > 0 ? '' : 'max-h-[75vh] max-w-full'
            }`}
          >
            <img
              src={photoUrl(
                outgoingPhoto.preview_path || outgoingPhoto.thumbnail_path || outgoingPhoto.path,
              )}
              alt=""
              className={
                outgoingPhoto.width > 0 && outgoingPhoto.height > 0
                  ? 'h-full w-full object-cover'
                  : 'block max-h-[75vh] max-w-[94vw] object-contain sm:max-w-[86vw]'
              }
            />
          </div>
        )}

        {/* Incoming / current photo gliding cleanly into place */}
        <div
          key={photo.id}
          style={stageFrameStyle}
          className={`${incomingAnimClass} relative flex items-center justify-center overflow-hidden rounded-lg shadow-2xl ring-1 ring-white/10 ${
            hasDims ? '' : 'max-h-[75vh] max-w-full'
          }`}
        >
          {/* Cached thumbnail fills the exact aspect-ratio frame at 0ms with zero layout shift */}
          {hasThumb && (
            <img
              src={photoUrl(photo.thumbnail_path)}
              alt=""
              aria-hidden="true"
              className={`${
                hasDims
                  ? 'absolute inset-0 h-full w-full object-cover'
                  : 'block max-h-[75vh] max-w-[94vw] object-contain sm:max-w-[86vw]'
              } transition-[filter,transform,opacity] duration-500 ease-out motion-reduce:transition-none ${
                fullLoaded ? 'scale-100 blur-0 opacity-0' : 'scale-[1.03] blur-md opacity-100'
              }`}
            />
          )}

          {/* 2048px preview crossfades cleanly on top of the thumbnail */}
          <img
            ref={previewImgRef}
            src={photoUrl(photo.preview_path || photo.path)}
            alt={photo.caption}
            onLoad={() => setFullLoaded(true)}
            className={`${
              hasDims
                ? 'absolute inset-0 h-full w-full object-cover'
                : hasThumb
                  ? 'absolute inset-0 h-full w-full object-contain'
                  : 'block max-h-[75vh] max-w-[94vw] object-contain sm:max-w-[86vw]'
            } transition-opacity duration-500 ease-out motion-reduce:transition-none ${
              fullLoaded || !hasThumb ? 'opacity-100' : 'opacity-0'
            }`}
          />
        </div>

        {hasNext && (
          <button
            onClick={() => navigateTo(currentIndex + 1)}
            aria-label="Next photo"
            className="absolute right-1 z-20 flex h-10 w-10 items-center justify-center rounded-full border border-white/10 bg-black/40 text-white/85 backdrop-blur-md transition hover:bg-black/65 hover:text-white sm:right-3"
          >
            <svg className="h-5 w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 5l7 7-7 7" />
            </svg>
          </button>
        )}
      </div>

      {/* Dedicated info panel below image (never overlaps photo on mobile, toggleable with I / info icon) */}
      {hasMeta && showInfo && (
        <div
          className={`relative z-10 mt-3 w-full max-w-[94vw] rounded-lg border border-white/10 bg-black/45 px-4 py-3 backdrop-blur-md transition-all duration-300 ease-out sm:max-w-3xl ${
            isVisible ? 'translate-y-0 opacity-100' : 'translate-y-2 opacity-0'
          }`}
        >
          <div key={photo.id} className="animate-lightbox-meta">
            {cleanCaption(photo.caption) && (
              <p className="text-sm font-medium text-white/95 sm:text-base">
                {cleanCaption(photo.caption)}
              </p>
            )}
            {photo.description && (
              <p className="mt-1 text-xs text-white/80 sm:text-sm">{photo.description}</p>
            )}
            <div className="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-white/65">
              {photo.camera && <span>{photo.camera}</span>}
              {photo.lens && <span>{photo.lens}</span>}
              {photo.aperture && <span>{photo.aperture}</span>}
              {photo.shutter_speed && <span>{photo.shutter_speed}</span>}
              {photo.iso && <span>ISO {photo.iso}</span>}
              {photo.location && <span>{photo.location}</span>}
              {photo.date_taken && <span>{photo.date_taken}</span>}
            </div>
            {photo.tags && photo.tags.length > 0 && (
              <div className="mt-2.5 flex flex-wrap gap-1.5">
                {photo.tags.map((tag) => (
                  <button
                    key={tag.id}
                    type="button"
                    onClick={() => onTagClick?.(tag.name)}
                    className="rounded-md bg-white/10 px-2 py-0.5 text-xs text-white/80 transition-colors hover:bg-white/20 hover:text-white"
                  >
                    #{tag.name}
                  </button>
                ))}
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  )
}
