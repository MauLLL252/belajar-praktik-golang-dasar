package main

import "fmt"

func main() {
	// Variadic Function
	pesananMeja2 := []int{15000, 25000, 10000}

	fmt.Println("Meja 1:", hitungTotal(10000, 12000, 20000))
	fmt.Println("Meja 2:", hitungTotal(pesananMeja2...))
}

func hitungTotal(hargaMenu ...int) int {
	total := 0

	for _, harga := range hargaMenu {
		total += harga
	}
	return total
}
