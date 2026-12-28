// Package repository adalah satu-satunya lapisan yang menulis SQL.
// Lapisan lain tidak perlu tahu bahwa datanya disimpan di PostgreSQL.
package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"toko-mini-api/internal/model"
)

// ErrNotFound dikembalikan bila baris yang dicari tidak ada.
var ErrNotFound = errors.New("data tidak ditemukan")

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// WithTx menjalankan fn di dalam satu transaksi.
// Jika fn mengembalikan error, semua perubahan dibatalkan (ROLLBACK).
func (r *Repository) WithTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	// Rollback setelah Commit berhasil tidak berpengaruh apa-apa, jadi aman di-defer.
	defer tx.Rollback(ctx)

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ---------- products ----------

func (r *Repository) ListProducts(ctx context.Context) ([]model.Product, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, price, stock, created_at FROM products ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	products := []model.Product{}
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Stock, &p.CreatedAt); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, rows.Err()
}

// GetProductForUpdate membaca produk sekaligus MENGUNCI barisnya (FOR UPDATE)
// sampai transaksi selesai. Transaksi lain yang ingin mengunci baris yang sama
// harus menunggu, sehingga dua pesanan tidak bisa membaca stok lama secara bersamaan.
// Wajib dipanggil dengan tx, bukan pool.
func (r *Repository) GetProductForUpdate(ctx context.Context, tx pgx.Tx, id int64) (model.Product, error) {
	var p model.Product
	err := tx.QueryRow(ctx,
		`SELECT id, name, price, stock, created_at
		   FROM products
		  WHERE id = $1
		    FOR UPDATE`, id).
		Scan(&p.ID, &p.Name, &p.Price, &p.Stock, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, err
}

func (r *Repository) DecreaseStock(ctx context.Context, tx pgx.Tx, productID int64, qty int) error {
	_, err := tx.Exec(ctx,
		`UPDATE products SET stock = stock - $1 WHERE id = $2`, qty, productID)
	return err
}

// ---------- orders ----------

func (r *Repository) InsertOrder(ctx context.Context, tx pgx.Tx, o model.Order) (model.Order, error) {
	err := tx.QueryRow(ctx,
		`INSERT INTO orders (product_id, quantity, total_price)
		 VALUES ($1, $2, $3)
		 RETURNING id, created_at`,
		o.ProductID, o.Quantity, o.TotalPrice).
		Scan(&o.ID, &o.CreatedAt)
	return o, err
}

func (r *Repository) GetOrder(ctx context.Context, id int64) (model.Order, error) {
	var o model.Order
	err := r.pool.QueryRow(ctx,
		`SELECT id, product_id, quantity, total_price, created_at
		   FROM orders WHERE id = $1`, id).
		Scan(&o.ID, &o.ProductID, &o.Quantity, &o.TotalPrice, &o.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return o, ErrNotFound
	}
	return o, err
}
