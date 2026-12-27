package main

import "fmt"

type Pembayaran interface {
	Bayar(jumlah int) string
}

type Tunai struct{}
type EWallet struct {
	Nama string
}

func (t Tunai) Bayar(jumlah int) string {
	return fmt.Sprintf("Pembayaran tunai Rp%d Berhasil", jumlah)
}
func (e EWallet) Bayar(jumlah int) string {
	return "Pembayaran via " + e.Nama + " Berhasil"
}

func prosesPembayaran(p Pembayaran, total int) {
	fmt.Println(p.Bayar(total))
}

func main() {
	tunai := Tunai{}
	ewallet := EWallet{Nama: "GoPay"}

	prosesPembayaran(tunai, 50000)
	prosesPembayaran(ewallet, 50000)
}