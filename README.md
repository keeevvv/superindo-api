# SuperIndo API Documentation coding test

## 🚀 Cara Menjalankan Aplikasi

### 1. Menggunakan Docker

Metode ini paling efisien karena Docker akan menyiapkan container untuk Aplikasi Go, PostgreSQL, dan Redis secara otomatis.

**Langkah-langkah:**

1. Pastikan Docker dan Docker Compose sudah terinstal di mesin Anda.
2. Jalankan perintah berikut di root direktori project:
   ```bash
   docker compose up --build
   ```
3. API akan tersedia di: `http://localhost:8080`
4. Untuk menghentikan layanan:
   ```bash
   docker compose down
   *(Gunakan `docker compose down -v` jika ingin menghapus seluruh data database).*
   ```

---

### 2. Menggunakan Docker

Gunakan metode ini jika Anda ingin menjalankan aplikasi langsung di sistem operasi lokal Anda.

**Langkah-langkah:**

1. Buat database di PostgreSQL dengan nama `superindo_db`.
2. Sesuaikan konfigurasi di file `.env`. Ubah `DB_HOST` dan `REDIS_HOST` menjadi `localhost`.
   ```env
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=password_anda
   DB_NAME=superindo_db
   REDIS_HOST=localhost
   REDIS_PORT=6379
   ```
3. Download seluruh dependency:
   ```bash
    go mod download
   ```
4. jalankan aplikassi:
   ```bash
    go run main.go
   ```

---

## Base URL

Local development: `http://localhost:8080`

---

## 1. Get Products

Mengambil daftar produk. Endpoint ini mendukung fitur filter, sorting, dan menggunakan cache Redis.

- **Method:** `GET`
- **Endpoint:** `/products`

### Query Parameters

| Parameter | Type   | Description                                      | Valid Values                          | Default   |
| --------- | ------ | ------------------------------------------------ | ------------------------------------- | --------- |
| `name`    | string | Memfilter produk berdasarkan nama                | Bebas                                 | Tidak ada |
| `type`    | string | Memfilter produk berdasarkan tipe tertentu       | `Sayuran`, `Protein`, `Buah`, `Snack` | Tidak ada |
| `sort_by` | string | Field yang digunakan untuk sorting               | `name`, `price`, `date`               | `date`    |
| `order`   | string | Mengurutkan data secara ascending dan descending | `asc`, `desc`                         | `asc`     |

### Contoh request

```http
GET /products?name=ayam&type=Protein&sort_by=price&order=desc
```

### Response

```json
[
  {
    "id": 1,
    "name": "Ayam Broiler",
    "type": "Protein",
    "price": 35000,
    "created_at": "2026-05-15T12:00:00Z"
  }
]
```

---

## 2. Create Product

Menambahkan produk baru ke database. Endpoint ini akan menghapus cache produk yang lama.

- **Method:** `POST`
- **Endpoint:** `/products`

### Request Body (JSON)

| Field   | Type   | Description     | Validation                                        |
| ------- | ------ | --------------- | ------------------------------------------------- |
| `name`  | string | Nama produk     | tidak bisa kosong                                 |
| `type`  | string | kategori produk | harus: `Sayuran`, `Protein`, `Buah`, atau `Snack` |
| `price` | number | harga produk    | harus > 0                                         |

### Contoh Request

```http
POST /products
Content-Type: application/json

{
  "name": "Ayam Broiler",
  "type": "Protein",
  "price": 35000
}
```

### Responses

#### Success (201 Created)

```json
{
  "message": "Produk berhasil ditambahkan"
}
```

#### Bad Request (400)

```json
{
  "error": "Tipe produk tidak valid"
}
```

_(Error lain yang mungkin muncul "Nama produk tidak boleh kosong", "Harga produk harus lebih besar dari nol", atau "Data tidak valid" sesuai dengan input yang tidak valid)._
