import { useEffect, useState } from 'react'
import type { Photo } from '../api/photos'

function photoUrl(path: string) {
  return `/${path}`
}

interface LightboxProps {
  photo: Photo
  onClose: () => void
  onDelete?: (id: string) => void
  onEdit?: (photo: Photo) => void
  onTagClick?: (tagName: string) => void
  isAdmin?: boolean
  isDeleting?: boolean
  deleteError?: string | null
}

export function Lightbox({
  photo,
  onClose,
  onDelete,
  onEdit,
  onTagClick,
  isAdmin = false,
  isDeleting = false,
  deleteError = null,
}: LightboxProps) {
  const [confirmingDelete, setConfirmingDelete] = useState(false)

  useEffect(() => {
    setConfirmingDelete(false)
  }, [photo.id])

  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        if (confirmingDelete) {
          setConfirmingDelete(false)
        } else {
          onClose()
        }
      }
    }
    document.addEventListener('keydown', handleKeyDown)
    document.body.style.overflow = 'hidden'
    return () => {
      document.removeEventListener('keydown', handleKeyDown)
      document.body.style.overflow = ''
    }
  }, [onClose, confirmingDelete])

  const hasMeta = Boolean(
    photo.caption ||
      photo.description ||
      photo.camera ||
      photo.lens ||
      photo.location ||
      photo.date_taken ||
      (photo.tags && photo.tags.length > 0),
  )

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black-base/95 backdrop-blur-sm"
      onClick={(e) => {
        if (e.target === e.currentTarget) onClose()
      }}
    >
      <div
        className="relative max-h-[90vh] max-w-[90vw] overflow-hidden bg-black-surface"
        style={{
          borderRadius: 'var(--radius-lg)',
          boxShadow: 'var(--shadow-neu-black-inset)',
        }}
      >
        {/* Close button */}
        <button
          onClick={onClose}
          aria-label="Close"
          className="absolute top-4 z-10 rounded-full p-2 text-white/60 transition-colors hover:text-white/90"
          style={{
            right: 'var(--spacing-4)',
            width: 'var(--modal-btn-size)',
            height: 'var(--modal-btn-size)',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            boxShadow: 'var(--shadow-neu-black-inset)',
            background: 'var(--color-black-base)',
          }}
        >
          <svg className="h-5 w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
          </svg>
        </button>

        {/* Edit button - Admin only */}
        {isAdmin && onEdit && (
          <button
            onClick={() => onEdit(photo)}
            aria-label="Edit photo"
            className="absolute top-4 z-10 rounded-full p-2 text-white/60 transition-colors hover:text-white/90"
            style={{
              right: 'var(--modal-btn-offset)',
              width: 'var(--modal-btn-size)',
              height: 'var(--modal-btn-size)',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              boxShadow: 'var(--shadow-neu-black-inset)',
              background: 'var(--color-black-base)',
            }}
          >
            <svg className="h-5 w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
            </svg>
          </button>
        )}

        {/* Delete controls - Admin only (in-app confirmation) */}
        {isAdmin && onDelete && (
          <div className="absolute top-4 z-10 flex items-center gap-2" style={{ left: 'var(--spacing-4)' }}>
            {!confirmingDelete ? (
              <button
                onClick={() => setConfirmingDelete(true)}
                aria-label="Delete photo"
                className="rounded-full p-2 text-red-400 transition-colors hover:text-red-300"
                style={{
                  width: 'var(--modal-btn-size)',
                  height: 'var(--modal-btn-size)',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                  boxShadow: 'var(--shadow-neu-black-inset)',
                  background: 'var(--color-black-base)',
                }}
              >
                <svg className="h-5 w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                </svg>
              </button>
            ) : (
              <div
                className="flex items-center gap-2 rounded-full border border-red-500/30 bg-black-base/95 px-3 py-1.5 text-xs"
                style={{ boxShadow: 'var(--shadow-overlay-sm)' }}
              >
                <span className="text-white/80">Delete?</span>
                <button
                  onClick={() => onDelete(photo.id)}
                  disabled={isDeleting}
                  className="rounded-full bg-red-500/20 px-2.5 py-0.5 font-medium text-red-300 transition-colors hover:bg-red-500/30 disabled:opacity-50"
                >
                  {isDeleting ? 'Deleting...' : 'Confirm'}
                </button>
                <button
                  onClick={() => setConfirmingDelete(false)}
                  disabled={isDeleting}
                  className="rounded-full px-2 py-0.5 text-white/60 transition-colors hover:text-white"
                >
                  Cancel
                </button>
              </div>
            )}
          </div>
        )}

        {deleteError && (
          <div className="absolute inset-x-4 top-16 z-10 rounded-sm border border-red-500/30 bg-black-base/90 px-3 py-2 text-xs text-red-300">
            {deleteError}
          </div>
        )}

        {/* Image */}
        <img
          src={photoUrl(photo.path)}
          alt={photo.caption}
          className="max-h-[80vh] max-w-[90vw] object-contain"
        />

        {/* Caption & metadata overlay at bottom */}
        {hasMeta && (
          <div
            className="absolute inset-x-0 bottom-0 bg-linear-to-t from-black/90 via-black/60 to-transparent"
            style={{ padding: 'var(--spacing-6)' }}
          >
            {photo.caption && (
              <p className="text-base font-medium text-white/90">{photo.caption}</p>
            )}
            {photo.description && (
              <p className="mt-1 text-sm text-white/75">{photo.description}</p>
            )}
            <div className="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-white/60">
              {photo.camera && <span>{photo.camera}</span>}
              {photo.lens && <span>{photo.lens}</span>}
              {photo.aperture && <span>{photo.aperture}</span>}
              {photo.shutter_speed && <span>{photo.shutter_speed}</span>}
              {photo.iso && <span>ISO {photo.iso}</span>}
              {photo.location && <span>{photo.location}</span>}
              {photo.date_taken && <span>{photo.date_taken}</span>}
            </div>
            {photo.tags && photo.tags.length > 0 && (
              <div className="mt-3 flex flex-wrap gap-2">
                {photo.tags.map((tag) => (
                  <button
                    key={tag.id}
                    type="button"
                    onClick={() => onTagClick?.(tag.name)}
                    className="text-xs text-white/75 transition-colors hover:bg-white/20 hover:text-white"
                    style={{
                      paddingLeft: 'var(--spacing-2)',
                      paddingRight: 'var(--spacing-2)',
                      paddingTop: 'var(--spacing-1)',
                      paddingBottom: 'var(--spacing-1)',
                      borderRadius: 'var(--radius-md)',
                      backgroundColor: 'rgba(255,255,255,0.1)',
                    }}
                  >
                    #{tag.name}
                  </button>
                ))}
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  )
}
