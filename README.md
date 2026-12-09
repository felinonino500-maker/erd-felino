# ERD Studio

Editor diagram ERD berbahasa Indonesia dengan API Go dan fungsi Vercel. Antarmuka statis ada di `public/`; API membaca dan menyimpan diagram melalui PostgreSQL Neon.

## Konfigurasi

Set `NEON_DATABASE_URL` sebagai environment variable server pada Vercel. Jangan letakkan URL tersebut di berkas frontend atau commit. Untuk preview lokal, ekspor secret di shell sebelum menjalankan server:

```sh
export NEON_DATABASE_URL='postgresql://...'
go run ./cmd/devserver
```

Aplikasi hanya mengakses `tools.erd_diagram`; ia tidak membuat tabel atau menjalankan migrasi. Daftar diagram diambil dari record tabel sebagai JSON. Untuk simpan/buat, tabel perlu primary key dan kolom JSON/JSONB dengan salah satu nama: `diagram_data`, `diagram_json`, `erd_json`, `definition`, `diagram`, `content`, `data`, `schema_json`, `schema`. Kolom judul yang dikenali: `name`, `title`, `diagram_name`, atau `label`. Primary key umum yang dikenali: `id`, `erd_id`, `diagram_id`; primary key database apa pun tetap dibaca otomatis.

Bentuk diagram yang bisa diedit menggunakan `entities` atau `tables` (alternatif `nodes`) dan `relationships`, `relations`, atau `edges`. Entitas memiliki `id`, `name`, `x`, `y`, `columns`; kolom memiliki `name`, `type`, dan flag `primary`/`isPrimary`. Properti JSON lain dipertahankan saat penyimpanan.

## Menjalankan

```sh
go mod tidy
go run ./cmd/devserver
```

Server preview mendengarkan `PORT` atau port 3000. Endpoint API adalah `GET /api/diagrams`, `POST /api/diagrams`, dan `PUT /api/diagrams`. Batas ukuran body 2 MiB.

## Deploy Vercel

Import repository ini sebagai project Vercel dengan root di direktori project. Vercel Go runtime membaca `go.mod` di root dan menjalankan entrypoint fungsi `api/diagrams.go`. `public/index.html`, `public/styles.css`, dan `public/app.js` adalah aset statis. Tambahkan secret `NEON_DATABASE_URL` di project settings untuk setiap target environment yang digunakan, lalu deploy.
