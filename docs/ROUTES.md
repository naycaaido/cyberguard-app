# Daftar Endpoint API

Semua path diawali `/api`. Data dikirim dan diterima dalam format JSON.

## Format jawaban

| Keadaan | Bentuk |
|---|---|
| Sukses | `{"data": ...}` |
| Daftar per halaman | `{"data": [...], "pagination": {"page": 1, "per_page": 10, "total": 4}}` |
| Gagal | `{"error": {"message": "Input tidak valid.", "fields": {"title": "Judul wajib 10–150 karakter."}}}` |

`fields` hanya muncul kalau ada field yang salah, supaya frontend bisa menampilkan pesan di bawah field yang bersangkutan.

## Kode status

| Kode | Arti |
|---|---|
| 200 / 201 | berhasil / data baru dibuat |
| 204 | berhasil, tanpa isi (logout) |
| 400 | data tidak bisa dibaca, atau username/password tidak memenuhi aturan saat register |
| 401 | belum login, atau username/password salah |
| 403 | bukan admin, atau token CSRF salah |
| 404 | data tidak ada, atau bukan milik user tersebut |
| 409 | username sudah dipakai, atau kategori masih dipakai laporan |
| 410 | hasil scan sudah kedaluwarsa |
| 422 | validasi gagal (laporan, kategori, URL scan) |
| 429 | terlalu banyak request; coba lagi setelah 60 detik |
| 502 / 503 | VirusTotal gagal / tidak tersedia |

## CSRF

Request POST, PATCH, dan DELETE wajib membawa header `X-CSRF-Token`. Token diambil dari `GET /api/csrf`. Tanpa token yang benar, backend menjawab `403`.

## Akun

| Method | Path | Akses | Kirim | Hasil |
|---|---|---|---|---|
| GET | /csrf | publik | — | `{token}` |
| POST | /auth/register | publik | `username`, `password` | 201; tidak langsung login |
| POST | /auth/login | publik | `username`, `password` | data user; cookie sesi dipasang |
| POST | /auth/logout | publik | — | 204; sesi dihapus |
| GET | /auth/me | login | — | `id`, `username`, `role` |

## Pemeriksaan URL

| Method | Path | Akses | Kirim | Hasil |
|---|---|---|---|---|
| POST | /scans | publik | `url` | 201 scan baru, atau 200 kalau diambil dari cache |
| GET | /scans/:id | publik | — | status, URL, hostname, hasil, waktu analisis, `expires_at`, jumlah laporan approved untuk hostname itu; 410 kalau kedaluwarsa |
| POST | /scans/:id/refresh | publik | — | menanyakan ulang VirusTotal untuk scan `pending` |

## Laporan dan kategori (publik dan user)

| Method | Path | Akses | Keterangan |
|---|---|---|---|
| GET | /categories | publik | semua kategori |
| GET | /reports?page= | publik | laporan `approved`, 10 per halaman |
| GET | /reports/:id | publik | detail laporan `approved`; selain itu 404 |
| GET | /websites/:domain/reports?page= | publik | laporan `approved` untuk satu hostname |
| POST | /reports | login | kirim `reported_url`, `title`, `category_id`, `description`; status `pending` |
| GET | /me/reports | login | semua laporan milik sendiri, semua status |
| GET | /me/reports/:id | pemilik | 404 kalau bukan miliknya |
| PATCH | /me/reports/:id | pemilik | field sama seperti POST; status kembali `pending` |
| DELETE | /me/reports/:id | pemilik | hapus laporan sendiri |

## Admin

Semua endpoint di bawah ini menjawab `401` kalau belum login dan `403` kalau yang login bukan admin.

| Method | Path | Keterangan |
|---|---|---|
| GET | /admin/reports?status=&page= | semua laporan, bisa disaring per status, 10 per halaman |
| POST | /admin/reports | sama seperti POST /reports, ditambah `status` opsional (`approved`/`rejected`) |
| GET | /admin/reports/:id | detail laporan apa pun |
| PATCH | /admin/reports/:id | ubah isi laporan; status tidak berubah |
| DELETE | /admin/reports/:id | hapus laporan |
| POST | /admin/reports/:id/approve | status `approved`, `published_at` diisi |
| POST | /admin/reports/:id/reject | status `rejected`, `published_at` dikosongkan |
| POST | /admin/categories | kirim `name`, `description` |
| PATCH | /admin/categories/:id | ubah kategori |
| DELETE | /admin/categories/:id | 409 kalau masih dipakai laporan |
| GET | /admin/stats | total laporan, total user, jumlah per status, jumlah per kategori |

## Lain-lain

`GET /health` (tanpa `/api`) menjawab `{"status":"ok"}` kalau backend bisa terhubung ke database.
