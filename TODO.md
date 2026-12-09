# TODO

- [x] Pemilih schema — UI menampilkan schema non-sistem yang tersedia dan memuat data sesuai schema pilihan.
- [x] Introspeksi schema — endpoint Go membaca seluruh tabel dasar pada schema yang dipilih melalui katalog PostgreSQL.
- [x] Metadata kolom — respons mencakup tipe, nullability, default, primary key, dan komentar kolom.
- [x] Foreign key — API menemukan relasi foreign key antar-tabel pada schema `tools`.
- [x] Kanvas ERD — UI menggambar tabel dan relasi, mendukung pencarian, pemilihan tabel, drag, pan, dan zoom.
- [x] Baca-saja — tidak ada DDL, perubahan skema, atau pembacaan record aplikasi; posisi tampilan disimpan lokal di browser.
- [x] Kredensial — URL Neon tetap di server melalui secret `NEON_DATABASE_URL`.
