package main

import (
	"fmt"
	"sort"
	"time"
)

type Produk struct {
	Nama  string
	Harga int
}

func main() {
	list := []Produk{
		{Nama: "Alok", Harga: 10},
		{Nama: "Kola", Harga: 20},
	}

	sort.Slice(list, func(i, j int) bool {
		return list[i].Harga < list[j].Harga
	})

	fmt.Println(list)

	sekarang := time.Now()

	tgl, err := time.Parse("2006-01-02", "2026-12-25")
	if err != nil {
		fmt.Println("Tanggal salah:", err)
		return
	}

	fmt.Println(tgl.Format("02 Jan 2006")) // "25 Dec 2026"
	fmt.Println(tgl.After(sekarang))      // true kalau tanggal itu sudah lewat
	fmt.Println(sekarang)
}
