// Minimal fetch wrapper. Authentication relies on an httpOnly cookie set by the
// backend, so JavaScript never sees the token (it is not exposed to XSS).

export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
  ) {
    super(message)
  }
}

// Called when any request returns 401, so the app can drop its local session.
let onUnauthorized: () => void = () => {}
export function setUnauthorizedHandler(fn: () => void) {
  onUnauthorized = fn
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(`/api${path}`, {
    method,
    credentials: 'include',
    headers: body !== undefined ? { 'Content-Type': 'application/json' } : {},
    body: body !== undefined ? JSON.stringify(body) : undefined,
  })

  if (res.status === 204) return undefined as T

  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    if (res.status === 401) onUnauthorized()
    throw new ApiError(res.status, data.error ?? `Request failed (${res.status})`)
  }
  return data as T
}

export const api = {
  get: <T>(path: string) => request<T>('GET', path),
  post: <T>(path: string, body?: unknown) => request<T>('POST', path, body ?? {}),
}

// ---- Types shared with the backend JSON ----

export interface User {
  id: string
  email: string
  createdAt: string
}

export interface TutorialSummary {
  slug: string
  title: string
  summary: string
  category: string
  stepCount: number
}

export interface TutorialStep {
  position: number
  title: string
  bodyMd: string
}

export interface TutorialDetail extends TutorialSummary {
  steps: TutorialStep[]
}
