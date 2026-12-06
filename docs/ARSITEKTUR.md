# Arsitektur

```
Browser (React)  ──HTTP + JSON──▶  Backend Go (Gin)  ──SQL──▶  MySQL
   port 5173          /api/...        port 8080
                                          │
                                          └──HTTPS──▶  VirusTotal API v3
```

- **Frontend** (folder `frontend/`): React + Vite. Semua halaman ada di `src/pages/`, dan semua panggilan ke backend lewat satu fungsi `api()` di `src/api.js`. Saat development, Vite meneruskan request `/api` ke port 8080, jadi browser hanya melihat satu alamat.
- **Backend** (folder `backend/`): Go + Gin. Backend adalah satu-satunya bagian yang menyentuh database dan VirusTotal.
- **Database**: MySQL/MariaDB. Semua waktu disimpan dalam UTC; frontend mengubahnya ke jam lokal saat ditampilkan.

## Susunan backend

Backend dibagi **per fitur**. Setiap fitur punya tiga lapis:

| Lapis | File | Tugas |
|---|---|---|
| handler | `handler.go` | Membaca request (JSON, parameter URL), memanggil service, menulis jawaban JSON |
| service | `service.go` | Aturan bisnis: validasi, status laporan, siapa boleh apa |
| repository | `repository.go` | Query SQL ke MySQL |

| Folder | Fitur |
|---|---|
| `internal/auth` | register, login, logout, sesi, CSRF, pengecekan role |
| `internal/community` | laporan, kategori, statistik |
| `internal/scans` | pemeriksaan URL, cache, klien VirusTotal |
| `internal/router` | menggabungkan semua route dan memasang rate limit |
| `internal/response` | format JSON yang sama untuk semua jawaban |
| `internal/config` | membaca `.env` dan menyusun alamat koneksi database |
| `cmd/api` | program server |
| `cmd/cleanup` | program untuk menghapus scan dan sesi yang kedaluwarsa |

## Alur satu request: user mengirim laporan

1. User mengisi form di `FormLaporan.jsx`. `validasiLaporan()` mengecek isinya; kalau ada yang salah, pesan langsung tampil dan request tidak dikirim.
2. `api('POST', '/reports', data)` mengirim JSON beserta header `X-CSRF-Token`. Browser otomatis ikut mengirim cookie `session_id`.
3. Di backend, request melewati middleware secara berurutan:
   1. **rate limit**: maksimal 30 perubahan laporan per menit per IP;
   2. **sesi**: token di cookie dicari di tabel `sessions`;
   3. **CSRF**: token di header dibandingkan dengan token di sesi;
   4. **RequireUser**: user harus login, dan datanya dibaca ulang dari tabel `users`.
4. `handler.createReport` membaca JSON lalu memanggil `Service.CreateReport`.
5. Service memvalidasi ulang semua field, memastikan kategori ada, dan menetapkan status `pending`.
6. Repository, dalam satu transaksi, mencari atau membuat baris `websites` untuk hostname itu, lalu `INSERT INTO reports`.
7. Backend menjawab `200` dengan data laporan, dan frontend pindah ke halaman Laporan Saya.

Fitur lain mengikuti pola yang sama.

## Login dan sesi

- Password disimpan sebagai hash **bcrypt** di kolom `users.password`.
- Saat login berhasil, backend membuat token acak 43 karakter, menyimpannya di tabel `sessions` bersama data sesi, dan mengirimnya ke browser sebagai cookie `session_id` (`HttpOnly`, `SameSite=Lax`). Sesi berlaku 24 jam.
- Token sesi diganti setiap kali login, sehingga token lama yang mungkin sudah diketahui orang lain tidak bisa dipakai (mencegah *session fixation*).
- Kalau username tidak ada, backend tetap menjalankan pengecekan bcrypt terhadap hash palsu. Dengan begitu, lama waktu jawaban tidak membocorkan username mana yang terdaftar.
- Logout menghapus baris sesi dan cookie-nya.

## CSRF

Setiap request selain GET/HEAD/OPTIONS wajib membawa header `X-CSRF-Token` yang sama dengan token yang tersimpan di sesi. Frontend mengambil token ini dari `GET /api/csrf` sekali, lalu memakainya untuk request berikutnya. Situs lain tidak bisa membaca token ini, jadi tidak bisa memalsukan request atas nama user yang sedang login.

## Pemeriksaan URL dan VirusTotal

1. `POST /api/scans` memvalidasi URL dan mengambil hostname-nya.
2. Backend mencari scan `completed` untuk URL yang persis sama yang belum kedaluwarsa. Kalau ada, hasil itu dipakai (`dari_cache: true`).
3. Kalau tidak ada, backend memanggil VirusTotal `GET /urls/{id}`, dengan id = URL yang di-encode base64url.
   - Kalau ditemukan, hasilnya langsung disimpan sebagai `completed`.
   - Kalau VirusTotal menjawab 404, backend mengirim `POST /urls` untuk memulai analisis dan menyimpan scan sebagai `pending` beserta id analisisnya.
4. `POST /api/scans/:id/refresh` menanyakan `GET /analyses/{id}`. Kalau analisis sudah selesai, scan diubah menjadi `completed`.
5. Setiap scan diberi ID publik acak (32 byte, base64url), sehingga hasil scan orang lain tidak bisa ditebak dari nomor urut.
6. Masa berlaku 24 jam dihitung dari saat scan dibuat, lalu diatur ulang saat scan menjadi `completed`. Scan yang sudah lewat masa berlakunya dijawab `410`, walaupun barisnya belum dihapus.

API key VirusTotal hanya dibaca backend dari `.env`. Kalau key kosong, VirusTotal menjawab gagal dan backend meneruskannya sebagai `502`.

## Rate limit

Dipasang di `internal/router/ratelimit.go`, dihitung per alamat IP per menit:

| Request | Batas |
|---|---|
| login, register | 20 |
| `POST /scans`, `POST /scans/:id/refresh` | 10 per IP, dan 2 untuk seluruh server |
| membuat, mengubah, menghapus, dan memoderasi laporan | 30 |

Kalau batas terlampaui, backend menjawab `429` dengan header `Retry-After: 60`. Batas 2 per menit untuk seluruh server menjaga kuota VirusTotal versi gratis (sekitar 4 request per menit). Penghitungnya disimpan di memori program, jadi akan kembali ke nol kalau backend di-restart.

## Pembersihan data

`go run ./cmd/cleanup` menghapus scan yang `expires_at`-nya sudah lewat dan sesi yang `expiry`-nya sudah lewat. Di server sungguhan, program ini dijadwalkan dengan cron tiap menit. Kalau tidak dijalankan, data lama hanya menumpuk, tetapi tetap tidak bisa dibaca karena backend selalu mengecek waktu kedaluwarsa.
