# ERD Studio

Penjelajah ERD berbahasa Indonesia dengan API Go dan UI statis. Aplikasi menampilkan daftar schema PostgreSQL yang tersedia dan memungkinkan pengguna memilih schema. Tabel, kolom, primary key, deskripsi, default, dan foreign key divisualisasikan di kanvas.

## Konfigurasi Neon

Set `NEON_DATABASE_URL` sebagai environment variable server di Vercel. Jangan simpan URL koneksi pada frontend atau commit. Untuk preview lokal, ekspor secret di shell sebelum menjalankan server:

```sh
export NEON_DATABASE_URL='postgresql://...'
go run ./cmd/devserver
```

Endpoint `GET /api/schema?schema=tools` sekaligus menampilkan daftar schema non-sistem yang tersedia dan membaca metadata schema pilihan melalui `information_schema` serta katalog PostgreSQL. Hanya tabel bertipe `BASE TABLE` ditampilkan; view tidak disertakan. Semua pembacaan bersifat read-only, tidak membaca record, membuat tabel, atau mengubah skema.

## Menjalankan

```sh
go mod tidy
go run ./cmd/devserver
```

Server preview mendengarkan `PORT` atau port 3000. Endpoint health adalah `/_app/health`.

## Deploy Vercel

Import repository sebagai project Vercel dengan root pada direktori project. Vercel Go runtime membaca `go.mod` dari root dan menjalankan fungsi di `api/schema.go` untuk route `/api/schema`. Berkas di `public/` menyediakan UI statis. Tambahkan `NEON_DATABASE_URL` sebagai secret project environment di Vercel sebelum deploy.
