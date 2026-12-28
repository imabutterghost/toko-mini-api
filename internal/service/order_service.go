// Package service berisi aturan bisnis. Tidak tahu soal HTTP, tidak menulis SQL.
package service

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"toko-mini-api/internal/model"
	"toko-mini-api/internal/repository"
)

// Error bisnis. Handler menerjemahkannya menjadi kode status HTTP.
var (
	ErrInvalidInput      = errors.New("input tidak valid")
	ErrProductNotFound   = errors.New("produk tidak ditemukan")
	ErrOrderNotFound     = errors.New("pesanan tidak ditemukan")
	ErrInsufficientStock = errors.New("stok tidak mencukupi")
)

type Service struct {
	repo *repository.Repository
}

func New(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListProducts(ctx context.Context) ([]model.Product, error) {
	return s.repo.ListProducts(ctx)
}

func (s *Service) GetOrder(ctx context.Context, id int64) (model.Order, error) {
	o, err := s.repo.GetOrder(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return o, ErrOrderNotFound
	}
	return o, err
}

// CreateOrder menjaga aturan: "pesanan mengurangi stok, pesanan yang melebihi stok ditolak".
//
// Semua langkah berada dalam SATU transaksi:
//  1. kunci baris produk (SELECT ... FOR UPDATE)
//  2. cek stok cukup
//  3. kurangi stok
//  4. simpan pesanan
//
// Jika dua permintaan datang bersamaan untuk produk yang sama, permintaan kedua
// tertahan di langkah 1 sampai transaksi pertama COMMIT, lalu membaca stok yang
// sudah dikurangi. Jadi tidak mungkin dua pesanan sama-sama lolos dengan stok lama.
func (s *Service) CreateOrder(ctx context.Context, req model.CreateOrderRequest) (model.Order, error) {
	if req.ProductID <= 0 || req.Quantity <= 0 {
		return model.Order{}, ErrInvalidInput
	}

	var order model.Order
	err := s.repo.WithTx(ctx, func(tx pgx.Tx) error {
		product, err := s.repo.GetProductForUpdate(ctx, tx, req.ProductID)
		if errors.Is(err, repository.ErrNotFound) {
			return ErrProductNotFound
		}
		if err != nil {
			return err
		}

		if req.Quantity > product.Stock {
			return ErrInsufficientStock
		}

		if err := s.repo.DecreaseStock(ctx, tx, product.ID, req.Quantity); err != nil {
			return err
		}

		order, err = s.repo.InsertOrder(ctx, tx, model.Order{
			ProductID:  product.ID,
			Quantity:   req.Quantity,
			TotalPrice: product.Price * int64(req.Quantity),
		})
		return err
	})
	return order, err
}
