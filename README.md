# Sagara Booking API

> Proyek ini adalah _submission_ untuk _Take Home Test_ Posisi Backend Engineer Intern di PT Sagara Asia Teknologi (MagangHub 2.0).

Ini adalah RESTful API untuk sistem _booking_ lapangan olahraga. API ini dibuat menggunakan **Go (Fiber)** dan **PostgreSQL**, serta sepenuhnya berjalan di dalam **Docker**.

## ✨ Fitur Utama

Proyek ini mencakup semua fungsionalitas yang diminta, ditambah beberapa _best practice_ untuk _production-grade app_.

- **Autentikasi:** Sistem registrasi dan _login_ berbasis **JWT** (JSON Web Token).
- **Role Management:** _Middleware_ untuk membedakan _endpoint_ publik, _endpoint_ khusus pengguna (`user`), dan _endpoint_ khusus administrator (`admin`).
- **Manajemen Lapangan:** _Endpoint_ CRUD (Create, Read, Update, Delete) khusus **admin** untuk mengelola data lapangan.
- **Logika Booking Inti:** _Endpoint_ untuk membuat pesanan (`booking`).
- **Anti-Bentrok:** Logika _database query_ yang canggih untuk **mencegah _double-booking_** atau jadwal yang tumpang tindih.
- **Bonus Payment:** _Endpoint_ _mock payment_ untuk mengubah status _booking_ dari `pending` menjadi `paid`.
- **Dokumentasi API:** Dokumentasi **Swagger (OpenAPI)** yang interaktif dan dibuat secara otomatis.
- **Keamanan (Rate Limit):** _Middleware_ **Rate Limiter** global (10 permintaan/10 detik per IP) untuk mencegah _abuse_.
- **Concurrency:** Penggunaan **Goroutine** untuk tugas _non-blocking_ (simulasi kirim email selamat datang dan invoice lunas).

## 🛠️ Tumpukan Teknologi (Tech Stack)

- **Bahasa:** **Go** (v1.23)
- **Framework:** **Fiber** (v2)
- **Database:** **PostgreSQL**
- **ORM:** **GORM**
- **Containerization:** **Docker** & **Docker Compose**
- **Konfigurasi:** **Viper** (untuk `.env`)
- **Dokumentasi:** **Swagger** (`swaggo`)
- **Hot Reload:** **Air** (untuk _development_)
- **Keamanan:** **JWT**, **Bcrypt**, **Rate Limiter**

## 🚀 Cara Menjalankan Proyek

Proyek ini dirancang untuk berjalan 100% di dalam Docker. Kamu tidak perlu meng-install Go atau Postgres di mesin lokalmu.

### 1. Prasyarat

- **Docker** & **Docker Compose** terinstal.

### 2. Langkah-langkah

1.  **Clone Repositori**

    ```bash
    git clone https://[dimasrizkyfebrian]/sagara-booking-api.git
    cd sagara-booking-api
    ```

2.  **Buat File `.env`**
    Buat file bernama `.env` di _root_ proyek dan salin konten di bawah ini.
    _(Penting: Ganti `JWT_SECRET` dan `DB_PASSWORD` dengan nilai amanmu sendiri)_.

    ```ini
    # .env

    # --- App Configuration ---
    APP_PORT=8080

    # --- JWT Configuration ---
    # Ganti dengan string acak yang SANGAT KUAT
    JWT_SECRET=hPV0ym8YAGYhdOoJA9RETdz8J3jvX9uNKBqF8uWuhLdTLs8vlfYu9HTDkE/VAJ/TYFd/WPPtf2pcurU577tJVg=

    # --- Database Configuration (PostgreSQL) ---
    # Kredensial ini akan dipakai oleh Docker Compose untuk membuat DB
    DB_HOST=db
    DB_PORT=5432
    DB_USER=postgres
    DB_PASSWORD=1Ce6ffa42a511
    DB_NAME=sagara_booking_db
    ```

3.  **Jalankan Docker Compose**
    Perintah ini akan membangun _image_ Go, mengunduh _image_ Postgres, dan menjalankan kedua kontainer.

    ```bash
    docker-compose up --build
    ```

    _(Gunakan `docker-compose up -d` untuk menjalankan di background)_.

4.  **Selesai!**
    - API kamu sekarang berjalan di `http://localhost:8080`
    - Database dapat diakses dari luar (misal: DBeaver/Tableplus) di `localhost:5433`

## 📖 Dokumentasi API (Swagger)

Semua _endpoint_ didokumentasikan sepenuhnya menggunakan Swagger.

Setelah proyek berjalan, buka browser dan akses:
**`http://localhost:8080/swagger/index.html`**

Anda dapat menguji semua _endpoint_, termasuk _endpoint_ yang memerlukan otorisasi (JWT), langsung dari halaman Swagger.

---

### Koleksi API (Postman / Thunderclient)

Sebagai alternatif, Anda dapat mengimpor _file_ `swagger.json` (terletak di direktori `/docs`) ke _tool_ API favorit Anda.

File yang diminta dalam _requirements_ tes (`Postman Collection`) bisa didapatkan dari `docs/swagger.json`.
