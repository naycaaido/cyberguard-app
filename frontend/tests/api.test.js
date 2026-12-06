import { test, after } from 'node:test'
import assert from 'node:assert/strict'
import { createServer } from 'vite'

const server = await createServer({ server: { middlewareMode: true }, appType: 'custom' })
after(() => server.close())
const { api } = await server.ssrLoadModule('/src/api.js')
const json = (value, status = 200) => new Response(JSON.stringify(value), { status, headers: { 'Content-Type': 'application/json' } })

test('real API is default and session rotation fetches fresh CSRF', async () => {
  const calls = []
  globalThis.fetch = async (url, options) => {
    calls.push([url, options])
    if (url === '/api/csrf') return json({ data: { token: `token${calls.length}` } })
    return json({ data: { role: 'user' } })
  }
  await api('POST', '/auth/login', { username: 'x', password: 'x' })
  await api('POST', '/reports', { title: 'x' })
  assert.deepEqual(calls.map(([url]) => url), ['/api/csrf', '/api/auth/login', '/api/csrf', '/api/reports'])
  assert.equal(calls[1][1].headers['X-CSRF-Token'], 'token1')
  assert.equal(calls[3][1].headers['X-CSRF-Token'], 'token3')
  assert.equal(calls[3][1].credentials, 'include')
  await api('POST', '/auth/logout')
})

test('CSRF endpoint errors preserve status and message without submitting mutation', async () => {
  const calls = []
  globalThis.fetch = async (url) => { calls.push(url); return json({ error: { message: 'CSRF unavailable' } }, 503) }
  await assert.rejects(api('POST', '/reports'), (err) => err.status === 503 && err.message === 'CSRF unavailable')
})

test('expired scan is rejected at read time even when server returns it', async () => {
  globalThis.fetch = async () => json({ data: { id: 'abc', expires_at: '2000-01-01T00:00:00Z' } })
  await assert.rejects(api('GET', '/scans/abc'), (err) => err.status === 410)
})

test('scan expiration schedules a visible expiry even with a long deadline', async () => {
  const { sisaMasaScan } = await server.ssrLoadModule('/src/scanExpiry.js')
  assert.equal(sisaMasaScan({ expires_at: '2026-01-02T00:00:00Z' }, Date.parse('2026-01-01T00:00:00Z')), 86400000)
  assert.equal(sisaMasaScan({ expires_at: '2026-01-01T00:00:00Z' }, Date.parse('2026-01-01T00:00:01Z')), 0)
  assert.equal(sisaMasaScan({}, Date.now()), null)
})

test('report payload converts select ID to JSON number and omits status for user', async () => {
  const { reportPayload } = await server.ssrLoadModule('/src/reportPayload.js')
  assert.deepEqual(reportPayload({ reported_url: 'https://example.com', title: 'title', description: 'description', category_id: '3', status: 'approved' }, false), { reported_url: 'https://example.com', title: 'title', description: 'description', category_id: 3 })
})

test('auth lookup does not hide server outages as anonymous users', async () => {
  const { loadUser } = await server.ssrLoadModule('/src/authState.js')
  await assert.rejects(loadUser(async () => { throw Object.assign(new Error('offline'), { status: 503 }) }), /offline/)
  assert.equal(await loadUser(async () => { throw Object.assign(new Error('unauthorized'), { status: 401 }) }), null)
})

test('API surfaces plain server errors', async () => {
  globalThis.fetch = async () => json({ error: 'database unavailable' }, 503)
  await assert.rejects(api('GET', '/reports'), (err) => err.status === 503 && err.message === 'database unavailable')
})

test('concurrent mutations share a single CSRF bootstrap', async () => {
  globalThis.fetch = async () => json({ error: 'unauthorized' }, 401)
  await assert.rejects(api('GET', '/auth/me'))
  const calls = []
  globalThis.fetch = async (url) => {
    calls.push(url)
    if (url === '/api/csrf') {
      await new Promise((resolve) => setTimeout(resolve, 10))
      return json({ data: { token: 'same-session' } })
    }
    return json({ data: {} })
  }
  await Promise.all([api('POST', '/reports'), api('POST', '/scans')])
  assert.equal(calls.filter((url) => url === '/api/csrf').length, 1)
})
