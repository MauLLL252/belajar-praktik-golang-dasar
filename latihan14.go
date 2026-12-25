package main

import "fmt"

type Produk struct {
	Nama  string
	Harga int
}

func berikanDiskon(p *Produk, potongan int) {
	p.Harga -= potongan
}

func main() {
	item1 := Produk{Nama: "Kopi Susu", Harga: 20000}

	fmt.Println("Harga sebelum diskon:",item1.Harga)
	berikanDiskon(&item1, 5000)
	fmt.Println("Harga setelah diskon:",item1.Harga)
}