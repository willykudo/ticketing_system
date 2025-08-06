System Design Overview

Tujuan Sistem

Melayani transaksi tiket transportasi publik 24 jam dengan metode pembayaran menggunakan kartu prepaid dan sistem yang dapat bekerja dalam kondisi online maupun offline.

Komponen:
5 Terminal (A–E)
Masing-masing terminal memiliki 1 atau lebih gate/gerbang
Gate memiliki scanner kartu & koneksi ke server (jika tersedia)
Server pusat menyimpan data terminal, kartu, transaksi
Online Mode (Ada Internet)
Pengguna tap kartu di gate (check-in)
Gate mengirim data ke server pusat
Server mencatat checkin_terminal_id, waktu, dan kartu
Saat check-out, server menghitung tarif & memotong saldo
Transaksi disimpan ke database & saldo diperbarui

Offline Mode (Tanpa Internet)
Gate menyimpan salinan data kartu & saldo lokal
Transaksi dicatat lokal saat check-in & check-out
Saldo dipotong langsung dari kartu (jika memungkinkan)
Data disimpan lokal dan disinkronisasi saat koneksi pulih

Setup & Installation

1. Clone Project

git clone https://github.com/willykudo/ticketing-system.git
cd ticketing-system

2. Setup Environment File

Buat file .env berdasarkan template berikut:

cp .env.example .env

Isi .env sesuai konfigurasi PostgreSQL kamu:

3. Install Dependencies

go mod tidy

4. Jalankan Server

go run main.go

Server akan berjalan di http://localhost:8080

untuk testing link postman : https://solar-station-639031.postman.co/workspace/My-Workspace~8d7c9d61-3f9d-4334-8ea6-2ee5ac75eee3/collection/19828195-12a7e311-6204-4ec6-9386-5f94282b6fcb?action=share&creator=19828195
