# ERD Studio

## Implementasi

ERD Studio memakai Go untuk API dan preview lokal, serta HTML, CSS, dan JavaScript tanpa bundler untuk antarmuka. Vercel Functions menangani `/api/diagrams`; `cmd/devserver` menjalankan API dan menyajikan aset statis pada port lokal. Koneksi Neon memakai secret `NEON_DATABASE_URL`; rahasia hanya dibaca server-side. Driver PostgreSQL adalah `pgx`.

API membaca baris dari `tools.erd_diagram` sebagai JSON, lalu menormalkan nama, data ERD, dan identifier dari nama kolom umum. Penyimpanan memakai metadata katalog Postgres untuk mengenali kolom primary key dan kolom JSON diagram. Aplikasi menampilkan pesan yang menjelaskan kondisi bila tabel atau kolom diagram tidak cocok; tidak ada migrasi atau perubahan skema otomatis.

Antarmuka menyediakan daftar diagram, kanvas SVG yang dapat digeser dan diperbesar, pemindahan entitas, pengeditan atribut, pembuatan relasi, penyimpanan, dan ekspor JSON. Struktur data asli dipertahankan ketika memungkinkan dengan menerima alias `entities`/`tables` dan `relationships`/`relations`/`edges`.

## Struktur proyek

- `api/diagrams.go`: entrypoint fungsi Go Vercel.
- `internal/erd`: akses PostgreSQL, normalisasi data, API handler, dan validasi.
- `cmd/devserver/main.go`: server lokal untuk preview.
- `public/`: antarmuka statis.
- `go.mod`: dependensi Go.
- `vercel.json`: preset Go dan pengaturan deployment.

## Arah visual

Gaya: editor skematik editorial (probabilitas 0,06); dashboard terminal hijau (0,04); kanvas blueprint biru (0,03). Dipilih gaya editor skematik editorial: latar hangat terang, panel navigasi gelap, garis relasi tipis, dan kartu tabel dengan aksen warna untuk primary key dan foreign key. Tata letak mengutamakan kanvas lebar dengan daftar diagram samping dan toolbar kontekstual. Interaksi terasa langsung: seret entitas, zoom bertahap, dan perubahan disimpan hanya saat tombol Simpan dipilih. Tipografi memakai sans-serif netral untuk UI dan monospace untuk tipe/kolom. Identitas ERD Studio: editor skema yang ringkas, fokus, dan dapat dipahami.
