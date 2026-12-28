-- Tabel produk. CHECK (stock >= 0) adalah pengaman terakhir di level database:
-- apa pun yang terjadi di kode aplikasi, stok tidak akan pernah bisa negatif.
CREATE TABLE products (
    id         BIGSERIAL PRIMARY KEY,
    name       TEXT        NOT NULL,
    price      BIGINT      NOT NULL CHECK (price >= 0),   -- dalam rupiah
    stock      INTEGER     NOT NULL CHECK (stock >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Tabel pesanan. Satu pesanan = satu produk dengan jumlah tertentu.
CREATE TABLE orders (
    id          BIGSERIAL PRIMARY KEY,
    product_id  BIGINT      NOT NULL REFERENCES products (id),
    quantity    INTEGER     NOT NULL CHECK (quantity > 0),
    total_price BIGINT      NOT NULL CHECK (total_price >= 0),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_orders_product_id ON orders (product_id);
