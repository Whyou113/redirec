# Redirect App

Aplikasi web sederhana menggunakan Go yang menampilkan halaman dengan thumbnail konten dewasa dan melakukan redirect otomatis.

## Fitur

- Halaman redirect dengan desain modern
- Thumbnail konten dewasa (18+)
- Countdown timer 5 detik untuk redirect otomatis
- Tombol untuk redirect manual
- Efek visual interaktif

## Cara Menjalankan

1. Pastikan Go sudah terinstall (versi 1.22.2 atau lebih baru)
2. Jalankan aplikasi:
   ```bash
   go run main.go
   ```
3. Buka browser dan kunjungi: `http://localhost:8080`

## Konfigurasi

- Port default: 8080
- Untuk mengubah port, set environment variable `PORT`:
  ```bash
  PORT=3000 go run main.go
  ```

## Target Redirect

Aplikasi akan redirect ke:
`https://greaterjoke.com/y071kp60?key=b11183e175effe77a6686eb15ef01d8a`

## Endpoint

- `/` - Halaman utama dengan thumbnail dan countdown
- `/redirect` - Direct redirect tanpa halaman perantara

## Peringatan

⚠️ Aplikasi ini menampilkan peringatan konten dewasa (18+) sesuai permintaan.
