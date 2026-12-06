-- LOCAL DEMO ONLY: never use this account/password in production.
-- A rerun does not overwrite an existing account or password.
INSERT INTO users (username, password, role) VALUES
('admin', '$2y$10$DoBchC5Vd2sqPmaMVb8o4.Ft5cLX5m8RtGlcVk54JTCcKbQHKOyAW', 'admin')
ON DUPLICATE KEY UPDATE username = username;

-- Seeder Kategori Ancaman
INSERT INTO threat_categories (name, description) VALUES
('Phishing', 'Situs tiruan yang mencuri kredensial login, OTP, atau data sensitif.'),
('Malware', 'Situs yang menyebarkan perangkat lunak atau skrip berbahaya.'),
('Online Scam', 'Penipuan daring seperti investasi bodong atau hadiah palsu.'),
('Fake Online Store', 'Toko daring palsu yang tidak mengirimkan barang setelah pembayaran.'),
('Impersonation', 'Situs yang menyamar sebagai instansi atau pihak resmi.'),
('Other', 'Aktivitas mencurigakan lainnya di luar kategori utama.')
ON DUPLICATE KEY UPDATE name = name;

-- User biasa untuk demo multiuser: budi / Budi12345
INSERT INTO users (username, password, role) VALUES
('budi', '$2y$10$36TrNK1uvmex5EzdQWq/WeZdy/pEev.Yk1gWvl0UI4nN/uHKqZuiy', 'user')
ON DUPLICATE KEY UPDATE username = username;

-- Website yang dilaporkan
INSERT INTO websites (domain) VALUES
('login-bank-palsu.example'),
('toko-murah-banget.example'),
('hadiah-undian.example'),
('update-aplikasi.example'),
('berita-viral.example')
ON DUPLICATE KEY UPDATE domain = domain;

-- Contoh laporan dari budi dengan status berbeda-beda.
-- Setiap INSERT mengambil id budi, id website, dan id kategori lewat nama,
-- dan dilewati kalau laporan dengan judul yang sama sudah ada.

-- 1. Disetujui: tampil di daftar publik
INSERT INTO reports (user_id, website_id, category_id, reported_url, title, description, status, published_at, created_at)
SELECT u.id, w.id, c.id,
  'https://login-bank-palsu.example/verifikasi',
  'Halaman login bank palsu minta OTP',
  'Saya menerima SMS berisi tautan ini. Halamannya mirip situs bank dan meminta nomor kartu serta kode OTP.',
  'approved', NOW() - INTERVAL 5 HOUR, NOW() - INTERVAL 6 HOUR
FROM users u, websites w, threat_categories c
WHERE u.username = 'budi' AND w.domain = 'login-bank-palsu.example' AND c.name = 'Phishing'
  AND NOT EXISTS (SELECT 1 FROM reports WHERE title = 'Halaman login bank palsu minta OTP');

-- 2. Disetujui: website yang sama dengan nomor 1, supaya halaman website berisi 2 laporan
INSERT INTO reports (user_id, website_id, category_id, reported_url, title, description, status, published_at, created_at)
SELECT u.id, w.id, c.id,
  'https://login-bank-palsu.example/reset-password',
  'Form reset password bank palsu',
  'Tautan dari email mengaku dari bank, lalu meminta username, password lama, dan password baru.',
  'approved', NOW() - INTERVAL 4 HOUR, NOW() - INTERVAL 5 HOUR
FROM users u, websites w, threat_categories c
WHERE u.username = 'budi' AND w.domain = 'login-bank-palsu.example' AND c.name = 'Phishing'
  AND NOT EXISTS (SELECT 1 FROM reports WHERE title = 'Form reset password bank palsu');

-- 3. Disetujui
INSERT INTO reports (user_id, website_id, category_id, reported_url, title, description, status, published_at, created_at)
SELECT u.id, w.id, c.id,
  'https://toko-murah-banget.example/promo',
  'Toko online harga tidak wajar',
  'Produk elektronik dijual 80% lebih murah, pembayaran hanya via transfer ke rekening pribadi, dan barang tidak pernah dikirim.',
  'approved', NOW() - INTERVAL 3 HOUR, NOW() - INTERVAL 4 HOUR
FROM users u, websites w, threat_categories c
WHERE u.username = 'budi' AND w.domain = 'toko-murah-banget.example' AND c.name = 'Fake Online Store'
  AND NOT EXISTS (SELECT 1 FROM reports WHERE title = 'Toko online harga tidak wajar');

-- 4. Disetujui
INSERT INTO reports (user_id, website_id, category_id, reported_url, title, description, status, published_at, created_at)
SELECT u.id, w.id, c.id,
  'https://hadiah-undian.example/klaim',
  'Undian berhadiah palsu minta biaya admin',
  'Pesan berantai mengatakan saya menang undian, lalu diminta membayar biaya administrasi sebelum hadiah dikirim.',
  'approved', NOW() - INTERVAL 2 HOUR, NOW() - INTERVAL 3 HOUR
FROM users u, websites w, threat_categories c
WHERE u.username = 'budi' AND w.domain = 'hadiah-undian.example' AND c.name = 'Online Scam'
  AND NOT EXISTS (SELECT 1 FROM reports WHERE title = 'Undian berhadiah palsu minta biaya admin');

-- 5. Menunggu tinjauan admin: belum tampil ke publik
INSERT INTO reports (user_id, website_id, category_id, reported_url, title, description, status, published_at, created_at)
SELECT u.id, w.id, c.id,
  'https://update-aplikasi.example/download',
  'File APK pembaruan aplikasi mencurigakan',
  'Situs meminta mengunduh file APK untuk memperbarui aplikasi bank, padahal pembaruan resmi hanya lewat Play Store.',
  'pending', NULL, NOW() - INTERVAL 1 HOUR
FROM users u, websites w, threat_categories c
WHERE u.username = 'budi' AND w.domain = 'update-aplikasi.example' AND c.name = 'Malware'
  AND NOT EXISTS (SELECT 1 FROM reports WHERE title = 'File APK pembaruan aplikasi mencurigakan');

-- 6. Ditolak admin: tidak tampil ke publik
INSERT INTO reports (user_id, website_id, category_id, reported_url, title, description, status, published_at, created_at)
SELECT u.id, w.id, c.id,
  'https://berita-viral.example/artikel',
  'Situs berita dengan judul berlebihan',
  'Judul beritanya berlebihan, tetapi tidak ditemukan permintaan data pribadi atau pembayaran.',
  'rejected', NULL, NOW() - INTERVAL 30 MINUTE
FROM users u, websites w, threat_categories c
WHERE u.username = 'budi' AND w.domain = 'berita-viral.example' AND c.name = 'Other'
  AND NOT EXISTS (SELECT 1 FROM reports WHERE title = 'Situs berita dengan judul berlebihan');