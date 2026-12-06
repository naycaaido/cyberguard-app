// BACKEND TIRUAN (MOCK) — dipakai kalau PAKAI_MOCK = true di config.js.
// Meniru endpoint di docs/ROUTES.md dan menyimpan data di localStorage browser.
// Password disimpan apa adanya HANYA di mock ini; backend asli wajib meng-hash password.
// Untuk mengulang data dari awal: hapus localStorage atau klik "Reset data demo" di footer.
import { ApiError } from './apiError'
import { cekUrl, ambilHostname, validasiLaporan, validasiRegister, validasiKategori } from './validasi'

const KUNCI = 'cyberguard-mock-v1'
const SEHARI = 24 * 60 * 60 * 1000
const PER_HALAMAN = 10

function sekarang() {
  return new Date().toISOString()
}

function dataAwal() {
  const jamLalu = (n) => new Date(Date.now() - n * 3600 * 1000).toISOString()
  const kategori = ['Phishing', 'Malware', 'Online Scam', 'Fake Online Store', 'Impersonation', 'Other']
  const laporan = [
    [2, 1, 'https://login-bank-palsu.example/verifikasi', 'Halaman login bank palsu minta OTP', 'Saya menerima SMS berisi tautan ini. Halamannya mirip situs bank dan meminta nomor kartu serta kode OTP.', 'approved'],
    [2, 4, 'https://toko-murah-banget.example/promo', 'Toko online harga tidak wajar', 'Produk elektronik dijual 80% lebih murah, pembayaran hanya via transfer ke rekening pribadi, dan barang tidak pernah dikirim.', 'approved'],
    [1, 3, 'https://hadiah-undian.example/klaim', 'Undian berhadiah palsu via WhatsApp', 'Pesan berantai mengatakan saya menang undian, lalu diminta membayar biaya administrasi sebelum hadiah dikirim.', 'approved'],
    [2, 2, 'https://download-gratis.example/aplikasi.apk', 'File APK mencurigakan', 'Situs menawarkan aplikasi undangan pernikahan berbentuk APK yang meminta izin membaca SMS.', 'pending'],
    [2, 5, 'https://www.cs-resmi-palsu.example/bantuan', 'Akun CS palsu mengatasnamakan e-wallet', 'Situs mengaku layanan pelanggan resmi dan meminta PIN untuk membuka blokir akun.', 'rejected'],
  ]
  return {
    nextId: { users: 3, categories: 7, reports: 6 },
    users: [
      { id: 1, username: 'admin', password: 'Admin1234*', role: 'admin' },
      { id: 2, username: 'budi', password: 'Budi12345', role: 'user' },
    ],
    categories: kategori.map((name, i) => ({ id: i + 1, name, description: null })),
    reports: laporan.map(([user_id, category_id, url, title, description, status], i) => ({
      id: i + 1,
      user_id,
      category_id,
      reported_url: url,
      domain: ambilHostname(url),
      title,
      description,
      status,
      published_at: status === 'approved' ? jamLalu(i + 1) : null,
      created_at: jamLalu(i + 2),
      updated_at: jamLalu(i + 2),
    })),
    scans: [],
    sesiUserId: null,
  }
}

function muat() {
  const teks = localStorage.getItem(KUNCI)
  return teks ? JSON.parse(teks) : dataAwal()
}

function simpan(db) {
  localStorage.setItem(KUNCI, JSON.stringify(db))
}

export function resetMock() {
  localStorage.removeItem(KUNCI)
}

// ---------- helper ----------

function gagal(status, message, fields) {
  throw new ApiError(status, message, fields)
}

function wajibLogin(db) {
  const user = db.users.find((u) => u.id === db.sesiUserId)
  if (!user) gagal(401, 'Silakan login terlebih dahulu.')
  return user
}

function wajibAdmin(db) {
  const user = wajibLogin(db)
  if (user.role !== 'admin') gagal(403, 'Hanya admin yang boleh mengakses.')
  return user
}

// Gabungkan nama kategori dan username agar mudah ditampilkan.
function lengkapi(db, r) {
  const kategori = db.categories.find((c) => c.id === r.category_id)
  const user = db.users.find((u) => u.id === r.user_id)
  return { ...r, category_name: kategori?.name ?? '-', username: user?.username ?? '-' }
}

function halaman(list, query) {
  const page = Math.max(1, Number(query.get('page')) || 1)
  const data = list.slice((page - 1) * PER_HALAMAN, page * PER_HALAMAN)
  return { data, pagination: { page, per_page: PER_HALAMAN, total: list.length } }
}

function terbaruDulu(a, b) {
  return (b.published_at || b.created_at).localeCompare(a.published_at || a.created_at)
}

function cariLaporan(db, id) {
  const r = db.reports.find((x) => x.id === Number(id))
  if (!r) gagal(404, 'Laporan tidak ditemukan.')
  return r
}

function ambilIsiLaporan(body) {
  const err = validasiLaporan(body)
  if (Object.keys(err).length) gagal(422, 'Input tidak valid.', err)
  return {
    reported_url: body.reported_url.trim(),
    domain: ambilHostname(body.reported_url),
    title: body.title.trim(),
    category_id: Number(body.category_id),
    description: body.description.trim(),
  }
}

// ---------- scan tiruan ----------

function hashSederhana(teks) {
  let h = 0
  for (const ch of teks) h = (h * 31 + ch.charCodeAt(0)) >>> 0
  return h
}

// Hasil "VirusTotal" palsu: URL yang mengandung kata mencurigakan dianggap berbahaya.
function hasilPalsu(url) {
  const curiga = /(login|verif|hadiah|undian|promo|apk|palsu|scam|phish)/i.test(url)
  const h = hashSederhana(url)
  return curiga
    ? { malicious: 5 + (h % 8), suspicious: 1 + (h % 3), harmless: 55, undetected: 25 }
    : { malicious: 0, suspicious: 0, harmless: 65 + (h % 10), undetected: 20 }
}

function batasKedaluwarsa(scan) {
  const dasar = scan.status === 'completed' ? scan.completed_at : scan.scanned_at
  return new Date(new Date(dasar).getTime() + SEHARI)
}

function masihBerlaku(scan) {
  return new Date() < batasKedaluwarsa(scan)
}

function bentukScan(db, scan) {
  const laporan = db.reports.filter((r) => r.domain === scan.hostname && r.status === 'approved')
  return { ...scan, expires_at: batasKedaluwarsa(scan).toISOString(), jumlah_laporan_hostname: laporan.length }
}

function selesaikan(scan) {
  scan.status = 'completed'
  scan.result = hasilPalsu(scan.url)
  scan.completed_at = sekarang()
  scan.external_analyzed_at = sekarang()
}

// ---------- router ----------

export async function mockRequest(method, pathLengkap, body = {}) {
  await new Promise((r) => setTimeout(r, 300)) // pura-pura ada jeda jaringan
  const db = muat()
  const [path, qs] = pathLengkap.split('?')
  const query = new URLSearchParams(qs)
  const cocok = (pola) => {
    const m = path.match(new RegExp('^' + pola + '$'))
    return m ? m.slice(1) : null
  }
  let m
  let hasil

  // --- Auth ---
  if (method === 'GET' && path === '/auth/me') {
    const user = db.users.find((u) => u.id === db.sesiUserId)
    hasil = { data: user ? { id: user.id, username: user.username, role: user.role } : null }
  } else if (method === 'POST' && path === '/auth/login') {
    const user = db.users.find((u) => u.username === body.username && u.password === body.password)
    if (!user) gagal(401, 'Username atau password salah.')
    db.sesiUserId = user.id
    hasil = { data: { id: user.id, username: user.username, role: user.role } }
  } else if (method === 'POST' && path === '/auth/register') {
    const err = validasiRegister(body)
    if (db.users.some((u) => u.username.toLowerCase() === (body.username || '').toLowerCase())) {
      err.username = 'Username sudah dipakai.'
    }
    if (Object.keys(err).length) gagal(422, 'Input tidak valid.', err)
    // role selalu 'user'; role dari client diabaikan
    const user = { id: db.nextId.users++, username: body.username, password: body.password, role: 'user' }
    db.users.push(user)
    hasil = { data: { id: user.id, username: user.username } }
  } else if (method === 'POST' && path === '/auth/logout') {
    db.sesiUserId = null
    hasil = { data: null }

    // --- Kategori ---
  } else if (method === 'GET' && path === '/categories') {
    hasil = { data: db.categories }
  } else if (method === 'POST' && path === '/admin/categories') {
    wajibAdmin(db)
    const err = validasiKategori(body)
    if (db.categories.some((c) => c.name.toLowerCase() === (body.name || '').trim().toLowerCase())) {
      err.name = 'Nama kategori sudah ada.'
    }
    if (Object.keys(err).length) gagal(422, 'Input tidak valid.', err)
    const c = { id: db.nextId.categories++, name: body.name.trim(), description: body.description?.trim() || null }
    db.categories.push(c)
    hasil = { data: c }
  } else if ((m = cocok('/admin/categories/(\\d+)'))) {
    wajibAdmin(db)
    const c = db.categories.find((x) => x.id === Number(m[0]))
    if (!c) gagal(404, 'Kategori tidak ditemukan.')
    if (method === 'PATCH') {
      const err = validasiKategori(body)
      if (db.categories.some((x) => x.id !== c.id && x.name.toLowerCase() === (body.name || '').trim().toLowerCase())) {
        err.name = 'Nama kategori sudah ada.'
      }
      if (Object.keys(err).length) gagal(422, 'Input tidak valid.', err)
      c.name = body.name.trim()
      c.description = body.description?.trim() || null
      hasil = { data: c }
    } else if (method === 'DELETE') {
      if (db.reports.some((r) => r.category_id === c.id)) {
        gagal(409, 'Kategori masih dipakai laporan, tidak bisa dihapus.')
      }
      db.categories = db.categories.filter((x) => x.id !== c.id)
      hasil = { data: null }
    }

    // --- Laporan publik ---
  } else if (method === 'GET' && path === '/reports') {
    const list = db.reports.filter((r) => r.status === 'approved').sort(terbaruDulu).map((r) => lengkapi(db, r))
    hasil = halaman(list, query)
  } else if (method === 'GET' && (m = cocok('/reports/(\\d+)'))) {
    const r = db.reports.find((x) => x.id === Number(m[0]) && x.status === 'approved')
    if (!r) gagal(404, 'Laporan tidak ditemukan.') // laporan privat juga 404
    hasil = { data: lengkapi(db, r) }
  } else if (method === 'GET' && (m = cocok('/websites/([^/]+)/reports'))) {
    const domain = decodeURIComponent(m[0]).toLowerCase()
    const list = db.reports
      .filter((r) => r.domain === domain && r.status === 'approved')
      .sort(terbaruDulu)
      .map((r) => lengkapi(db, r))
    hasil = halaman(list, query)

    // --- Laporan milik user ---
  } else if (method === 'POST' && path === '/reports') {
    const user = wajibLogin(db)
    const isi = ambilIsiLaporan(body)
    if (!db.categories.some((c) => c.id === isi.category_id)) gagal(422, 'Input tidak valid.', { category_id: 'Kategori tidak ada.' })
    // status & pemilik ditentukan server, bukan dari client
    const r = { id: db.nextId.reports++, user_id: user.id, ...isi, status: 'pending', published_at: null, created_at: sekarang(), updated_at: sekarang() }
    db.reports.push(r)
    hasil = { data: lengkapi(db, r) }
  } else if (method === 'GET' && path === '/me/reports') {
    const user = wajibLogin(db)
    const list = db.reports.filter((r) => r.user_id === user.id).sort((a, b) => b.created_at.localeCompare(a.created_at))
    hasil = { data: list.map((r) => lengkapi(db, r)) }
  } else if ((m = cocok('/me/reports/(\\d+)'))) {
    const user = wajibLogin(db)
    const r = db.reports.find((x) => x.id === Number(m[0]) && x.user_id === user.id)
    if (!r) gagal(404, 'Laporan tidak ditemukan.') // milik orang lain juga 404
    if (method === 'GET') {
      hasil = { data: lengkapi(db, r) }
    } else if (method === 'PATCH') {
      Object.assign(r, ambilIsiLaporan(body), { status: 'pending', published_at: null, updated_at: sekarang() })
      hasil = { data: lengkapi(db, r) }
    } else if (method === 'DELETE') {
      db.reports = db.reports.filter((x) => x.id !== r.id)
      hasil = { data: null }
    }

    // --- Admin laporan ---
  } else if (method === 'GET' && path === '/admin/reports') {
    wajibAdmin(db)
    const status = query.get('status')
    const list = db.reports
      .filter((r) => !status || r.status === status)
      .sort((a, b) => b.created_at.localeCompare(a.created_at))
      .map((r) => lengkapi(db, r))
    hasil = halaman(list, query)
  } else if (method === 'POST' && path === '/admin/reports') {
    const admin = wajibAdmin(db)
    const isi = ambilIsiLaporan(body)
    const status = ['pending', 'approved', 'rejected'].includes(body.status) ? body.status : 'pending'
    const r = { id: db.nextId.reports++, user_id: admin.id, ...isi, status, published_at: status === 'approved' ? sekarang() : null, created_at: sekarang(), updated_at: sekarang() }
    db.reports.push(r)
    hasil = { data: lengkapi(db, r) }
  } else if ((m = cocok('/admin/reports/(\\d+)/(approve|reject)'))) {
    wajibAdmin(db)
    const r = cariLaporan(db, m[0])
    r.status = m[1] === 'approve' ? 'approved' : 'rejected'
    r.published_at = m[1] === 'approve' ? sekarang() : null
    hasil = { data: lengkapi(db, r) }
  } else if ((m = cocok('/admin/reports/(\\d+)'))) {
    wajibAdmin(db)
    const r = cariLaporan(db, m[0])
    if (method === 'GET') {
      hasil = { data: lengkapi(db, r) }
    } else if (method === 'PATCH') {
      // Sama seperti backend: admin mengedit laporan tanpa mengubah status.
      Object.assign(r, ambilIsiLaporan(body), { updated_at: sekarang() })
      hasil = { data: lengkapi(db, r) }
    } else if (method === 'DELETE') {
      db.reports = db.reports.filter((x) => x.id !== r.id)
      hasil = { data: null }
    }
  } else if (method === 'GET' && path === '/admin/stats') {
    wajibAdmin(db)
    const per_status = { pending: 0, approved: 0, rejected: 0 }
    db.reports.forEach((r) => per_status[r.status]++)
    const per_kategori = db.categories.map((c) => ({ name: c.name, total: db.reports.filter((r) => r.category_id === c.id).length }))
    hasil = { data: { total: db.reports.length, per_status, per_kategori, total_user: db.users.length } }

    // --- Scan ---
  } else if (method === 'POST' && path === '/scans') {
    const err = cekUrl(body.url)
    if (err) gagal(422, 'Input tidak valid.', { url: err })
    const url = body.url.trim()
    // Cache: scan completed untuk URL yang sama persis dan belum lewat 24 jam.
    const cache = db.scans.find((s) => s.url === url && s.status === 'completed' && masihBerlaku(s))
    if (cache) {
      hasil = { data: { ...bentukScan(db, cache), dari_cache: true } }
    } else {
      const scan = {
        id: Math.random().toString(36).slice(2, 12), // ID sulit ditebak
        url,
        hostname: ambilHostname(url),
        status: 'pending',
        result: null,
        scanned_at: sekarang(),
        completed_at: null,
        external_analyzed_at: null,
      }
      // Pura-pura: sebagian URL sudah dikenal VirusTotal (langsung selesai), sisanya pending.
      if (hashSederhana(url) % 2 === 0) selesaikan(scan)
      db.scans.push(scan)
      hasil = { data: bentukScan(db, scan) }
    }
  } else if ((m = cocok('/scans/([a-z0-9]+)(/refresh)?'))) {
    const scan = db.scans.find((s) => s.id === m[0])
    if (!scan) gagal(404, 'Hasil pemeriksaan tidak ditemukan.')
    if (!masihBerlaku(scan)) gagal(410, 'Hasil pemeriksaan sudah kedaluwarsa (lebih dari 24 jam). Silakan periksa ulang.')
    if (method === 'POST' && m[1]) {
      // Refresh: backend menanyakan status analisis ke VirusTotal.
      // Di mock, analisis dianggap selesai pada refresh pertama.
      if (scan.status === 'pending') selesaikan(scan)
    }
    hasil = { data: bentukScan(db, scan) }
  }

  if (!hasil) gagal(404, `Endpoint ${method} ${path} tidak ada di mock.`)
  simpan(db)
  return JSON.parse(JSON.stringify(hasil))
}
