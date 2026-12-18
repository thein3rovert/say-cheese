import { useState, useCallback, useEffect, useMemo, useRef } from 'react'
import {
  useInfinitePhotos,
  usePhotoSearch,
  useDeletePhoto,
  useUpdatePhoto,
} from '../api/photos'
import type { Photo, PhotoUpdatePayload, Tag } from '../api/photos'
import { Lightbox } from './Lightbox'
import { EditModal } from './EditModal'

type LayoutMode = 'justified' | 'masonry' | 'grid'

const LAYOUT_STORAGE_KEY = 'say-cheese-layout'

function readStoredLayout(): LayoutMode {
  try {
    const val = window.localStorage.getItem(LAYOUT_STORAGE_KEY)
    if (val === 'masonry' || val === 'justified' || val === 'grid') return val
  } catch {
    // ignore storage errors
  }
  return 'masonry'
}

function photoUrl(path: string) {
  return `/${path}`
}

function cleanCaption(caption?: string): string {
  if (!caption) return ''
  return caption.replace(/\s*\(\s*\d+\s+of\s+\d+\s*\)\s*$/i, '').trim()
}

function photoAspectRatio(photo: Photo): number {
  if (photo.width > 0 && photo.height > 0) {
    return photo.width / photo.height
  }
  return 1.5 // default 3:2 aspect ratio when dimensions are unknown
}

function ProgressiveGridImage({ photo }: { photo: Photo }) {
  const [loaded, setLoaded] = useState(false)
  const imgRef = useRef<HTMLImageElement | null>(null)
  const src = photoUrl(photo.thumbnail_path || photo.path)

  useEffect(() => {
    setLoaded(false)
    let raf1 = 0
    let raf2 = 0
    if (imgRef.current?.complete && imgRef.current.naturalWidth > 0) {
      // Paint one blurred frame first so even warm refreshes smoothly unblur into focus
      raf1 = requestAnimationFrame(() => {
        raf2 = requestAnimationFrame(() => setLoaded(true))
      })
    }
    return () => {
      cancelAnimationFrame(raf1)
      cancelAnimationFrame(raf2)
    }
  }, [src])

  return (
    <>
      {/* Inline ~24px LQIP blur placeholder renders at 0ms before the grid thumbnail finishes loading */}
      {photo.blur_data_url ? (
        <img
          src={photo.blur_data_url}
          alt=""
          aria-hidden="true"
          className={`pointer-events-none absolute inset-0 h-full w-full scale-110 object-cover blur-xl transition-opacity duration-700 ease-out motion-reduce:transition-none ${
            loaded ? 'opacity-0' : 'opacity-100'
          }`}
        />
      ) : (
        <div
          aria-hidden="true"
          className={`pointer-events-none absolute inset-0 bg-white/[0.03] transition-opacity duration-500 ${
            loaded ? 'opacity-0' : 'animate-pulse opacity-100'
          }`}
        />
      )}

      <img
        ref={imgRef}
        src={src}
        alt={photo.caption}
        loading="lazy"
        decoding="async"
        onLoad={() => setLoaded(true)}
        className={`relative block h-full w-full object-cover transition-[opacity,filter,transform] duration-500 ease-out motion-reduce:transition-none ${
          loaded
            ? 'scale-100 blur-0 opacity-100 group-hover:scale-105'
            : 'scale-[1.03] blur-md opacity-0'
        }`}
      />
    </>
  )
}

const SKELETON_RATIOS = [0.67, 1.5, 0.75, 0.67, 1.5, 0.67, 0.8, 1.5, 0.67]

interface GalleryProps {
  isAdmin?: boolean
  onUploadFiles?: (files: File[]) => void
}

export default function Gallery({ isAdmin = false, onUploadFiles }: GalleryProps) {
  const [query, setQuery] = useState('')
  const [debouncedQuery, setDebouncedQuery] = useState('')
  const [activeTag, setActiveTag] = useState<string | null>(null)
  const [layout, setLayout] = useState<LayoutMode>(readStoredLayout)
  const [selectedIndex, setSelectedIndex] = useState<number | null>(null)
  const [editingPhoto, setEditingPhoto] = useState<Photo | null>(null)
  const [isDragging, setIsDragging] = useState(false)
  const dragCounterRef = useRef(0)
  const loadMoreRef = useRef<HTMLDivElement>(null)

  const handleLayoutChange = useCallback((next: LayoutMode) => {
    setLayout(next)
    try {
      window.localStorage.setItem(LAYOUT_STORAGE_KEY, next)
    } catch {
      // ignore storage errors
    }
  }, [])

  useEffect(() => {
    const trimmed = query.trim()
    if (trimmed === '') {
      setDebouncedQuery('')
      return
    }
    const timer = window.setTimeout(() => {
      setDebouncedQuery(trimmed)
    }, 250)
    return () => window.clearTimeout(timer)
  }, [query])

  const effectiveSearch = activeTag ? `tags:${activeTag}` : debouncedQuery
  const isSearching = effectiveSearch.length > 0

  const infiniteQuery = useInfinitePhotos(24)
  const searchQuery = usePhotoSearch(effectiveSearch)
  const deletePhoto = useDeletePhoto()
  const updatePhoto = useUpdatePhoto()

  const photos = useMemo(() => {
    if (isSearching) {
      return searchQuery.data?.photos ?? []
    }
    return infiniteQuery.data?.pages.flatMap((page) => page.photos) ?? []
  }, [isSearching, searchQuery.data, infiniteQuery.data])

  const isLoading = isSearching ? searchQuery.isLoading : infiniteQuery.isLoading
  const isError = isSearching ? searchQuery.isError : infiniteQuery.isError
  const errorObj = isSearching ? searchQuery.error : infiniteQuery.error
  const refetch = isSearching ? searchQuery.refetch : infiniteQuery.refetch

  // Infinite scroll sentinel
  const { hasNextPage, isFetchingNextPage, fetchNextPage } = infiniteQuery
  useEffect(() => {
    if (isSearching || !hasNextPage || !loadMoreRef.current) return
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries[0]?.isIntersecting && hasNextPage && !isFetchingNextPage) {
          void fetchNextPage()
        }
      },
      { rootMargin: '300px' },
    )
    observer.observe(loadMoreRef.current)
    return () => observer.disconnect()
  }, [isSearching, hasNextPage, isFetchingNextPage, fetchNextPage])

  const handleTagClick = useCallback((tagName: string) => {
    setActiveTag(tagName)
    setQuery('')
    setDebouncedQuery('')
    setSelectedIndex(null)
  }, [])

  const handlePhotoClick = useCallback(
    (index: number) => {
      deletePhoto.reset()
      setSelectedIndex(index)
    },
    [deletePhoto],
  )

  const handleCloseLightbox = useCallback(() => {
    deletePhoto.reset()
    setSelectedIndex(null)
  }, [deletePhoto])

  const handleCloseEdit = useCallback(() => {
    updatePhoto.reset()
    setEditingPhoto(null)
  }, [updatePhoto])

  const handleEdit = useCallback(
    (photo: Photo) => {
      updatePhoto.reset()
      setSelectedIndex(null)
      setEditingPhoto(photo)
    },
    [updatePhoto],
  )

  const handleDelete = useCallback(
    (id: string) => {
      deletePhoto.mutate(id, {
        onSuccess: () => {
          setSelectedIndex(null)
        },
      })
    },
    [deletePhoto],
  )

  const handleSave = useCallback(
    (photo: PhotoUpdatePayload) => {
      updatePhoto.mutate(photo, {
        onSuccess: () => {
          setEditingPhoto(null)
        },
      })
    },
    [updatePhoto],
  )

  // Admin drag-and-drop multi-file upload handlers
  const handleDragEnter = (e: React.DragEvent) => {
    if (!isAdmin || !onUploadFiles) return
    e.preventDefault()
    dragCounterRef.current++
    if (e.dataTransfer.types.includes('Files')) {
      setIsDragging(true)
    }
  }

  const handleDragLeave = (e: React.DragEvent) => {
    if (!isAdmin || !onUploadFiles) return
    e.preventDefault()
    dragCounterRef.current--
    if (dragCounterRef.current <= 0) {
      dragCounterRef.current = 0
      setIsDragging(false)
    }
  }

  const handleDragOver = (e: React.DragEvent) => {
    if (!isAdmin || !onUploadFiles) return
    e.preventDefault()
  }

  const handleDrop = (e: React.DragEvent) => {
    if (!isAdmin || !onUploadFiles) return
    e.preventDefault()
    dragCounterRef.current = 0
    setIsDragging(false)
    const dropped = Array.from(e.dataTransfer.files).filter((f) =>
      f.type.startsWith('image/'),
    )
    if (dropped.length > 0) {
      onUploadFiles(dropped)
    }
  }

  const renderOverlay = (photo: Photo) => {
    const title = cleanCaption(photo.caption)
    return (
      <div className="hidden absolute inset-x-0 bottom-0 bg-linear-to-t from-black/85 via-black/45 to-transparent p-4 opacity-0 transition-opacity sm:block sm:group-hover:opacity-100">
        {title && <p className="truncate text-sm font-medium text-white/90">{title}</p>}
        {photo.description && (
          <p className="mt-1 line-clamp-2 text-xs text-white/70">
            {photo.description}
          </p>
        )}
        <div className="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-white/60">
          {photo.camera && <span>{photo.camera}</span>}
          {photo.lens && <span>{photo.lens}</span>}
          {photo.aperture && <span>{photo.aperture}</span>}
          {photo.shutter_speed && <span>{photo.shutter_speed}</span>}
          {photo.iso && <span>ISO {photo.iso}</span>}
        </div>
        {photo.tags && photo.tags.length > 0 && (
          <div className="mt-2 flex flex-wrap gap-1.5">
            {photo.tags.map((tag: Tag) => (
              <button
                key={tag.id}
                type="button"
                onClick={(e) => {
                  e.stopPropagation()
                  handleTagClick(tag.name)
                }}
                className="rounded-md bg-white/10 px-2 py-0.5 text-xs text-white/75 transition-colors hover:bg-white/20 hover:text-white"
              >
                #{tag.name}
              </button>
            ))}
          </div>
        )}
      </div>
    )
  }

  return (
    <div
      className="relative min-h-[calc(100vh-72px)] pb-12"
      onDragEnter={handleDragEnter}
      onDragLeave={handleDragLeave}
      onDragOver={handleDragOver}
      onDrop={handleDrop}
    >
      {/* Drag-and-drop overlay for admin mode */}
      {isDragging && (
        <div className="pointer-events-none fixed inset-0 z-40 flex items-center justify-center bg-black-base/80 backdrop-blur-xs">
          <div className="rounded-xl border-2 border-dashed border-white/30 bg-black-surface px-10 py-8 text-center">
            <p className="text-base font-medium text-white">Drop photos to upload</p>
            <p className="mt-1 text-xs text-white/50">EXIF &amp; XMP metadata will be extracted automatically</p>
          </div>
        </div>
      )}

      {/* Search bar, active tag chip & layout switcher */}
      <div
        className="flex flex-wrap items-center justify-between gap-3"
        style={{
          marginBottom: 'var(--spacing-4)',
          paddingLeft: 'var(--photo-grid-padding-x)',
          paddingRight: 'var(--photo-grid-padding-x)',
          paddingTop: 'var(--spacing-4)',
        }}
      >
        <div className="flex min-w-0 flex-1 flex-wrap items-center gap-3">
          <input
            type="text"
            placeholder="Search photos..."
            value={query}
            onChange={(e) => {
              if (activeTag) setActiveTag(null)
              setQuery(e.target.value)
            }}
            className="w-full max-w-md border border-white/5 bg-black-surface text-sm text-white/90 shadow-(--shadow-neu-black-inset) placeholder:text-white/30 focus:border-white/10 focus:outline-none focus:shadow-(--shadow-neu-black-active)"
            style={{
              paddingLeft: 'var(--spacing-4)',
              paddingRight: 'var(--spacing-4)',
              paddingTop: 'var(--spacing-3)',
              paddingBottom: 'var(--spacing-3)',
              borderRadius: 'var(--radius-xs)',
            }}
          />
          {activeTag && (
            <div className="inline-flex items-center gap-2 rounded-full border border-white/10 bg-black-surface px-3 py-1.5 text-xs text-white/85">
              <span>Tag: #{activeTag}</span>
              <button
                type="button"
                onClick={() => setActiveTag(null)}
                aria-label="Clear tag filter"
                className="text-white/50 hover:text-white"
              >
                ×
              </button>
            </div>
          )}
        </div>

        {/* Live Layout Switcher */}
        <div
          className="inline-flex items-center rounded-sm border border-white/5 bg-black-surface p-1 text-xs"
          style={{ boxShadow: 'var(--shadow-neu-black-inset-sm)' }}
          role="group"
          aria-label="Gallery layout"
        >
          {(
            [
              { id: 'masonry', label: 'Masonry' },
              { id: 'justified', label: 'Justified' },
              { id: 'grid', label: '3:2 Grid' },
            ] as const
          ).map((opt) => (
            <button
              key={opt.id}
              type="button"
              onClick={() => handleLayoutChange(opt.id)}
              className={`rounded-xs px-2.5 py-1 transition-colors ${
                layout === opt.id
                  ? 'bg-black-raised font-medium text-white'
                  : 'text-white/50 hover:text-white/80'
              }`}
            >
              {opt.label}
            </button>
          ))}
        </div>
      </div>

      {isLoading && (
        <div
          style={{
            paddingTop: 'var(--photo-grid-padding-top)',
            paddingLeft: 'var(--photo-grid-padding-x)',
            paddingRight: 'var(--photo-grid-padding-x)',
          }}
        >
          <div className="columns-2 gap-2 md:columns-3">
            {SKELETON_RATIOS.map((ratio, idx) => (
              <div
                key={idx}
                className="mb-2 break-inside-avoid animate-pulse rounded-(--photo-card-radius) bg-black-surface"
                style={{
                  aspectRatio: `${ratio}`,
                  boxShadow: 'var(--shadow-neu-black-inset)',
                }}
              />
            ))}
          </div>
        </div>
      )}

      {isError && (
        <div className="mx-auto my-12 max-w-md rounded-md border border-red-500/20 bg-red-500/10 p-4 text-center text-sm text-red-300">
          <p>{errorObj instanceof Error ? errorObj.message : 'Could not load photos.'}</p>
          <button
            onClick={() => refetch()}
            className="mt-3 rounded-sm bg-black-raised px-3 py-1.5 text-xs text-white/90 transition-colors hover:text-white"
          >
            Retry
          </button>
        </div>
      )}

      {/* Gallery views */}
      {!isError && photos.length > 0 && (
        <div
          style={{
            paddingTop: 'var(--photo-grid-padding-top)',
            paddingLeft: 'var(--photo-grid-padding-x)',
            paddingRight: 'var(--photo-grid-padding-x)',
          }}
        >
          {layout === 'justified' && (
            <div className="flex flex-wrap gap-2">
              {photos.map((photo, index) => {
                const ratio = photoAspectRatio(photo)
                return (
                  <div
                    key={photo.id}
                    className="group relative h-[200px] cursor-pointer overflow-hidden rounded-(--photo-card-radius) bg-black-surface sm:h-[280px] lg:h-[320px]"
                    style={{
                      flexGrow: ratio,
                      flexBasis: `${Math.round(ratio * 220)}px`,
                      boxShadow: 'var(--shadow-neu-black-inset)',
                    }}
                    onClick={() => handlePhotoClick(index)}
                  >
                    <ProgressiveGridImage photo={photo} />
                    {renderOverlay(photo)}
                  </div>
                )
              })}
              {/* Prevent the final incomplete row from over-stretching */}
              <div className="pointer-events-none h-0 grow-[10]" aria-hidden="true" />
            </div>
          )}

          {layout === 'masonry' && (
            <div className="columns-2 gap-2 md:columns-3">
              {photos.map((photo, index) => {
                const ratio = photoAspectRatio(photo)
                return (
                  <div
                    key={photo.id}
                    className="group relative mb-2 break-inside-avoid cursor-pointer overflow-hidden rounded-(--photo-card-radius) bg-black-surface"
                    style={{
                      aspectRatio: `${ratio}`,
                      boxShadow: 'var(--shadow-neu-black-inset)',
                    }}
                    onClick={() => handlePhotoClick(index)}
                  >
                    <ProgressiveGridImage photo={photo} />
                    {renderOverlay(photo)}
                  </div>
                )
              })}
            </div>
          )}

          {layout === 'grid' && (
            <div className="grid grid-cols-2 gap-2 md:grid-cols-3">
              {photos.map((photo, index) => (
                <div
                  key={photo.id}
                  className="group relative aspect-[3/2] w-full cursor-pointer overflow-hidden rounded-(--photo-card-radius) bg-black-surface"
                  style={{
                    boxShadow: 'var(--shadow-neu-black-inset)',
                  }}
                  onClick={() => handlePhotoClick(index)}
                >
                  <ProgressiveGridImage photo={photo} />
                  {renderOverlay(photo)}
                </div>
              ))}
            </div>
          )}

          {/* Pagination sentinel & fallback button */}
          {!isSearching && hasNextPage && (
            <div ref={loadMoreRef} className="mt-8 flex justify-center">
              <button
                type="button"
                onClick={() => fetchNextPage()}
                disabled={isFetchingNextPage}
                className="rounded-sm bg-black-surface px-5 py-2 text-xs text-white/75 transition-colors hover:bg-black-raised hover:text-white disabled:opacity-50"
                style={{ boxShadow: 'var(--shadow-neu-black-sm)' }}
              >
                {isFetchingNextPage ? 'Loading more...' : 'Load more'}
              </button>
            </div>
          )}
        </div>
      )}

      {!isError && !isLoading && photos.length === 0 && (
        <div className="py-20 text-center text-sm text-white/40">
          No photos found
        </div>
      )}

      {/* Lightbox Modal */}
      {selectedIndex !== null && photos[selectedIndex] && (
        <Lightbox
          photos={photos}
          currentIndex={selectedIndex}
          onSelectIndex={setSelectedIndex}
          onClose={handleCloseLightbox}
          onDelete={isAdmin ? handleDelete : undefined}
          onEdit={isAdmin ? handleEdit : undefined}
          onTagClick={handleTagClick}
          isAdmin={isAdmin}
          isDeleting={deletePhoto.isPending}
          deleteError={
            deletePhoto.isError
              ? deletePhoto.error instanceof Error
                ? deletePhoto.error.message
                : 'Failed to delete photo'
              : null
          }
        />
      )}

      {/* Edit Modal - Admin only */}
      {isAdmin && editingPhoto && (
        <EditModal
          photo={editingPhoto}
          onClose={handleCloseEdit}
          onSave={handleSave}
          isSaving={updatePhoto.isPending}
          error={
            updatePhoto.isError
              ? updatePhoto.error instanceof Error
                ? updatePhoto.error.message
                : 'Failed to update photo'
              : null
          }
        />
      )}
    </div>
  )
}
