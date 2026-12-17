package main

import "fmt"

func main() {

	// for loop
	totalPendapatan := 0

	for i := 1; i <= 4; i++ {
		harga := 0
		if i % 2 == 0 {
			harga = 20000
		} else {
			harga = 15000
		}
		totalPendapatan += harga
		// fmt.Println(i)
		fmt.Println("Antrean", i, "- Harga:", harga)
	}

	fmt.Println("Total Pendapatan:",totalPendapatan)
}