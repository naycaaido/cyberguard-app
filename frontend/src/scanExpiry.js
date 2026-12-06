// Server expiry is authoritative; never persist scan results in browser storage.
export function sisaMasaScan(scan, now = Date.now()) {
  const expiry = Date.parse(scan?.expires_at)
  return Number.isFinite(expiry) ? Math.max(0, expiry - now) : null
}
