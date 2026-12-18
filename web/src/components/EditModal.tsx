import { useState, useEffect } from 'react'
import { useTags } from '../api/photos'
import type { Photo, PhotoUpdatePayload } from '../api/photos'
import { Combobox } from './Combobox'
import {
  COMMON_CAMERAS,
  COMMON_LENSES,
  COMMON_APERTURES,
  COMMON_SHUTTERS,
  COMMON_ISOS,
  COMMON_LOCATIONS,
} from '../constants/photoMetadata'

interface EditModalProps {
  photo: Photo
  onClose: () => void
  onSave: (photo: PhotoUpdatePayload) => void
  isSaving: boolean
  error?: string | null
}

export function EditModal({ photo, onClose, onSave, isSaving, error }: EditModalProps) {
  const [form, setForm] = useState({
    caption: photo.caption || '',
    description: photo.description || '',
    camera: photo.camera || '',
    lens: photo.lens || '',
    aperture: photo.aperture || '',
    shutter_speed: photo.shutter_speed || '',
    iso: photo.iso || '',
    location: photo.location || '',
    date_taken: photo.date_taken || '',
  })
  const [tags, setTags] = useState<string[]>(() => (photo.tags ?? []).map((t) => t.name))
  const [tagInput, setTagInput] = useState('')
  const [tagDropdownOpen, setTagDropdownOpen] = useState(false)
  const { data: existingTags = [] } = useTags()

  const addTag = (raw: string) => {
    const clean = raw.trim()
    if (!clean) return
    if (!tags.some((t) => t.toLowerCase() === clean.toLowerCase())) {
      setTags((prev) => [...prev, clean])
    }
    setTagInput('')
  }

  const removeTag = (name: string) => {
    setTags((prev) => prev.filter((t) => t !== name))
  }

  const suggestedTags = existingTags
    .map((t) => t.name)
    .filter(
      (name) =>
        !tags.some((t) => t.toLowerCase() === name.toLowerCase()) &&
        name.toLowerCase().includes(tagInput.trim().toLowerCase()),
    )

  const handleChange = (field: string, value: string) => {
    setForm((prev) => ({ ...prev, [field]: value }))
  }

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    const finalTags = tagInput.trim()
      ? Array.from(new Set([...tags, tagInput.trim()]))
      : tags
    onSave({ ...photo, ...form, tag_names: finalTags })
  }

  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose()
    }
    document.addEventListener('keydown', handleKeyDown)
    document.body.style.overflow = 'hidden'
    return () => {
      document.removeEventListener('keydown', handleKeyDown)
      document.body.style.overflow = ''
    }
  }, [onClose])

  const inputStyle: React.CSSProperties = {
    background: 'var(--color-black-raised)',
    border: '1px solid rgba(255,255,255,0.05)',
    borderRadius: 'var(--radius-sm)',
    padding: 'var(--spacing-2) var(--spacing-3)',
    color: 'rgba(255,255,255,0.9)',
    fontSize: '0.875rem',
    width: '100%',
  }

  const labelStyle: React.CSSProperties = {
    display: 'block',
    fontSize: '0.75rem',
    color: 'rgba(255,255,255,0.5)',
    marginBottom: 'var(--spacing-1)',
    textTransform: 'uppercase' as const,
    letterSpacing: '0.05em',
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-end justify-center bg-black-base/90 backdrop-blur-sm sm:items-center sm:p-4"
      onClick={(e) => {
        if (e.target === e.currentTarget) onClose()
      }}
    >
      <div
        className="flex max-h-[92vh] w-full flex-col overflow-hidden rounded-t-2xl bg-black-surface sm:max-h-[90vh] sm:max-w-lg sm:rounded-xl"
        style={{
          boxShadow: 'var(--shadow-neu-black-inset)',
        }}
      >
        {/* Sticky Header */}
        <div className="flex shrink-0 items-center justify-between border-b border-white/5 px-5 py-4 sm:px-6">
          <div className="flex items-center gap-3">
            <img
              src={`/${photo.thumbnail_path || photo.path}`}
              alt=""
              className="h-9 w-9 rounded-sm object-cover"
            />
            <h2 className="text-base font-medium text-white/90">Edit Photo</h2>
          </div>
          <button
            type="button"
            onClick={onClose}
            aria-label="Close"
            className="p-1 text-white/60 transition-colors hover:text-white/90"
          >
            <svg className="h-5 w-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>

        <form onSubmit={handleSubmit} className="flex min-h-0 flex-1 flex-col">
          {/* Scrollable Form Body */}
          <div className="flex-1 space-y-4 overflow-y-auto px-5 py-4 sm:px-6 sm:py-5">
            <div>
              <label style={labelStyle}>Title</label>
              <input
                type="text"
                value={form.caption}
                onChange={(e) => handleChange('caption', e.target.value)}
                style={inputStyle}
                placeholder="EVENING WALKS"
              />
            </div>

            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <Combobox
                label="Camera"
                value={form.camera}
                onChange={(value) => handleChange('camera', value)}
                options={COMMON_CAMERAS}
                placeholder="FUJIFILM X-E4"
              />
              <Combobox
                label="Lens"
                value={form.lens}
                onChange={(value) => handleChange('lens', value)}
                options={COMMON_LENSES}
                placeholder="23mm"
              />
            </div>

            <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 sm:gap-4">
              <Combobox
                label="Aperture"
                value={form.aperture}
                onChange={(value) => handleChange('aperture', value)}
                options={COMMON_APERTURES}
                placeholder="f/2.8"
              />
              <Combobox
                label="Shutter"
                value={form.shutter_speed}
                onChange={(value) => handleChange('shutter_speed', value)}
                options={COMMON_SHUTTERS}
                placeholder="1/500s"
              />
              <div className="col-span-2 sm:col-span-1">
                <Combobox
                  label="ISO"
                  value={form.iso}
                  onChange={(value) => handleChange('iso', value)}
                  options={COMMON_ISOS}
                  placeholder="400"
                />
              </div>
            </div>

            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <Combobox
                label="Location"
                value={form.location}
                onChange={(value) => handleChange('location', value)}
                options={COMMON_LOCATIONS}
                placeholder="Tokyo, Japan"
              />
              <div>
                <label style={labelStyle}>Date Taken</label>
                <input
                  type="date"
                  value={form.date_taken}
                  onChange={(e) => handleChange('date_taken', e.target.value)}
                  style={inputStyle}
                />
              </div>
            </div>

            <div>
              <label style={labelStyle}>Description</label>
              <textarea
                value={form.description}
                onChange={(e) => handleChange('description', e.target.value)}
                style={{ ...inputStyle, minHeight: '80px', resize: 'vertical' }}
                placeholder="Add a description..."
              />
            </div>

            <div className="relative">
              <label style={labelStyle}>Tags</label>
              <div
                className="flex flex-wrap items-center gap-1.5 rounded-sm border border-white/5 bg-black-raised px-2.5 py-2"
                style={{ boxShadow: 'var(--shadow-neu-black-inset-sm)' }}
              >
                {tags.map((tag) => (
                  <span
                    key={tag}
                    className="inline-flex items-center gap-1 rounded-md bg-white/10 px-2 py-0.5 text-xs text-white/85"
                  >
                    {tag}
                    <button
                      type="button"
                      onClick={() => removeTag(tag)}
                      aria-label={`Remove ${tag}`}
                      className="text-white/50 hover:text-white"
                    >
                      ×
                    </button>
                  </span>
                ))}
                <input
                  type="text"
                  value={tagInput}
                  onFocus={() => setTagDropdownOpen(true)}
                  onBlur={() => window.setTimeout(() => setTagDropdownOpen(false), 120)}
                  onChange={(e) => {
                    setTagInput(e.target.value)
                    setTagDropdownOpen(true)
                  }}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter' || e.key === ',') {
                      e.preventDefault()
                      addTag(tagInput)
                    } else if (e.key === 'Backspace' && tagInput === '' && tags.length > 0) {
                      removeTag(tags[tags.length - 1])
                    }
                  }}
                  placeholder={tags.length === 0 ? 'Add tags (press Enter)...' : 'Add tag...'}
                  className="min-w-[120px] flex-1 bg-transparent text-sm text-white/90 placeholder:text-white/30 focus:outline-none"
                />
              </div>
              {tagDropdownOpen && suggestedTags.length > 0 && (
                <div
                  className="absolute z-50 mt-1 max-h-40 w-full overflow-auto rounded-sm bg-black-surface py-1"
                  style={{ boxShadow: 'var(--shadow-overlay-md)' }}
                >
                  {suggestedTags.map((suggestion) => (
                    <button
                      key={suggestion}
                      type="button"
                      onMouseDown={(e) => {
                        e.preventDefault()
                        addTag(suggestion)
                      }}
                      className="block w-full px-3 py-1.5 text-left text-xs text-white/80 hover:bg-white/5 hover:text-white"
                    >
                      #{suggestion}
                    </button>
                  ))}
                </div>
              )}
            </div>

            {error && (
              <div className="rounded-sm border border-red-500/20 bg-red-500/10 px-3 py-2 text-xs text-red-300">
                {error}
              </div>
            )}
          </div>

          {/* Sticky Footer */}
          <div className="flex shrink-0 justify-end gap-3 border-t border-white/5 bg-black-surface px-5 py-3.5 sm:px-6">
            <button
              type="button"
              onClick={onClose}
              className="rounded-sm px-4 py-2 text-sm text-white/60 transition-colors hover:text-white/90"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={isSaving}
              className="rounded-sm bg-black-raised px-4 py-2 text-sm font-medium text-white/90 transition-colors hover:text-white disabled:opacity-50"
              style={{ boxShadow: 'var(--shadow-neu-black-sm)' }}
            >
              {isSaving ? 'Saving...' : 'Save'}
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
