# TaskFlow API — Backend Project Management (Golang + Chi + MySQL + JWT)

Project backend REST API yang dirancang menggunakan **Clean Architecture** dan prinsip **Clean Code** agar mudah dipelajari, dipahami alurnya, dan dikembangkan lebih lanjut.

## Tech Stack
- **Bahasa**: Go (Golang)
- **Database**: MySQL 8+ (`database/sql` + `github.com/go-sql-driver/mysql`)
- **HTTP Router**: Chi (`github.com/go-chi/chi/v5`)
- **Authentication**: JSON Web Token (`github.com/golang-jwt/jwt/v5`) + `bcrypt`
- **API Testing**: Postman / Hoppscotch (`docs/TaskFlow_API.postman_collection.json`) + Go Unit/Handler Tests

## Struktur Database (5 Tabel — Bahasa Indonesia)
Skema lengkap tersedia di [migrations/001_init_schema.sql](migrations/001_init_schema.sql):
1. `pengguna` — Akun pengguna (`admin` / `anggota`) dan kata sandi terenkripsi `bcrypt`.
2. `kategori` — Kategori proyek (misal: Pengembangan Backend, Kuliah dan Tugas).
3. `proyek` — Proyek milik pengguna (`id_pemilik -> pengguna`, `id_kategori -> kategori`).
4. `tugas` — Tugas di dalam proyek (`id_proyek -> proyek`, `id_penanggung_jawab -> pengguna`).
5. `komentar_tugas` — Komentar diskusi pada suatu tugas (`id_tugas -> tugas`, `id_pengguna -> pengguna`).

## Struktur Folder (Clean Architecture)
```text
cmd/api/main.go             -> Entry point & Dependency Injection
internal/
  config/                   -> Loader konfigurasi .env
  database/                 -> Setup koneksi pool MySQL
  domain/                   -> Struct entitas, DTO, sentinel errors, & interface repository
  repository/               -> Query SQL murni ke MySQL
  service/                  -> Logika bisnis, validasi, & otorisasi kepemilikan
  handler/                  -> HTTP handler (decode JSON, panggil service, encode response)
  middleware/               -> JWT authentication & Role-based authorization
  router/                   -> Definisi route menggunakan Chi
  pkg/
    jwtutil/                -> Generate & verify JWT token
    response/               -> Format JSON response & error mapping terpusat
migrations/                 -> SQL schema & seed data awal
docs/                       -> Koleksi Postman/Hoppscotch & panduan belajar
```

## Cara Menjalankan Project

### 1. Siapkan Database MySQL (contoh: Laragon / XAMPP / MySQL lokal)
Jalankan MySQL lalu import file schema dan seed data:
```powershell
mysql -u root < migrations/001_init_schema.sql
mysql -u root < migrations/002_seed_data.sql
```
*(Jika menggunakan Laragon, bisa juga dibuka lewat HeidiSQL / phpMyAdmin lalu jalankan isi file SQL tersebut).*

### 2. Konfigurasi `.env`
Salin `.env.example` menjadi `.env`:
```powershell
Copy-Item .env.example .env
```
Sesuaikan `DB_USER`, `DB_PASSWORD`, `DB_PORT`, dan `JWT_SECRET` bila diperlukan.

### 3. Jalankan Server
```powershell
go run ./cmd/api
```
Server akan berjalan di `http://localhost:8080`. Cek dengan membuka `http://localhost:8080/health`.

### 4. Jalankan Unit Test
```powershell
go test -v ./...
```

## Cara Testing di Postman / Hoppscotch
1. Buka **Postman** atau **Hoppscotch** (`https://hoppscotch.io`).
2. Pilih **Import** lalu masukkan file [docs/TaskFlow_API.postman_collection.json](docs/TaskFlow_API.postman_collection.json).
3. Jalankan request **Register User** (user pertama otomatis menjadi `admin` sehingga bisa menguji endpoint kategori).
4. Token JWT akan otomatis tersimpan ke variabel `{{token}}` di Postman, atau salin `access_token` ke header `Authorization: Bearer <token>`.

## Daftar Endpoint API

| Method | Endpoint | Auth | Keterangan |
|---|---|---|---|
| `GET` | `/health` | Publik | Cek status server |
| `POST` | `/api/v1/auth/register` | Publik | Daftar akun baru |
| `POST` | `/api/v1/auth/login` | Publik | Login & dapatkan JWT |
| `GET` | `/api/v1/auth/me` | JWT | Lihat profil user login |
| `GET` | `/api/v1/categories` | JWT | Lihat semua kategori |
| `GET` | `/api/v1/categories/{categoryID}` | JWT | Detail kategori |
| `POST` | `/api/v1/categories` | JWT (Admin) | Buat kategori baru |
| `PUT` | `/api/v1/categories/{categoryID}` | JWT (Admin) | Update kategori |
| `DELETE` | `/api/v1/categories/{categoryID}` | JWT (Admin) | Hapus kategori |
| `GET` | `/api/v1/projects` | JWT | Daftar proyek (filter `status`, `cari`, `limit`, `offset`) |
| `POST` | `/api/v1/projects` | JWT | Buat project baru |
| `GET` | `/api/v1/projects/{projectID}` | JWT | Detail project |
| `PUT` | `/api/v1/projects/{projectID}` | JWT | Update project |
| `DELETE` | `/api/v1/projects/{projectID}` | JWT | Hapus project |
| `GET` | `/api/v1/projects/{projectID}/tasks` | JWT | Daftar task dalam project |
| `POST` | `/api/v1/projects/{projectID}/tasks` | JWT | Tambah task ke project |
| `GET` | `/api/v1/tasks/{taskID}` | JWT | Detail task |
| `PUT` | `/api/v1/tasks/{taskID}` | JWT | Update task |
| `DELETE` | `/api/v1/tasks/{taskID}` | JWT | Hapus task |
| `GET` | `/api/v1/tasks/{taskID}/comments` | JWT | Daftar komentar task |
| `POST` | `/api/v1/tasks/{taskID}/comments` | JWT | Tambah komentar task |
| `PUT` | `/api/v1/comments/{commentID}` | JWT | Update komentar sendiri |
| `DELETE` | `/api/v1/comments/{commentID}` | JWT | Hapus komentar sendiri |

Untuk penjelasan detail setiap konsep agar skill Golang makin kuat, baca [docs/PANDUAN_BELAJAR.md](docs/PANDUAN_BELAJAR.md).
