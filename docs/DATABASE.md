# Database

MySQL 8 / MariaDB 10.11, charset `utf8mb4`. Tabel dibuat oleh tiga file di `backend/migrations/`, lalu data awal diisi oleh `backend/internal/database/seeder/001_seeder.sql`. Semua waktu disimpan dalam UTC.

## Relasi

```
users ─────────< reports >───────── threat_categories
                   │
websites ──────────┘
    │
    └──────────< scans

sessions  (berdiri sendiri; data user disimpan di dalam kolom data)
```

`<` berarti "banyak". Contoh: satu user punya banyak laporan, satu website punya banyak laporan dan banyak scan.

## users

| Kolom | Tipe | Keterangan |
|---|---|---|
| id | INT, PK, auto increment | |
| username | VARCHAR(50), UNIQUE | |
| password | VARCHAR(255) | hash bcrypt, bukan password asli |
| role | ENUM('user','admin') | default `user` |
| created_at, updated_at | TIMESTAMP | diisi otomatis oleh MySQL |

## websites

Satu baris untuk setiap hostname yang pernah dilaporkan atau diperiksa.

| Kolom | Tipe | Keterangan |
|---|---|---|
| id | INT, PK | |
| domain | VARCHAR(255), UNIQUE | hostname lengkap huruf kecil, termasuk `www.` kalau ada; tanpa path |
| created_at, updated_at | TIMESTAMP | |

Baris website dibuat otomatis saat laporan atau scan pertama untuk hostname itu disimpan.

## threat_categories

| Kolom | Tipe | Keterangan |
|---|---|---|
| id | INT, PK | |
| name | VARCHAR(100), UNIQUE | |
| description | TEXT, boleh NULL | |
| created_at, updated_at | TIMESTAMP | |

## reports

| Kolom | Tipe | Keterangan |
|---|---|---|
| id | INT, PK | |
| user_id | INT, FK → users | pembuat laporan; `ON DELETE CASCADE` |
| website_id | INT, FK → websites | `ON DELETE RESTRICT` |
| category_id | INT, FK → threat_categories | `ON DELETE RESTRICT`: kategori yang dipakai tidak bisa dihapus |
| reported_url | TEXT | URL lengkap yang dilaporkan |
| title | VARCHAR(150) | |
| description | TEXT | |
| status | ENUM('pending','approved','rejected') | default `pending` |
| published_at | TIMESTAMP, boleh NULL | diisi saat disetujui, dikosongkan saat ditolak atau diubah user |
| created_at, updated_at | TIMESTAMP | |

Indeks: `(status, published_at)` untuk daftar laporan publik, `(user_id, created_at)` untuk halaman Laporan Saya.

## scans

Data sementara. Setiap baris berlaku 24 jam, setelah itu dihapus oleh program cleanup.

| Kolom | Tipe | Keterangan |
|---|---|---|
| id | INT, PK | nomor internal, tidak pernah dikirim ke browser |
| public_id | CHAR(43), UNIQUE | ID acak yang dipakai di URL `/scan/:id` |
| user_id | INT, boleh NULL, FK → users | tidak diisi; scan bisa dilakukan tanpa login |
| website_id | INT, FK → websites | |
| url | TEXT | URL yang diperiksa |
| external_analysis_id | VARCHAR(255), boleh NULL | id analisis di VirusTotal, untuk scan `pending` |
| status | ENUM('pending','completed','failed') | aplikasi hanya memakai `pending` dan `completed` |
| result | JSON, boleh NULL | jumlah `malicious`, `suspicious`, `harmless`, `undetected` |
| scanned_at | TIMESTAMP | waktu scan dibuat |
| completed_at | TIMESTAMP, boleh NULL | waktu hasil diterima |
| external_analyzed_at | TIMESTAMP, boleh NULL | waktu VirusTotal menganalisis URL itu |
| expires_at | TIMESTAMP, boleh NULL | batas berlaku hasil |

Kolom `public_id`, `external_analyzed_at`, dan `expires_at` ditambahkan oleh migrasi `002_scan_cache.sql`.

## sessions

| Kolom | Tipe | Keterangan |
|---|---|---|
| token | CHAR(43), PK | token acak di cookie `session_id`; collation `ascii_bin` supaya huruf besar dan kecil dibedakan (migrasi `003`) |
| data | BLOB | isi sesi: id user (kalau sudah login) dan token CSRF |
| expiry | TIMESTAMP(6) | batas berlaku, 24 jam |

Sesi juga dibuat untuk pengunjung yang belum login, karena token CSRF harus disimpan di sesi.

## Data awal (seeder)

| Tabel | Isi |
|---|---|
| users | `admin` (role admin) dan `budi` (role user) |
| threat_categories | Phishing, Malware, Online Scam, Fake Online Store, Impersonation, Other |
| websites | 5 situs fiktif berakhiran `.example` |
| reports | 6 laporan: 4 `approved`, 1 `pending`, 1 `rejected` |

Seeder aman dijalankan ulang; data yang sudah ada tidak digandakan.
