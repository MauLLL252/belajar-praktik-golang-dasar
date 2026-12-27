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

func (p *Produk) tambahStok(jumlah int)  {
	p.Stok += jumlah
}

func main() {
	produk1 := Produk{"Kopi Hitam", 15000, 10}

	produk1.Info()
	produk1.tambahStok(5)
	produk1.Info()

}
