import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'

export interface AuthStatus {
  authenticated: boolean
  configured: boolean
}

async function fetchAuthStatus(): Promise<AuthStatus> {
  const res = await fetch('/api/auth/me', {
    credentials: 'include',
  })
  if (!res.ok) throw new Error('Failed to check auth status')
  return res.json()
}

async function loginRequest(password: string): Promise<{ authenticated: boolean }> {
  const res = await fetch('/api/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    credentials: 'include',
    body: JSON.stringify({ password }),
  })
  if (!res.ok) {
    const body = await res.json().catch(() => ({}))
    throw new Error(body.error || 'Invalid password')
  }
  return res.json()
}

async function logoutRequest(): Promise<void> {
  const res = await fetch('/api/auth/logout', {
    method: 'POST',
    credentials: 'include',
  })
  if (!res.ok) throw new Error('Failed to log out')
}

export function useAuthStatus(enabled: boolean) {
  return useQuery({
    queryKey: ['auth', 'me'],
    queryFn: fetchAuthStatus,
    enabled,
    retry: false,
  })
}

export function useLogin() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: loginRequest,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['auth', 'me'] })
    },
  })
}

export function useLogout() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: logoutRequest,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['auth', 'me'] })
    },
  })
}
