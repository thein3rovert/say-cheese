import { useState, useCallback } from 'react'
import { useQuery, useInfiniteQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import type { Photo, Tag } from './types'

export type { Photo } from './types'
export type { Tag } from './types'

const API_BASE = '' // proxied via vite

export interface PhotosPageResponse {
  photos: Photo[]
  total: number
  limit: number
  offset: number
  has_more: boolean
}

async function fetchPhotos(): Promise<Photo[]> {
  const res = await fetch(`${API_BASE}/api/photos`)
  if (!res.ok) throw new Error('Failed to fetch photos')
  return res.json()
}

async function fetchPhotosPage(limit: number, offset: number): Promise<PhotosPageResponse> {
  const res = await fetch(`${API_BASE}/api/photos?limit=${limit}&offset=${offset}`)
  if (!res.ok) throw new Error('Failed to fetch photos')
  return res.json()
}

async function fetchTags(): Promise<Tag[]> {
  const res = await fetch(`${API_BASE}/api/tags`)
  if (!res.ok) throw new Error('Failed to fetch tags')
  return res.json()
}

async function searchPhotos(query: string): Promise<{ photos: Photo[]; search_query: string }> {
  const res = await fetch(`${API_BASE}/api/photos/search?q=${encodeURIComponent(query)}`)
  if (!res.ok) throw new Error('Failed to search photos')
  return res.json()
}

export async function uploadPhoto(file: File): Promise<Photo> {
  const formData = new FormData()
  formData.append('photo', file)

  const res = await fetch(`${API_BASE}/api/photos/upload`, {
    method: 'POST',
    credentials: 'include',
    body: formData,
  })
  if (!res.ok) {
    const body = await res.json().catch(() => ({}))
    throw new Error(body.error || `Failed to upload ${file.name}`)
  }
  return res.json()
}

export function usePhotos() {
  return useQuery({
    queryKey: ['photos'],
    queryFn: fetchPhotos,
  })
}

export function useInfinitePhotos(pageSize = 24) {
  return useInfiniteQuery({
    queryKey: ['photos', 'infinite', pageSize],
    queryFn: ({ pageParam }) => fetchPhotosPage(pageSize, pageParam),
    initialPageParam: 0,
    getNextPageParam: (lastPage) =>
      lastPage.has_more ? lastPage.offset + lastPage.photos.length : undefined,
  })
}

export function useTags() {
  return useQuery({
    queryKey: ['tags'],
    queryFn: fetchTags,
  })
}

export function usePhotoSearch(query: string) {
  return useQuery({
    queryKey: ['photos', 'search', query],
    queryFn: () => searchPhotos(query),
    enabled: query.length > 0,
  })
}

async function deletePhoto(id: string): Promise<void> {
  const res = await fetch(`${API_BASE}/api/photos/${id}`, {
    method: 'DELETE',
    credentials: 'include',
  })
  if (!res.ok) {
    const body = await res.json().catch(() => ({}))
    throw new Error(body.error || 'Failed to delete photo')
  }
}

export type PhotoUpdatePayload = Photo & { tag_names?: string[] }

async function updatePhoto(photo: PhotoUpdatePayload): Promise<Photo> {
  const res = await fetch(`${API_BASE}/api/photos/${photo.id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    credentials: 'include',
    body: JSON.stringify(photo),
  })
  if (!res.ok) {
    const body = await res.json().catch(() => ({}))
    throw new Error(body.error || 'Failed to update photo')
  }
  return res.json()
}

export function useUploadPhoto() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: uploadPhoto,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['photos'] })
      queryClient.invalidateQueries({ queryKey: ['tags'] })
    },
  })
}

export interface BatchUploadState {
  isUploading: boolean
  total: number
  completed: number
  succeeded: number
  errors: string[]
}

export function useBatchUpload() {
  const queryClient = useQueryClient()
  const [state, setState] = useState<BatchUploadState>({
    isUploading: false,
    total: 0,
    completed: 0,
    succeeded: 0,
    errors: [],
  })

  const clear = useCallback(() => {
    setState({ isUploading: false, total: 0, completed: 0, succeeded: 0, errors: [] })
  }, [])

  const uploadFiles = useCallback(
    async (files: File[]) => {
      if (files.length === 0) return
      setState({
        isUploading: true,
        total: files.length,
        completed: 0,
        succeeded: 0,
        errors: [],
      })

      let succeeded = 0
      const errors: string[] = []

      for (let i = 0; i < files.length; i++) {
        const file = files[i]
        try {
          await uploadPhoto(file)
          succeeded++
        } catch (err) {
          errors.push(err instanceof Error ? err.message : `Failed to upload ${file.name}`)
        }
        setState({
          isUploading: i + 1 < files.length,
          total: files.length,
          completed: i + 1,
          succeeded,
          errors: [...errors],
        })
      }

      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ['photos'] }),
        queryClient.invalidateQueries({ queryKey: ['tags'] }),
      ])
    },
    [queryClient],
  )

  return { ...state, uploadFiles, clear }
}

export function useDeletePhoto() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: deletePhoto,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['photos'] })
      queryClient.invalidateQueries({ queryKey: ['tags'] })
    },
  })
}

export function useUpdatePhoto() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: updatePhoto,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['photos'] })
      queryClient.invalidateQueries({ queryKey: ['tags'] })
    },
  })
}
