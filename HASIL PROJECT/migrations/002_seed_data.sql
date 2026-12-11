-- ============================================================================
-- Data Awal (Seed Data) untuk Kategori Proyek
-- Catatan: Untuk akun pengguna, daftar lewat endpoint POST /api/v1/auth/register
-- (pengguna pertama otomatis menjadi role 'admin').
-- ============================================================================

USE taskflow_db;

INSERT INTO kategori (nama, deskripsi) VALUES
    ('Pengembangan Backend', 'Proyek API, server, database, dan layanan backend'),
    ('Pengembangan Frontend', 'Antarmuka web menggunakan HTML, CSS, React, atau Vue'),
    ('Aplikasi Mobile', 'Aplikasi Android atau iOS'),
    ('Kuliah dan Tugas', 'Tugas semester dan proyek kampus')
ON DUPLICATE KEY UPDATE deskripsi = VALUES(deskripsi);
