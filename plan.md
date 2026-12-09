# ERD Studio

## Implementasi

ERD Studio memakai Go untuk API dan preview lokal, serta HTML, CSS, dan JavaScript statis untuk antarmuka. Fungsi Vercel Go di `api/schema.go` melayani `/api/schema`; `cmd/devserver` menjalankan API dan aset UI di preview. Koneksi Neon dibaca server-side dari secret `NEON_DATABASE_URL`.

API mengintrospeksi seluruh tabel dasar pada schema pilihan untuk konteks metadata, lalu membaca rekaman diagram dari `tools."erd-diagram"`. Nilai `schema_name` menentukan diagram yang ditampilkan; kolom `diagram` berisi ERD Mermaid atau JSON. Daftar schema pada pemilih berasal dari schema yang memiliki diagram tersimpan. Query hanya membaca metadata dan kolom diagram yang dibutuhkan; aplikasi tidak melakukan migrasi atau perubahan data/skema.

UI menyediakan pemilih schema, membaca diagram tersimpan yang cocok dengan schema itu, lalu menggambar tabel dan relasi pada kanvas SVG. Definisi Mermaid ERD dan JSON didukung. Pengguna dapat mencari atau memilih tabel untuk melihat rincian, memindahkan kartu, menggeser kanvas, dan mengatur zoom. Posisi kartu disimpan lokal di browser secara terpisah untuk tiap schema.

## Struktur proyek

- `api/schema.go`: entrypoint fungsi Go Vercel.
- `internal/erd/handler.go`: koneksi Neon, query metadata, serialisasi skema.
- `cmd/devserver/main.go`: server preview lokal.
- `public/`: antarmuka kanvas dan inspector.
- `go.mod`: dependensi Go.
- `vercel.json` dan `Dockerfile`: konfigurasi hosting.

## Arah visual

Gaya yang dipertimbangkan: editor skematik editorial (probabilitas 0,06); dashboard terminal hijau (0,04); kanvas blueprint biru (0,03). Dipilih editor skematik editorial: latar hangat terang, panel navigasi gelap, garis foreign key tipis, dan kartu tabel dengan penanda primary key. Kanvas lebar memakai daftar tabel samping dan inspector kontekstual. Interaksi berfokus pada penjelajahan: seret tabel, zoom, dan pencarian; aplikasi tidak mengubah schema Neon. Tipografi memakai sans-serif netral untuk UI dan monospace untuk nama kolom serta tipe data. Identitas ERD Studio adalah penjelajah skema yang ringkas, jelas, dan baca-saja.
