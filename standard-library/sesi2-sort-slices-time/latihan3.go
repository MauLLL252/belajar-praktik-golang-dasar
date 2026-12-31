package main

import (
	"fmt"
	"sort"
)

type Menu struct {
	Nama  string
	Harga int
}

func main() {
	daftarMenu := []Menu{
		{Nama: "Ramen", Harga: 35000},
		{Nama: "Es Teh", Harga: 8000},
		{Nama: "Kopi Susu", Harga: 20000},
	}

	sort.Slice(daftarMenu, func(i, j int) bool {
		return daftarMenu[i].Harga > daftarMenu[j].Harga
	})

	fmt.Println(daftarMenu)
}