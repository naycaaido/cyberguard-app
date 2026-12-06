# Keputusan dan Batasan

## Keputusan beserta alasannya

| Keputusan | Alasan |
|---|---|
| Backend Go + Gin, frontend React + Vite | Soal membebaskan framework. Go menghasilkan satu program server yang ringan; React memudahkan halaman yang berubah tanpa memuat ulang (misalnya hasil scan yang diperbarui otomatis). |
| Frontend dan backend dipisah, berkomunikasi lewat REST API JSON | Tampilan dan logika bisa dikerjakan terpisah, dan aturan keamanan cukup ditegakkan di satu tempat (backend). |
| Backend dibagi per fitur (`auth`, `community`, `scans`) dengan lapis handler → service → repository | Kode satu fitur ada di satu folder, jadi lebih mudah dicari. Query SQL terpisah dari aturan bisnis. |
| Query SQL ditulis langsung dengan `database/sql`, tanpa ORM | Query yang dijalankan terlihat jelas di kode, dan semuanya memakai parameter `?` sehingga aman dari SQL injection. |
| CSS buatan sendiri, tanpa Bootstrap | Soal poin 6 hanya menyarankan Bootstrap, tidak mewajibkannya. Dengan CSS sendiri, tampilan sesuai desain kelompok dan setiap aturan gaya bisa dijelaskan. |
| Sesi disimpan di tabel `sessions` | Logout bisa benar-benar mencabut sesi, dan role user selalu dibaca ulang dari database. |
| CSRF memakai token di header `X-CSRF-Token` | Mencegah situs lain mengirim request atas nama user yang sedang login. |
| Laporan baru dan laporan yang diubah user berstatus `pending` | Mencegah laporan palsu atau isi yang diganti diam-diam langsung tampil ke publik. |
| Admin mengubah laporan tanpa mengubah status | Admin adalah peninjau, jadi perubahannya dianggap sudah ditinjau. |
| Laporan dikelompokkan per hostname lengkap, termasuk `www.` | `www.contoh.com` dan `contoh.com` bisa dikelola pihak berbeda, jadi tidak digabung. |
| Hasil scan disimpan 24 jam (cache) | Menghemat kuota VirusTotal gratis. URL yang sama dalam 24 jam tidak perlu ditanyakan ulang. |
| ID hasil scan berupa teks acak, bukan nomor urut | Hasil scan orang lain tidak bisa ditebak dengan mengganti angka di URL. |
| URL dengan parameter sensitif (`token`, `password`, dll.) ditolak | URL dikirim ke VirusTotal. Rahasia di dalam URL akan ikut bocor ke pihak luar. |
| URL laporan ditampilkan sebagai teks, bukan link | Pengunjung tidak membuka situs berbahaya karena tidak sengaja mengklik. |
| Semua waktu di database disimpan dalam UTC | Masa berlaku sesi dan scan dibandingkan dengan jam UTC. Koneksi database memakai `time_zone='+00:00'` agar MySQL juga memakai UTC, lalu frontend mengubahnya ke WIB saat ditampilkan. |

## Batasan yang diketahui

- **Kuota VirusTotal gratis kecil** (sekitar 4 request per menit dan 500 per hari). Karena itu backend membatasi scan menjadi 2 per menit untuk seluruh server. Polling otomatis di halaman hasil scan juga dihitung dalam batas ini, sehingga scan URL baru yang masih `pending` bisa mendapat jawaban "Terlalu banyak permintaan" (429) saat diperiksa ulang. Tombol periksa ulang manual bisa dipakai setelah satu menit.
- **Hasil dari VirusTotal bisa berupa analisis lama.** Kalau URL pernah dianalisis sebelumnya, backend memakai hasil itu dan tidak meminta analisis baru. Waktu analisisnya ditampilkan supaya pengguna tahu.
- **Rate limit disimpan di memori program**, jadi akan kembali ke nol saat backend di-restart dan tidak berlaku lintas beberapa server.
- **Pesan error register masih umum.** Kalau username atau password tidak memenuhi aturan, backend hanya menjawab "Username atau password tidak valid." tanpa menyebut field-nya. Pesan per field sudah ditampilkan oleh validasi di browser.
- **Pemeriksaan URL membutuhkan internet dan API key.** Tanpa keduanya, fitur lain tetap jalan, tetapi pemeriksaan URL gagal (502).
- **Laporan adalah dugaan pengguna.** Status `approved` berarti laporan sudah ditinjau admin, bukan bukti bahwa situs tersebut pasti berbahaya.
