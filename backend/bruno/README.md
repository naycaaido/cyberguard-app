# Koleksi Bruno CyberGuard

Buka folder `backend/bruno` sebagai collection di Bruno dan pilih environment **Local**. Pastikan backend dan MySQL berjalan, migrasi sudah diterapkan, dan data demo sudah di-seed jika memakai akun contoh.

1. Jalankan **Health**, lalu **Auth / 01 CSRF**. Bruno menyimpan token ke `csrfToken`; biarkan cookie jar aktif agar cookie sesi ikut dikirim.
2. Untuk endpoint user atau admin, jalankan **Login User** atau **Login Admin**. Login mengganti sesi, jadi jalankan **01 CSRF** lagi setelah login. Ulangi setelah logout atau ketika berganti akun.
3. Sesuaikan variabel `categoryId`, `reportId`, `domain`, dan `scanUrl` di environment dengan data yang ingin diuji. Request create menyimpan `scanId`, `reportId`, atau `createdCategoryId` dari respons sukses untuk request selanjutnya. Nilai tersimpan di environment aktif; periksa atau ubah sebelum menjalankan request lain.
4. Request scan membutuhkan `VIRUSTOTAL_API_KEY` yang valid di konfigurasi backend. Hasil dapat berasal dari cache; refresh dipakai untuk scan yang masih pending.

Request POST, PATCH, dan DELETE mengubah data; request DELETE menghapus data. Jalankan secara individual pada database pengujian, bukan dengan menjalankan seluruh collection sekaligus. Create Report dan Create Category menggunakan contoh tetap: ubah nilainya bila perlu, dan gunakan ID kategori yang ada. Register membutuhkan username yang belum dipakai. Request laporan publik hanya dapat membaca laporan yang sudah approved. Akun contoh berasal dari seeder lokal; ganti variabel kredensial jika menggunakan akun lain.

Folder **Products** adalah koleksi lama dari kerangka awal. Endpoint `/api/v1/products` tidak terdaftar di router CyberGuard saat ini dan tidak termasuk pengujian API aktif.
