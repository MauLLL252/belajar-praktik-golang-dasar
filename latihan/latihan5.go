package main

import "fmt"

func main() {
	daftarHarga := map[string]int{
		"Es Teh":   10000,
		"Mie Ayam": 12000,
		"Matcha":   20000,
	}

	menuDicari := "Alok Gaming"
	menuDicari = "Es Teh"

	// Mengecek Menu
	harga, ada := cekHarga(daftarHarga, menuDicari)

	if ada {
		pajak := hitungPajak(harga)
		fmt.Println("Harga:", harga)
		fmt.Println("Pajak:", pajak)
		fmt.Println("Total Bayar:", harga+pajak)
	} else {
		fmt.Println("Maaf, menu", menuDicari, "tidak tersedia")
	}
}

func hitungPajak(subtotal int) int {
	return subtotal * 11 / 100
}

func cekHarga(daftar map[string]int, menu string) (int, bool) {
	harga, ada := daftar[menu]

	if ada {
		return harga, ada
	} else {
		return 0, false
	}

}
