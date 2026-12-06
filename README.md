# CyberGuard

Aplikasi web untuk **memeriksa dan melaporkan situs mencurigakan**. Pengunjung bisa memeriksa sebuah URL lewat VirusTotal, membaca laporan dari pengguna lain, dan (setelah login) mengirim laporannya sendiri. Admin meninjau laporan sebelum laporan tampil ke publik.

Dibuat untuk UTS mata kuliah Penerapan Teknologi Internet, Teknik Informatika UNIKOM.

| NIM | Nama | Kelas |
|---|---|---|
| 10124380 | Aido Nayaka | IF-10 |
| 10124389 | Adyarafa Almefty Priguna | IF-10 |

## Fitur dan kaitannya dengan soal

| Poin soal | Di aplikasi |
|---|---|
| 4. CRUD + MySQL | Laporan (user dan admin) dan kategori ancaman (admin), disimpan di MySQL |
| 5. Data awal | Seeder: admin, satu user biasa, 6 kategori, 5 situs contoh, 6 laporan |
| 7–8. Login admin | `admin` / `Admin1234*`, disimpan di tabel `users` dengan password ter-hash (bcrypt) |
| 9. Validasi form | Dicek di browser (`frontend/src/validasi.js`) dan dicek ulang di backend |
| 10. Identitas di footer | `frontend/src/config.js`, tampil di footer setiap halaman |
| 11. Landing page | Beranda: kotak cek URL, tabel ancaman per kategori, laporan terbaru |
| 12. Reporting (opsional) | Halaman statistik admin: jumlah laporan per status dan per kategori |
| 13. Multiuser (opsional) | Register dan login untuk role `user` dan `admin` |

## Teknologi

- **Frontend:** React + Vite (JavaScript), React Router, CSS buatan sendiri (`frontend/src/styles.css`)
- **Backend:** Go + Gin, REST API berformat JSON
- **Database:** MySQL 8 atau MariaDB 10.11
- **Layanan luar:** VirusTotal API v3 untuk pemeriksaan URL

## Struktur folder

```
backend/
  cmd/api/            program utama (server API)
  cmd/cleanup/        program untuk menghapus scan dan sesi yang kedaluwarsa
  internal/auth/      register, login, sesi, CSRF
  internal/community/ laporan, kategori, statistik
  internal/scans/     pemeriksaan URL lewat VirusTotal
  internal/router/    daftar route dan pembatas request (rate limit)
  internal/database/seeder/  data awal
  migrations/         pembuatan tabel
frontend/
  src/pages/          satu file per halaman
  src/api.js          fungsi untuk memanggil backend
  src/validasi.js     aturan validasi form
  src/config.js       identitas mahasiswa untuk footer
```

Setiap fitur di backend dibagi tiga lapis: **handler** (menerima request), **service** (aturan bisnis), dan **repository** (query SQL).

## Menjalankan di laptop

Yang perlu terpasang: Go (versi di `backend/go.mod`), Node.js, dan MySQL. Pemeriksaan URL membutuhkan koneksi internet dan API key VirusTotal (gratis, dari akun di virustotal.com).

**1. Buat database** (lewat MySQL Workbench, phpMyAdmin, atau `mysql -u root -p`):

```sql
CREATE DATABASE cyberguard CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

**2. Buat tabel dan isi data awal.** Jalankan dari folder utama repo, berurutan:

```bash
mysql -u root -p cyberguard < backend/migrations/001_initial_database.sql
mysql -u root -p cyberguard < backend/migrations/002_scan_cache.sql
mysql -u root -p cyberguard < backend/migrations/003_session_token_collation.sql
mysql -u root -p cyberguard < backend/internal/database/seeder/001_seeder.sql
```

**3. Buat file `.env` untuk backend:**

```bash
cp backend/.env.example backend/.env
```

Lalu buka `backend/.env` dan sesuaikan `DB_USER`, `DB_PASSWORD`, `DB_PORT`, dan `DB_NAME` dengan MySQL di laptop. Isi `VIRUSTOTAL_API_KEY` dengan API key milikmu. **File `.env` tidak boleh di-commit atau ikut dikumpulkan.**

**4. Jalankan backend:**

```bash
cd backend
go run ./cmd/api
```

Backend berjalan di http://localhost:8080. Cek http://localhost:8080/health; jawabannya harus `{"status":"ok"}`.

**5. Jalankan frontend** di terminal lain:

```bash
cd frontend
npm install
npm run dev
```

Buka http://localhost:5173. Vite meneruskan setiap request `/api` ke backend di port 8080.

## Akun demo dan data awal

| Username | Password | Role |
|---|---|---|
| admin | Admin1234* | admin |
| budi | Budi12345 | user |

Seeder juga mengisi 6 kategori ancaman, 5 situs contoh, dan 6 laporan (4 disetujui, 1 menunggu tinjauan, 1 ditolak). Semua situs contoh memakai domain `.example`, jadi fiktif. Seeder aman dijalankan ulang: data yang sudah ada tidak digandakan.

Akun dan data ini hanya untuk demo di laptop. Jangan dipakai di server publik.

## Dokumentasi lengkap

Penjelasan fitur, arsitektur, database, daftar endpoint API, keputusan kelompok, dan skenario pengujian ada di folder [`docs/`](docs/README.md).

## Keamanan

- Password disimpan sebagai hash **bcrypt**, tidak pernah dalam bentuk asli.
- Sesi login disimpan di tabel `sessions` dan berlaku 24 jam. Browser hanya menyimpan token acak di cookie `HttpOnly`.
- Setiap request yang mengubah data diperiksa token CSRF-nya.
- Role admin dibaca ulang dari database pada setiap request, bukan dari data yang dikirim browser.
- Batas request per alamat IP per menit: login/register 20, scan 10, perubahan laporan 30. Untuk seluruh server, scan dibatasi 2 per menit supaya kuota VirusTotal tidak habis.
- API key VirusTotal hanya ada di backend (`.env`), tidak pernah dikirim ke browser.

## Program tambahan dan tes

- `go run ./cmd/cleanup` (dari folder `backend`) menghapus hasil scan dan sesi yang sudah kedaluwarsa. Untuk server sungguhan, program ini dijadwalkan dengan cron tiap menit. Untuk demo di laptop tidak wajib.
- Tes backend: `go test ./...` dari folder `backend`. Tes yang memakai database baru jalan jika variabel `AUTH_TEST_DSN`, `COMMUNITY_TEST_DSN`, atau `SCAN_TEST_DSN` diisi dengan database **kosong khusus tes**, bukan database utama.
- Tes frontend: `npm test` lalu `npm run build` dari folder `frontend`.
