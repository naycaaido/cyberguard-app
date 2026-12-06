# Pengujian

## Tes otomatis

| Perintah | Dari folder | Isi |
|---|---|---|
| `go test ./...` | `backend` | 12 tes: konfigurasi, rate limit, router, auth, laporan/kategori, scan |
| `npm test` | `frontend` | 8 tes untuk fungsi `api()` |
| `npm run build` | `frontend` | memastikan frontend bisa dibuat versi produksinya |

Tiga tes integrasi backend (auth, community, scans) memakai database sungguhan. Tes ini hanya berjalan kalau variabel `AUTH_TEST_DSN`, `COMMUNITY_TEST_DSN`, atau `SCAN_TEST_DSN` diisi dengan alamat database **kosong khusus tes**. Kalau tidak diisi, tes itu dilewati.

Hasil terakhir (6 Desember 2026, tanpa database tes): semua tes backend lulus, dan 8 dari 8 tes frontend lulus.

## Skenario uji manual

Jalankan dengan database yang baru diisi seeder. Kolom "Hasil" diisi saat pengujian.

### A. Landing page dan identitas

| No | Langkah | Yang diharapkan | Hasil |
|---|---|---|---|
| A1 | Buka http://localhost:5173 | Beranda tampil: kotak cek URL, tabel ancaman, laporan terbaru | |
| A2 | Lihat footer | NIM, nama, dan kelas kedua anggota tampil | |

### B. Akun

| No | Langkah | Yang diharapkan | Hasil |
|---|---|---|---|
| B1 | Login `admin` / `Admin1234*` | Masuk; menu admin muncul | |
| B2 | Login dengan password salah | Pesan "Username atau password salah." | |
| B3 | Register dengan username `ab` | Pesan validasi username, form tidak terkirim | |
| B4 | Register dengan password 7 karakter | Pesan validasi password | |
| B5 | Register dengan konfirmasi password berbeda | Pesan konfirmasi tidak sama | |
| B6 | Register dengan username `budi` | Pesan "Username sudah digunakan." | |
| B7 | Register akun baru yang valid, lalu login | Berhasil, role `user`, tidak ada menu admin | |
| B8 | Logout | Kembali sebagai pengunjung | |

### C. Laporan (sebagai user `budi` / `Budi12345`)

| No | Langkah | Yang diharapkan | Hasil |
|---|---|---|---|
| C1 | Saat belum login, buka `/saya/laporan/baru` | Diarahkan ke halaman login | |
| C2 | Kirim laporan dengan judul 5 karakter | Pesan "Judul wajib 10–150 karakter." | |
| C3 | Kirim laporan dengan URL `ftp://contoh.com` | Pesan URL harus diawali http/https | |
| C4 | Kirim laporan dengan URL berisi `?token=abc` | Pesan parameter sensitif | |
| C5 | Kirim laporan yang valid | Muncul di Laporan Saya dengan status `pending`; tidak muncul di daftar publik | |
| C6 | Ubah laporan yang sudah disetujui | Status kembali `pending` dan hilang dari daftar publik | |
| C7 | Hapus laporan sendiri (lewat dialog konfirmasi) | Laporan hilang dari Laporan Saya | |
| C8 | Ketik `/admin` di alamat browser | Pesan "Halaman ini hanya untuk admin." | |

### D. Admin

| No | Langkah | Yang diharapkan | Hasil |
|---|---|---|---|
| D1 | Setujui laporan `pending` | Status `approved`, muncul di daftar publik | |
| D2 | Tolak laporan | Status `rejected`, tidak muncul di daftar publik | |
| D3 | Buat laporan langsung dengan status `approved` | Langsung muncul di daftar publik | |
| D4 | Ubah laporan `approved` | Isi berubah, status tetap `approved` | |
| D5 | Tambah kategori dengan nama 2 karakter | Pesan validasi | |
| D6 | Tambah kategori dengan nama yang sudah ada | Pesan "Nama kategori sudah ada." | |
| D7 | Tambah, ubah, lalu hapus kategori baru | Berhasil | |
| D8 | Hapus kategori Phishing (masih dipakai laporan) | Ditolak: kategori masih dipakai | |
| D9 | Buka statistik | Jumlah per status dan per kategori sesuai data | |

### E. Pemeriksaan URL (butuh internet dan API key)

| No | Langkah | Yang diharapkan | Hasil |
|---|---|---|---|
| E1 | Periksa `https://www.google.com` | Hasil `completed` dengan jumlah deteksi | |
| E2 | Periksa URL yang sama lagi | Hasil diambil dari cache | |
| E3 | Periksa `bukan-url` | Pesan format URL tidak valid | |
| E4 | Periksa URL yang belum pernah dianalisis | Status `pending`, lalu diperiksa ulang otomatis | |

### F. Data

| No | Langkah | Yang diharapkan | Hasil |
|---|---|---|---|
| F1 | Lihat tabel `reports` di MySQL setelah C5 | Baris baru dengan status `pending` | |
| F2 | Lihat kolom `password` di tabel `users` | Berisi hash bcrypt (`$2a$`/`$2y$...`), bukan password asli | |
| F3 | Lihat waktu laporan di halaman | Sesuai jam WIB saat laporan dibuat | |
