package main

import "fmt"

func main() {
	// 1. Buat map
	daftarHarga := map[string]int{
		"Espresso":  15000,
		"Kopi Susu": 20000,
		"Matcha":    25000,
	}

	daftarHarga["Latte"] = 22000

	// 2. Create Slice
	pesanan := []string{"Espresso", "Matcha", "Cokelat"}

	// 3. cocokkan harga
	totalBayar := 0

	for _, menu := range pesanan {
		harga, ada := daftarHarga[menu]

		if ada {
			fmt.Println(menu, "-> Rp", harga)
			totalBayar += harga
		} else {
			fmt.Println(menu, "-> Maaf, menu tidak tersedia")
		}
	}
	fmt.Println("Total Bayar: Rp", totalBayar)

}
