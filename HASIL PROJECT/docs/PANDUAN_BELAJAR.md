# Panduan Belajar Arsitektur & Clean Code Golang (TaskFlow API)

Dokumen ini dibuat khusus untuk membantumu memahami **kenapa** kode ditulis seperti ini, bukan hanya sekadar jalan.

---

## 1. Perjalanan Sebuah Request HTTP
Saat kamu menekan **Send** di Postman/Hoppscotch ke `POST /api/v1/projects`, request melewati 5 lapis secara berurutan:

```text
[Client / Postman]
       │
       ▼
1. Chi Router (internal/router/router.go)
   └─ Mencocokkan URL & Method, lalu menjalankan Global Middleware (Logger, Recoverer, Timeout)
       │
       ▼
2. Auth Middleware (internal/middleware/auth.go)
   └─ Mengambil header "Authorization: Bearer <token>"
   └─ Memverifikasi signature JWT & menyimpan UserID + Role ke context.Context
       │
       ▼
3. Handler Layer (internal/handler/project_handler.go)
   └─ Membaca JSON body & parameter URL, lalu meneruskan ke Service
   └─ Mengubah error domain menjadi HTTP Status Code (400, 401, 403, 404, 409, 500)
       │
       ▼
4. Service Layer (internal/service/project_service.go)
   └─ Validasi aturan bisnis (panjang judul, status valid, cek kategori ada, cek kepemilikan)
       │
       ▼
5. Repository Layer (internal/repository/project_repo.go)
   └─ Menjalankan query SQL murni (INSERT, SELECT, UPDATE, DELETE) ke MySQL
```

---

## 2. Kenapa Memakai Clean Architecture (Pemisahan Layer)?
Bayangkan jika semua kode SQL, validasi, dan `http.ResponseWriter` dicampur dalam satu fungsi:
- Susah dibaca jika fitur bertambah banyak.
- Tidak bisa di-test tanpa menyalakan database MySQL sungguhan.
- Mengganti database atau router jadi berisiko merusak logika bisnis.

Dengan memisahkan layer:
1. **`domain/`** hanya berisi struct dan `interface` (kontrak). Ia **tidak tahu** tentang MySQL atau HTTP.
2. **`repository/`** fokus pada **bagaimana data disimpan & diambil** dari MySQL.
3. **`service/`** fokus pada **aturan bisnis** (contoh: *"User biasa tidak boleh menghapus project milik orang lain"*).
4. **`handler/`** fokus pada **HTTP** (baca JSON, ambil query param, kirim status code).

Lihat buktinya di `internal/service/auth_service_test.go`: kita bisa mengetes `AuthService` dalam hitungan milidetik memakai `mockUserRepo` tanpa menyalakan MySQL!

---

## 3. Konsep Penting di Project Ini untuk Dipelajari

### A. Chi Router (`github.com/go-chi/chi/v5`)
Pelajari file `internal/router/router.go`:
- `r.Route("/projects", ...)` membuat sub-router yang rapi dan bersarang (*nested routes*).
- `r.Group(...)` memungkinkan kita memasang `middleware.Authenticate` hanya untuk grup route tertentu tanpa mengotori route publik (`/auth/login`).
- URL parameter seperti `/{projectID}` dibaca dengan `chi.URLParam(r, "projectID")`.

### B. `database/sql` + MySQL Driver (`go-sql-driver/mysql`)
Pelajari file `internal/repository/project_repo.go` dan `task_repo.go`:
- **Prepared Statement (`?`)**: Selalu gunakan placeholder `?` alih-alih `fmt.Sprintf` agar aman dari **SQL Injection**.
- **`sql.NullInt64` & `sql.NullTime`**: Di SQL, kolom seperti `id_kategori`, `id_penanggung_jawab`, atau `tenggat_waktu` boleh `NULL`. Di Go, `int64` biasa tidak bisa menampung `NULL`, sehingga kita memakai `sql.NullInt64` lalu mengonversinya ke pointer `*int64`.
- **`defer rows.Close()`**: Selalu tutup `rows` setelah selesai iterasi agar koneksi database tidak bocor (*connection leak*).
- **`parseTime=true`**: Pada DSN MySQL (`internal/config/config.go`), parameter ini wajib agar kolom `TIMESTAMP` dan `DATE` otomatis diparsing ke `time.Time`.

### C. JWT Authentication & Middleware
Pelajari `internal/pkg/jwtutil/jwt.go` dan `internal/middleware/auth.go`:
- Password tidak pernah disimpan dalam bentuk teks asli; kita menggunakan `bcrypt.GenerateFromPassword`.
- Saat login berhasil, server menandatangani payload (`user_id`, `email`, `role`, `exp`) menjadi JWT menggunakan secret key.
- Middleware `Authenticate` memeriksa token di setiap request dan menaruh data user ke `r.Context()` agar Handler tahu siapa yang sedang melakukan request.

### D. Sentinel Error & Centralized Error Mapping
Pelajari `internal/domain/errors.go` dan `internal/pkg/response/json.go`:
- Service mengembalikan error seperti `domain.ErrNotFound`, `domain.ErrForbidden`, atau `domain.NewValidationError(...)`.
- Handler cukup memanggil `response.HandleError(w, err)` tanpa perlu menulis `if/else` status code berulang-ulang di setiap fungsi handler.

---

## 4. Latihan Mandiri untuk Memperkuat Skill
Setelah berhasil menjalankan dan mengetes semua endpoint di Postman/Hoppscotch, coba tantang dirimu dengan tugas tambahan berikut:

1. **Latihan 1 (Mudah): Endpoint Ringkasan Dashboard**
   - Buat endpoint `GET /api/v1/dashboard/summary` yang mengembalikan jumlah proyek `aktif`, jumlah tugas `belum_dikerjakan`, `sedang_dikerjakan`, dan `selesai` milik pengguna yang sedang login.
2. **Latihan 2 (Menengah): Filter Tugas berdasarkan `id_penanggung_jawab`**
   - Tambahkan field `AssigneeID int64` pada `domain.TaskFilter`, query param `?id_penanggung_jawab=...` di `TaskHandler.ListByProject`, dan kondisi `WHERE` di `task_repo.go`.
3. **Latihan 3 (Menengah): Pagination Metadata**
   - Ubah response `List` pada `ProjectHandler` agar mengembalikan total data (`total`, `limit`, `offset`, `items`) menggunakan query `SELECT COUNT(*)`.
4. **Latihan 4 (Menengah-Lanjut): Database Transaction (`db.BeginTx`)**
   - Saat menyelesaikan proyek (`status = 'selesai'`), gunakan transaksi SQL (`db.BeginTx`) untuk sekaligus memperbarui status semua baris di tabel `tugas` milik proyek tersebut menjadi `selesai` secara atomik!
5. **Latihan 5 (Lanjut): Unit Test untuk `ProjectService`**
   - Buat `internal/service/project_service_test.go` dengan mock repository untuk menguji aturan bahwa anggota A tidak bisa mengakses atau menghapus proyek milik anggota B (`domain.ErrForbidden`).
