// Aturan validasi form.
// Dipakai di form (agar error langsung tampil) dan di mock backend.
// Backend Go juga memvalidasi ulang; validasi di browser hanya untuk kenyamanan.

const PARAM_SENSITIF = ['token', 'key', 'apikey', 'password', 'pass', 'session', 'auth', 'code']
const PANJANG_URL_MAKS = 2048

// Mengembalikan pesan error (string) atau null kalau valid.
export function cekUrl(teks) {
  const nilai = (teks || '').trim()
  if (!nilai) return 'URL wajib diisi.'
  if (nilai.length > PANJANG_URL_MAKS) return `URL maksimal ${PANJANG_URL_MAKS} karakter.`

  let url
  try {
    url = new URL(nilai)
  } catch {
    return 'Format URL tidak valid. Contoh: https://contoh.com/halaman'
  }
  if (url.protocol !== 'http:' && url.protocol !== 'https:') return 'URL harus diawali http:// atau https://'
  if (!url.hostname) return 'URL harus memiliki hostname.'
  if (url.username || url.password) return 'URL tidak boleh berisi username/password (user:pass@host).'

  for (const nama of url.searchParams.keys()) {
    if (PARAM_SENSITIF.includes(nama.toLowerCase())) {
      return `URL berisi parameter sensitif "${nama}". Hapus parameter tersebut sebelum memeriksa.`
    }
  }
  return null
}

// Hostname lengkap huruf kecil, termasuk "www." (tidak dibuang).
export function ambilHostname(teks) {
  return new URL(teks.trim()).hostname.toLowerCase()
}

export function validasiLaporan(data) {
  const err = {}
  const urlErr = cekUrl(data.reported_url)
  if (urlErr) err.reported_url = urlErr

  const judul = (data.title || '').trim()
  if (judul.length < 10 || judul.length > 150) err.title = 'Judul wajib 10–150 karakter.'

  if (!data.category_id) err.category_id = 'Kategori wajib dipilih.'

  const desk = (data.description || '').trim()
  if (desk.length < 20 || desk.length > 2000) err.description = 'Deskripsi wajib 20–2000 karakter.'
  return err
}

// Aturan register.
export function validasiRegister(data) {
  const err = {}
  if (!/^[a-zA-Z0-9_]{3,50}$/.test(data.username || '')) {
    err.username = 'Username 3–50 karakter, hanya huruf, angka, dan garis bawah.'
  }
  if ((data.password || '').length < 8) err.password = 'Password minimal 8 karakter.'
  if (data.password !== data.konfirmasi) err.konfirmasi = 'Konfirmasi password tidak sama.'
  return err
}

// Aturan kategori (kolom name maksimal 100 karakter, lihat docs/DATABASE.md).
export function validasiKategori(data) {
  const err = {}
  const nama = (data.name || '').trim()
  if (nama.length < 3 || nama.length > 100) err.name = 'Nama kategori wajib 3–100 karakter.'
  if ((data.description || '').length > 500) err.description = 'Deskripsi maksimal 500 karakter.'
  return err
}
