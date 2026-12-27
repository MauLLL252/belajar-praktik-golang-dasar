package main

import (
	"fmt"
)

func main() {
	// Skenario 1
	hitungHargaAkhir("Matcha", 25000, diskonMember)

	// Skenario 2
	hitungHargaAkhir("Kopi Susu", 20000, func(i int) int {
		if i >= 20000 {
			return 5000
		}
		return 0
	})
}

func hitungHargaAkhir(namaMenu string, harga int, hitungDiskon func(int) int) {
	potongan := hitungDiskon(harga)
	hargaAkhir := harga - potongan
	fmt.Println("Menu:", namaMenu, "| Harga:", harga, "| Diskon:", potongan, "| Bayar:", hargaAkhir)
}

func diskonMember(harga int) int {
	return harga * 10 / 100
}
