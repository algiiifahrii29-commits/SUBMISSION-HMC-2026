-- ============================================================================
-- TaskFlow API - Skema Database (MySQL 8.0+)
-- Total: 5 Tabel (pengguna, kategori, proyek, tugas, komentar_tugas)
-- ============================================================================

CREATE DATABASE IF NOT EXISTS taskflow_db
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;

USE taskflow_db;

-- 1. Tabel: pengguna
-- Menyimpan data akun pengguna untuk autentikasi & otorisasi (peran).
CREATE TABLE IF NOT EXISTS pengguna (
    id              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    nama            VARCHAR(100) NOT NULL,
    email           VARCHAR(150) NOT NULL UNIQUE,
    kata_sandi_hash VARCHAR(255) NOT NULL,
    peran           ENUM('admin', 'anggota') NOT NULL DEFAULT 'anggota',
    dibuat_pada     TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    diperbarui_pada TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

-- 2. Tabel: kategori
-- Menyimpan kategori proyek (misal: Pengembangan Backend, Tugas Kuliah).
CREATE TABLE IF NOT EXISTS kategori (
    id              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    nama            VARCHAR(80) NOT NULL UNIQUE,
    deskripsi       VARCHAR(255) NOT NULL DEFAULT '',
    dibuat_pada     TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    diperbarui_pada TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

-- 3. Tabel: proyek
-- Setiap proyek dimiliki oleh seorang pengguna (id_pemilik) dan memiliki 1 kategori.
CREATE TABLE IF NOT EXISTS proyek (
    id              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    id_pemilik      BIGINT UNSIGNED NOT NULL,
    id_kategori     BIGINT UNSIGNED NULL,
    judul           VARCHAR(150) NOT NULL,
    deskripsi       TEXT NOT NULL,
    status          ENUM('aktif', 'selesai', 'arsip') NOT NULL DEFAULT 'aktif',
    dibuat_pada     TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    diperbarui_pada TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    CONSTRAINT fk_proyek_pemilik
        FOREIGN KEY (id_pemilik) REFERENCES pengguna(id) ON DELETE CASCADE,
    CONSTRAINT fk_proyek_kategori
        FOREIGN KEY (id_kategori) REFERENCES kategori(id) ON DELETE SET NULL,

    INDEX idx_proyek_pemilik (id_pemilik),
    INDEX idx_proyek_status (status)
) ENGINE=InnoDB;

-- 4. Tabel: tugas
-- Setiap tugas berada di dalam 1 proyek dan bisa ditugaskan ke seorang pengguna.
CREATE TABLE IF NOT EXISTS tugas (
    id                  BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    id_proyek           BIGINT UNSIGNED NOT NULL,
    id_penanggung_jawab BIGINT UNSIGNED NULL,
    judul               VARCHAR(150) NOT NULL,
    deskripsi           TEXT NOT NULL,
    prioritas           ENUM('rendah', 'sedang', 'tinggi') NOT NULL DEFAULT 'sedang',
    status              ENUM('belum_dikerjakan', 'sedang_dikerjakan', 'selesai') NOT NULL DEFAULT 'belum_dikerjakan',
    tenggat_waktu       DATE NULL,
    dibuat_pada         TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    diperbarui_pada     TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    CONSTRAINT fk_tugas_proyek
        FOREIGN KEY (id_proyek) REFERENCES proyek(id) ON DELETE CASCADE,
    CONSTRAINT fk_tugas_penanggung_jawab
        FOREIGN KEY (id_penanggung_jawab) REFERENCES pengguna(id) ON DELETE SET NULL,

    INDEX idx_tugas_proyek (id_proyek),
    INDEX idx_tugas_status (status),
    INDEX idx_tugas_prioritas (prioritas)
) ENGINE=InnoDB;

-- 5. Tabel: komentar_tugas
-- Menyimpan komentar diskusi pada suatu tugas.
CREATE TABLE IF NOT EXISTS komentar_tugas (
    id              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    id_tugas        BIGINT UNSIGNED NOT NULL,
    id_pengguna     BIGINT UNSIGNED NOT NULL,
    isi             TEXT NOT NULL,
    dibuat_pada     TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    diperbarui_pada TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    CONSTRAINT fk_komentar_tugas
        FOREIGN KEY (id_tugas) REFERENCES tugas(id) ON DELETE CASCADE,
    CONSTRAINT fk_komentar_pengguna
        FOREIGN KEY (id_pengguna) REFERENCES pengguna(id) ON DELETE CASCADE,

    INDEX idx_komentar_tugas (id_tugas)
) ENGINE=InnoDB;
