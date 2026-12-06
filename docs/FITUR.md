# Fitur dan Aturan Bisnis

CyberGuard membantu orang memeriksa apakah sebuah situs mencurigakan, dan berbagi laporan tentang situs penipuan.

## Pengguna

| Peran | Bisa melakukan |
|---|---|
| **Pengunjung** (belum login) | Memeriksa URL, membaca laporan yang sudah disetujui, mendaftar akun |
| **User** | Semua yang bisa dilakukan pengunjung, ditambah membuat, mengubah, dan menghapus laporan miliknya sendiri |
| **Admin** | Semua yang bisa dilakukan user, ditambah menyetujui/menolak laporan, mengelola semua laporan dan kategori, melihat statistik |

Akun admin dibuat oleh seeder (`admin` / `Admin1234*`). Pendaftaran lewat halaman Register selalu menghasilkan role `user`; role tidak bisa dipilih dari browser.

## 1. Pemeriksaan URL (landing page)

1. Pengunjung memasukkan URL di beranda.
2. Backend memeriksa format URL (lihat aturan validasi di bawah).
3. Kalau URL yang **persis sama** sudah diperiksa dan hasilnya masih berlaku, backend memakai hasil itu tanpa menghubungi VirusTotal (cache).
4. Kalau belum ada, backend bertanya ke VirusTotal. Ada dua kemungkinan:
   - VirusTotal sudah pernah menganalisis URL itu → hasil langsung didapat (`completed`).
   - Belum pernah → VirusTotal mulai menganalisis, status `pending`. Halaman hasil memeriksa ulang otomatis setiap 20 detik, maksimal 5 kali, dan menyediakan tombol periksa ulang manual.
5. Hasil ditampilkan sebagai jumlah mesin antivirus yang menilai situs itu berbahaya, mencurigakan, aman, atau tidak terdeteksi, beserta waktu analisisnya.

Hasil pemeriksaan **berlaku 24 jam**. Setelah itu halaman hasil menjawab "sudah kedaluwarsa" dan pengunjung diminta memeriksa ulang.

Hasil pemeriksaan URL dan laporan pengguna adalah dua hal terpisah. Memeriksa URL tidak membuat laporan, dan membuat laporan tidak memerlukan pemeriksaan.

## 2. Laporan

- Hanya user yang login yang bisa membuat laporan.
- Laporan baru selalu berstatus **`pending`** (menunggu tinjauan). Pemiliknya diambil dari sesi login, bukan dari data yang dikirim browser.
- Laporan `pending` dan `rejected` hanya bisa dilihat oleh pemiliknya dan admin. Publik hanya melihat laporan **`approved`**.
- Kalau user mengubah laporannya, status kembali menjadi `pending` dan laporan hilang dari halaman publik sampai disetujui lagi. Tujuannya supaya isi yang sudah disetujui tidak bisa diganti diam-diam.
- Kalau admin yang mengubah laporan, statusnya **tidak** berubah.
- Admin bisa membuat laporan langsung dengan status `approved` atau `rejected`.
- Saat disetujui, `published_at` diisi waktu persetujuan. Saat ditolak, `published_at` dikosongkan.
- Laporan dikelompokkan per **hostname lengkap** (huruf kecil). `www.contoh.com` dan `contoh.com` dianggap situs berbeda. Halaman Website menampilkan semua laporan yang disetujui untuk satu hostname.
- Daftar laporan publik dan daftar admin dibagi per halaman, 10 laporan per halaman.

## 3. Kategori ancaman

- Seeder mengisi 6 kategori: Phishing, Malware, Online Scam, Fake Online Store, Impersonation, Other.
- Admin bisa menambah, mengubah, dan menghapus kategori.
- Nama kategori tidak boleh kembar.
- Kategori yang masih dipakai laporan **tidak bisa dihapus**. Backend menjawab 409, dan database juga menolaknya (foreign key `RESTRICT`).

## 4. Statistik (reporting)

Halaman admin menampilkan jumlah seluruh laporan, jumlah user, jumlah laporan per status, dan jumlah laporan per kategori.

## Aturan validasi

Setiap aturan dicek dua kali: di browser (`frontend/src/validasi.js`) supaya pesan langsung muncul, dan di backend supaya tidak bisa dilewati.

| Form | Field | Aturan |
|---|---|---|
| Cek URL / laporan | URL | wajib; maks 2048 karakter; diawali `http://` atau `https://`; punya hostname; tidak boleh berisi `user:pass@`; tidak boleh punya parameter `token`, `key`, `apikey`, `password`, `pass`, `session`, `auth`, atau `code` |
| Laporan | Judul | 10–150 karakter |
| Laporan | Kategori | wajib, dan harus ada di database |
| Laporan | Deskripsi | 20–2000 karakter |
| Register | Username | 3–50 karakter; di browser hanya huruf, angka, dan garis bawah; tidak boleh sudah dipakai |
| Register | Password | minimal 8 karakter (backend: maksimal 72, batas bcrypt); konfirmasi harus sama |
| Kategori | Nama | 3–100 karakter, tidak boleh kembar |
| Kategori | Deskripsi | maksimal 500 karakter, boleh kosong |

Parameter sensitif ditolak karena URL yang diperiksa dikirim ke VirusTotal (pihak luar). Kalau URL berisi token atau password, data itu ikut bocor.

## Yang sengaja tidak dibuat

Komentar, voting, upload bukti/gambar, pemeriksaan file, dan riwayat pemeriksaan jangka panjang.
