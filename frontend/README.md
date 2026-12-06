# CyberGuard — Frontend

React + Vite + React Router, ditulis dalam JavaScript biasa (tanpa TypeScript) supaya mudah dijelaskan saat tanya jawab. Tampilan memakai satu file CSS buatan sendiri (`src/styles.css`) tanpa framework CSS.

## Menjalankan

```bash
npm install
npm run dev
```

Buka http://localhost:5173. Backend harus sudah berjalan di port 8080; cara menyiapkannya ada di README di folder utama. Request ke `/api` diteruskan oleh server Vite ke `http://localhost:8080` (lihat `vite.config.js`).

Perintah lain: `npm test` untuk tes, `npm run build` untuk membuat versi produksi.

## Mode mock

Secara bawaan frontend memakai backend asli. Kalau backend tidak bisa dijalankan, ubah `PAKAI_MOCK` menjadi `true` di `src/config.js`. Dalam mode ini data disimpan di localStorage browser dan hasil "VirusTotal" palsu. Tombol **Reset data demo** di footer mengembalikan data awal. Mode ini hanya cadangan; demo utama memakai backend asli.

## Struktur

| File | Isi |
|---|---|
| `src/main.jsx` | Daftar route/halaman |
| `src/Layout.jsx` | Navbar, footer identitas, status login, pelindung halaman per role |
| `src/api.js` | Satu fungsi `api(method, path, body)` untuk semua request, termasuk token CSRF |
| `src/mock.js` | Backend tiruan untuk mode mock |
| `src/validasi.js` | Aturan validasi form (URL, laporan, register, kategori) |
| `src/komponen.jsx` | Komponen kecil yang dipakai ulang (badge status, notice, field, dialog konfirmasi) |
| `src/styles.css` | Seluruh tampilan: warna, font, tombol, form, tabel |
| `src/fonts/`, `LICENSES/` | Font Atkinson Hyperlegible Mono dan lisensinya (SIL OFL) |
| `src/config.js` | Identitas mahasiswa untuk footer, saklar mock |
| `src/pages/` | Satu file per halaman |

## Halaman

| File | Halaman | Akses |
|---|---|---|
| `Beranda.jsx` | Landing page: cek URL, tabel ancaman, laporan terbaru | publik |
| `HasilScan.jsx` | Hasil pemeriksaan URL; memeriksa ulang otomatis tiap 20 detik selama masih diproses (maks 5 kali) | publik |
| `DaftarLaporan.jsx`, `DetailLaporan.jsx` | Laporan yang sudah disetujui | publik |
| `Website.jsx` | Semua laporan yang disetujui untuk satu situs | publik |
| `Login.jsx`, `Register.jsx` | Masuk dan daftar akun | publik |
| `FormLaporan.jsx` | Buat atau ubah laporan | login |
| `LaporanSaya.jsx` | Laporan milik sendiri beserta statusnya | login |
| `AdminLaporan.jsx` | Semua laporan, setujui/tolak/ubah/hapus | admin |
| `AdminKategori.jsx` | Tambah/ubah/hapus kategori | admin |
| `AdminDashboard.jsx` | Statistik laporan per status dan per kategori | admin |

## Aturan validasi form

| Form | Aturan |
|---|---|
| Cek URL | wajib, maks 2048 karakter, diawali `http://` atau `https://`, tidak boleh berisi `user:pass@`, tidak boleh berisi parameter sensitif (`token`, `password`, dll.) |
| Laporan | URL seperti di atas; judul 10–150 karakter; kategori wajib; deskripsi 20–2000 karakter |
| Register | username 3–50 karakter (huruf, angka, garis bawah); password minimal 8 karakter; konfirmasi harus sama |
| Kategori | nama 3–100 karakter; deskripsi maks 500 karakter |

Validasi di browser hanya untuk kenyamanan pengguna. Backend tetap memeriksa ulang setiap data yang masuk.

## Aturan tampilan

Gaya "akademik x terminal": satu font monospace (Atkinson Hyperlegible Mono), panel abu bersudut bulat, garis putus-putus, dan satu warna merek. Komponennya ditulis sendiri. Prinsip yang dipakai:

- **Navy (`#1F3A68`) satu-satunya warna merek**: logo, tombol utama, judul, angka, tabel ancaman.
- **Merah, oranye, hijau hanya untuk status.** Merah = berbahaya/gagal/ditolak, oranye = mencurigakan, hijau = disetujui.
- **Merek tampil sebagai blok pekat; status tampil sebagai kotak pucat bergaris tepi.**
- **Status selalu ikon + kata**, tidak hanya warna, supaya tetap terbaca oleh orang buta warna.
- **Yang belum pasti ditandai garis putus-putus** (scan sedang dianalisis, laporan menunggu tinjauan).
- **Jangan mengklaim lebih dari yang diketahui.** Hasil "tidak berbahaya" sengaja tidak hijau, dan setiap hasil scan disertai sumber (VirusTotal + waktu analisis) serta catatan batasannya.
- **Hapus selalu lewat dialog konfirmasi** yang menyebut apa yang dihapus dan bahwa tindakan itu tidak bisa dibatalkan.
- **Tabel ancaman** di beranda: kategori laporan disusun seperti tabel periodik; kotak putus-putus = belum ada laporan.
