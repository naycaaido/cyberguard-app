# CyberGuard — Backend (Go + Gin + MySQL)

REST API untuk CyberGuard: laporan situs mencurigakan, kategori ancaman, login multiuser, dan pemeriksaan URL lewat VirusTotal. Frontend React memanggil API ini lewat `/api`.

## Struktur

```
cmd/api/              program utama: baca config, buka database, jalankan server
cmd/cleanup/          program terpisah: hapus scan dan sesi yang kedaluwarsa
internal/config/      baca pengaturan dari file .env
internal/database/    koneksi ke MySQL
internal/response/    bentuk JSON yang sama untuk semua jawaban
internal/router/      gabungan semua fitur + rate limit
internal/auth/        login, register, sesi, CSRF, cek admin
internal/community/   laporan, kategori, statistik admin
internal/scans/       pemeriksaan URL ke VirusTotal
migrations/           pembuatan dan perubahan tabel
```

Setiap fitur dibagi menjadi `handler.go` (menerima request), `service.go` (aturan aplikasi), dan `repository.go` (query SQL).

## Menjalankan

Langkah lengkapnya ada di `README.md` di folder utama repo. Ringkasnya:

1. Buat database `cyberguard`, lalu jalankan `migrations/001`, `002`, `003`, dan `internal/database/seeder/001_seeder.sql` secara berurutan.
2. Salin `.env.example` menjadi `.env`, lalu isi `DB_PASSWORD` dan `VIRUSTOTAL_API_KEY`.
3. Jalankan `go run ./cmd/api`. Server berjalan di `http://localhost:8080`.

## Akun demo

| Username | Password | Role |
|---|---|---|
| admin | Admin1234* | admin |
| budi | Budi12345 | user |