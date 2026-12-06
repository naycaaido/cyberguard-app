// Satu pintu untuk semua request ke backend.
// Semua halaman memanggil: api('GET', '/reports?page=1')
// Path dan bentuk respons mengikuti docs/ROUTES.md.
import { PAKAI_MOCK } from './config'
import { mockRequest } from './mock'
import { ApiError } from './apiError'

let csrfToken = null
let csrfPromise = null

async function ambilCsrf() {
  if (csrfToken) return csrfToken
  if (!csrfPromise) {
    csrfPromise = (async () => {
      const res = await fetch('/api/csrf', { credentials: 'include' })
      const json = await res.json().catch(() => ({}))
      if (!res.ok) throw new ApiError(res.status, (typeof json.error === 'string' ? json.error : json.error?.message) || json.message || `HTTP ${res.status}`, json.error?.fields || json.fields)
      if (!json.data?.token) throw new ApiError(res.status, 'Respons CSRF tidak valid.')
      csrfToken = json.data.token
      return csrfToken
    })().finally(() => { csrfPromise = null })
  }
  return csrfPromise
}

async function requestAsli(method, path, body) {
  const headers = { 'Content-Type': 'application/json' }
  if (method !== 'GET') headers['X-CSRF-Token'] = await ambilCsrf()

  const res = await fetch('/api' + path, {
    method,
    headers,
    credentials: 'include', // kirim cookie sesi
    body: body ? JSON.stringify(body) : undefined,
  })
  const json = res.status === 204 ? {} : await res.json().catch(() => ({}))
  if (!res.ok) {
    const e = json.error || {}
    if (res.status === 403 || res.status === 401) csrfToken = null
    throw new ApiError(res.status, (typeof e === 'string' ? e : e.message) || json.message || `HTTP ${res.status}`, e.fields || json.fields)
  }
  if (/^\/scans\/[^/?]+(?:\/refresh)?(?:\?|$)/.test(path) && json.data?.expires_at && Date.parse(json.data.expires_at) <= Date.now()) {
    throw new ApiError(410, 'Hasil pemeriksaan sudah kedaluwarsa. Silakan periksa ulang.')
  }
  if (path === '/auth/login' || path === '/auth/logout') csrfToken = null
  return json
}

export function api(method, path, body) {
  return PAKAI_MOCK ? mockRequest(method, path, body) : requestAsli(method, path, body)
}
