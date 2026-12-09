# ERD Studio

Penjelajah ERD berbahasa Indonesia dengan API Go dan UI statis. Aplikasi menampilkan diagram yang tersimpan pada `tools."erd-diagram"`, lalu mencocokkan rekaman berdasarkan kolom `schema_name`. Diagram Mermaid ERD maupun JSON dinormalisasi dan divisualisasikan di kanvas.

## Konfigurasi Neon

Set `NEON_DATABASE_URL` sebagai environment variable server di Vercel. Jangan simpan URL koneksi pada frontend atau commit. Untuk preview lokal, ekspor secret di shell sebelum menjalankan server:

```sh
export NEON_DATABASE_URL='postgresql://...'
go run ./cmd/devserver
```

Endpoint `GET /api/schema?schema=tools` menampilkan daftar nama schema yang memiliki diagram tersimpan, membaca metadata schema yang dipilih melalui katalog PostgreSQL, dan membaca rekaman diagram dari `tools."erd-diagram"`. Pembacaan tabel diagram hanya mengambil `id`, `schema_name`, `diagram`, dan `created_at`. Tidak ada DDL atau perubahan data.

## Menjalankan

```sh
go mod tidy
go run ./cmd/devserver
```

Server preview mendengarkan `PORT` atau port 3000. Endpoint health adalah `/_app/health`. Pemilih schema menampilkan schema yang sudah memiliki diagram di tabel ERD.

## Deploy Vercel

Import repository sebagai project Vercel dengan root pada direktori project. Vercel Go runtime membaca `go.mod` dari root dan menjalankan fungsi di `api/schema.go` untuk route `/api/schema`. Berkas di `public/` menyediakan UI statis. Tambahkan `NEON_DATABASE_URL` sebagai secret project environment di Vercel sebelum deploy.
