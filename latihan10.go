package main

import "fmt"

type Produk struct {
	Nama        string
	Harga, Stok int
}

func (p Produk) Info() {
	fmt.Println("Nama:", p.Nama, "| Harga:", p.Harga, "| Stok", p.Stok)
}

func (p Produk) nilaiTotal() int {
	return p.Harga * p.Stok
}

func main() {
	produk1 := Produk{"Kopi Hitam", 15000, 10}
	produk2 := Produk{Nama: "Roti Bakar", Harga: 20000, Stok: 5}

	produk1.Info()
	fmt.Println("Total nilai stok:", produk1.nilaiTotal())
	produk2.Info()
	fmt.Println("Total nilai stok:", produk2.nilaiTotal())

}
