# Toko Mini API

REST API sederhana untuk toko mini, dibangun dengan **Go** dan **PostgreSQL**.

Aturan yang dijaga: **pesanan mengurangi stok, dan pesanan yang melebihi stok ditolak** — termasuk ketika beberapa permintaan datang bersamaan.

## Endpoint

| Method | Path           | Keterangan                          | Status yang mungkin   |
|--------|----------------|-------------------------------------|-----------------------|
| GET    | `/products`    | Daftar semua produk beserta stoknya | 200                   |
| POST   | `/orders`      | Membuat pesanan dan mengurangi stok | 201, 400, 404, 409    |
| GET    | `/orders/{id}` | Detail satu pesanan                 | 200, 400, 404         |

Body untuk `POST /orders`:

```json
{ "product_id": 1, "quantity": 2 }
```

- `400`: body tidak valid, atau `quantity`/`product_id` ≤ 0
- `404`: produk (saat POST) atau pesanan (saat GET) tidak ditemukan
- `409`: jumlah pesanan melebihi stok

## Struktur proyek

```
cmd/api/main.go                 titik masuk: koneksi DB, merakit lapisan, menjalankan server
internal/model/                 struct Product, Order, CreateOrderRequest
internal/handler/               lapisan HTTP: parsing request, error -> kode status
internal/service/               aturan bisnis (cek stok, transaksi)
internal/repository/            akses database (semua SQL ada di sini)
db/init/001_schema.sql          tabel products dan orders
db/init/002_seed.sql            data contoh produk
docker-compose.yml              PostgreSQL 16
```

Alur pemanggilan: `handler → service → repository → PostgreSQL`.

## Cara menjalankan

Prasyarat: Go 1.27 atau lebih baru (sesuai `go.mod`), dan Docker (Docker Desktop).

```bash
# 1. Jalankan PostgreSQL. Skema dan data contoh dibuat otomatis saat pertama kali.
docker compose up -d

# 2. Jalankan API (default di http://localhost:8080)
go run ./cmd/api
```

Konfigurasi lewat environment variable (opsional):

| Variabel       | Default                                                          |
|----------------|------------------------------------------------------------------|
| `DATABASE_URL` | `postgres://toko:toko@localhost:5432/toko_mini?sslmode=disable`  |
| `ADDR`         | `:8080`                                                          |

Reset database ke data awal:

```bash
docker compose down -v
docker compose up -d
```

## Contoh pengujian dengan curl

```bash
# Daftar produk
curl http://localhost:8080/products

# 201 - pesanan berhasil
curl -i -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"product_id":1,"quantity":3}'

# 200 - lihat pesanan
curl -i http://localhost:8080/orders/1

# 404 - pesanan tidak ditemukan
curl -i http://localhost:8080/orders/999

# 409 - melebihi stok (stok Penghapus = 5)
curl -i -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"product_id":3,"quantity":10}'
```

> Di PowerShell, pakai `curl.exe` dan tulis body sebagai `'{\"product_id\":1,\"quantity\":3}'`.

Lihat isi database:

```bash
docker exec -it toko-mini-db psql -U toko -d toko_mini -c "SELECT * FROM products;" -c "SELECT * FROM orders;"
```

## Bagaimana aturan dijaga saat ada permintaan bersamaan

Masalahnya: jika dua permintaan membaca stok `1` pada saat yang sama, keduanya bisa menganggap stok cukup, lalu sama-sama mengurangi stok. Hasilnya dua pesanan lolos dan stok menjadi `-1`.

Solusi di [`internal/service/order_service.go`](internal/service/order_service.go):

1. **Transaksi.** Mengunci produk, mengecek stok, mengurangi stok, dan menyimpan pesanan semuanya terjadi dalam satu transaksi. Jika satu langkah gagal, semuanya di-rollback, sehingga tidak ada stok yang berkurang tanpa pesanan, atau pesanan tanpa pengurangan stok.
2. **Penguncian baris (`SELECT ... FOR UPDATE`).** Saat transaksi pertama membaca produk, baris itu dikunci. Transaksi kedua yang meminta produk yang sama harus **menunggu** sampai transaksi pertama selesai (COMMIT), baru kemudian membaca stok yang sudah diperbarui. Produk lain tidak ikut terkunci.
3. **`CHECK (stock >= 0)` di database.** Ini lapisan pengaman terakhir: jika suatu saat ada bug di kode, PostgreSQL tetap menolak stok negatif.

Hasil pengujian: 10 permintaan bersamaan untuk produk dengan stok 1 menghasilkan tepat **1× 201** dan **9× 409**, dengan stok akhir 0.

Contoh uji bersamaan di bash:

```bash
for i in $(seq 1 10); do
  curl -s -o /dev/null -w "%{http_code}\n" -X POST http://localhost:8080/orders \
    -H "Content-Type: application/json" -d '{"product_id":4,"quantity":1}' &
done; wait
```
