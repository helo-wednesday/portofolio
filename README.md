# Landing Page Toko Baju dengan Go

Landing page penjualan baju dibuat menggunakan bahasa pemrograman Go (Golang) dengan HTML template dan CSS styling.

## Fitur

- Tampilan responsif untuk berbagai ukuran layar
- Daftar produk baju dengan harga dan deskripsi
- Navigasi yang mudah
- Desain modern dan menarik

## Struktur Aplikasi

```
/workspace/
├── main.go          # File utama aplikasi Go
├── images/          # Folder untuk menyimpan gambar produk
│   ├── hero-bg.jpg
│   ├── kemeja.jpg
│   ├── kaos.jpg
│   ├── jaket.jpg
│   └── jeans.jpg
└── README.md        # File dokumentasi ini
```

## Cara Menjalankan

1. Pastikan Go sudah terinstall di sistem Anda
2. Jalankan perintah berikut di terminal:

```bash
go run main.go
```

3. Buka browser dan akses `http://localhost:8080`

## Deskripsi

Aplikasi ini menampilkan halaman depan toko online yang menampilkan berbagai produk baju seperti kemeja formal, kaos santai, jaket hoodie, dan celana jeans. Setiap produk memiliki nama, harga, deskripsi, dan gambar.

## Teknologi yang Digunakan

- Go (Golang)
- HTML
- CSS
- Go Template
- HTTP Server