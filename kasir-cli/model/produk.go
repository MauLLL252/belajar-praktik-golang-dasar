package model

import (
	"errors"
	"kasir-cli/apperror"
)

type Produk struct {
	Nama        string
	Harga, Stok int
}

func (p Produk) HitungSubtotal(qty int) int {
	return p.Harga * qty
}

func (p *Produk) KurangiStok(qty int) error {
	if qty <= 0 {
		return errors.New("jumlah beli harus lebih dari 0")
	} else if qty > p.Stok {
		return &apperror.StokKurangError{NamaProduk: p.Nama, Diminta: qty, Tersedia: p.Stok}
	}

	p.Stok -= qty
	return nil
}
