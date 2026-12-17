package main

import (
	"fmt"
)

func main() {
	// menu := []string{"Ayam", "Bubur", "Ikan"}
	// fmt.Println(len(menu))

	// menu = append(menu, "Americano")
	// fmt.Println(menu)

	// for i, item := range menu {
	// 	fmt.Println(i+1, ".", item)
	// }
	// for _, item := range menu {
	// 	fmt.Println(item)
	// }

	// Latihan Slice

	// 1. Buat slice & tambah data
	pesanan := []int{15000, 20000, 18000}
	pesanan = append(pesanan, 25000)
	// 2. Jumlahkan semua isinya pakai for range
	totalBayar := 0

	for _, harga := range pesanan {
		totalBayar += harga
		// fmt.Println(harga)
	}

	// 3. Cetak
	fmt.Println("Item yg dibeli:", len(pesanan))
	fmt.Println("Total Bayar:", totalBayar)

}
