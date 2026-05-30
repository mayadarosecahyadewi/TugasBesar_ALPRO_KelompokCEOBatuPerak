# Aplikasi Manajemen dan Tracking Kegiatan Freelance

CLI interaktif untuk mencatat, mengelola, mencari, mengurutkan, dan membuat ringkasan proyek freelance.

## Cara Menjalankan

```bash
go run .
```

Data proyek disimpan otomatis ke file `projects.json`.

## Kontrol

- `Up/Down` atau `k/j`: pindah pilihan.
- `Enter`: pilih menu, buka detail, atau submit form.
- `Esc`: kembali ke layar sebelumnya.
- `q` atau `Ctrl+C`: keluar dari aplikasi.
- `PgUp/PgDown`: scroll lebih cepat pada list/laporan.
- Pada search screen, langsung ketik untuk memfilter daftar proyek.
- Deadline di form hanya menerima angka dan otomatis diformat menjadi `YYYY-MM-DD`.
- Bayaran di form hanya menerima angka dan ditampilkan sebagai format Rupiah.

## Fitur

- Tambah, lihat, ubah, dan hapus proyek freelance.
- Update status proyek: `sedang dikerjakan`, `selesai`, atau `pending`.
- Cari proyek berdasarkan nama proyek atau nama klien menggunakan Sequential Search.
- Cari proyek berdasarkan nama proyek lengkap atau nama klien lengkap menggunakan Binary Search.
- Urutkan proyek berdasarkan deadline menggunakan Selection Sort.
- Urutkan proyek berdasarkan bayaran tertinggi menggunakan Insertion Sort.
- Tampilkan laporan proyek selesai dan proyek yang masih berjalan.

## Format Data Proyek

- Nama proyek
- Nama klien
- Deadline dengan format `YYYY-MM-DD`
- Bayaran berupa angka
- Status proyek
