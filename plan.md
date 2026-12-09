# ERD Studio

## Implementasi

ERD Studio memakai Go untuk API dan preview lokal, serta HTML, CSS, dan JavaScript statis untuk antarmuka. Fungsi Vercel Go di `api/schema.go` melayani `/api/schema`; `cmd/devserver` menjalankan API dan aset UI di preview. Koneksi Neon dibaca server-side dari secret `NEON_DATABASE_URL`.

API menyediakan daftar schema non-sistem dan mengintrospeksi seluruh tabel dasar di schema pilihan melalui metadata PostgreSQL. Respons memuat nama tabel, kolom, tipe data, nullability, default, primary key, komentar, serta relasi foreign key yang menghubungkan tabel dalam schema tersebut. Endpoint bersifat read-only: aplikasi tidak mengambil isi record, melakukan migrasi, atau menyimpan perubahan skema.

UI menyediakan pemilih schema, menggambar setiap tabel dan relasi foreign key ke kanvas SVG, serta memiliki pencarian tabel atau kolom. Pengguna dapat memilih tabel untuk melihat rincian, memindahkan kartu, menggeser kanvas, dan mengatur zoom. Posisi kartu disimpan lokal di browser secara terpisah untuk tiap schema.

## Struktur proyek

- `api/schema.go`: entrypoint fungsi Go Vercel.
- `internal/erd/handler.go`: koneksi Neon, query metadata, serialisasi skema.
- `cmd/devserver/main.go`: server preview lokal.
- `public/`: antarmuka kanvas dan inspector.
- `go.mod`: dependensi Go.
- `vercel.json` dan `Dockerfile`: konfigurasi hosting.

## Arah visual

Gaya yang dipertimbangkan: editor skematik editorial (probabilitas 0,06); dashboard terminal hijau (0,04); kanvas blueprint biru (0,03). Dipilih editor skematik editorial: latar hangat terang, panel navigasi gelap, garis foreign key tipis, dan kartu tabel dengan penanda primary key. Kanvas lebar memakai daftar tabel samping dan inspector kontekstual. Interaksi berfokus pada penjelajahan: seret tabel, zoom, dan pencarian; aplikasi tidak mengubah schema Neon. Tipografi memakai sans-serif netral untuk UI dan monospace untuk nama kolom serta tipe data. Identitas ERD Studio adalah penjelajah skema yang ringkas, jelas, dan baca-saja.
