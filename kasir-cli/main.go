package main

import (
	"fmt"
	"kasir-cli/apperror"
	"kasir-cli/model"
	"kasir-cli/payment"
)

func ProsesTransaksi(p *model.Produk, qty int, metode payment.Pembayaran) error {
	total := p.HitungSubtotal(qty)
	err := p.KurangiStok(qty)
	if err != nil {
		return err
	}

	struk, err := metode.Bayar(total)
	if err != nil {
		p.Stok += qty
		return err
	}

	fmt.Printf("[SUKSES] %dx %s | %s\n", qty, p.Nama, struk)
	return nil
}

func tampilkanError(err error) {
	switch e := err.(type) {
	case *apperror.StokKurangError:
		fmt.Println("[GAGAL - STOK]", e.Error())
	case *apperror.SaldoKurangError:
		fmt.Println("[GAGAL - SALDO]", e.Error())
	default:
		fmt.Println("[GAGAL - INPUT]", e.Error())
	}
}

func main() {
	kopi := model.Produk{Nama: "Kopi Susu", Harga: 20000, Stok: 5}
	matcha := model.Produk{Nama: "Matcha Latte", Harga: 25000, Stok: 2}
	gopay := payment.EWallet{Nama: "Gopay", Saldo: 50000}
	tunaiPas := payment.Tunai{UangDiberikan: 100000}
	tunaiKurang := payment.Tunai{UangDiberikan: 10000}

	if err := ProsesTransaksi(&kopi, 2, &gopay); err != nil {
		tampilkanError(err)
	}
	if err := ProsesTransaksi(&matcha, 5, tunaiPas); err != nil {
		tampilkanError(err)
	}
	if err := ProsesTransaksi(&kopi, 1, tunaiKurang); err != nil {
		tampilkanError(err)
	}
	if err := ProsesTransaksi(&kopi, 0, &gopay); err != nil {
		tampilkanError(err)
	}

	if err := ProsesTransaksi(&matcha, 2, tunaiPas); err != nil {
		tampilkanError(err)
	}

	fmt.Println("--- Kondisi Akhir ---")
	fmt.Println("Stok Kopi Susu:", kopi.Stok)
	fmt.Println("Stok Matcha Latte:", matcha.Stok)
	fmt.Println("Saldo Gopay:", gopay.Saldo)
}
