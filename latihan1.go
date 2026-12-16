package main

import (
	"fmt"
)

func main() {
	// var isTrue = true
	// if isTrue == true {
	// 	fmt.Println(isTrue)
	// } else {
	// 	fmt.Println(false)
	// } 

	// switch {
	// case isTrue == false:
	// 	fmt.Println(false)
	// case true:
	// 	fmt.Println(false)
	// }

	// 1. siapkan var pesanan
	var namaMenu string = "Kopi Susu"
	var jumlah int = 2
	var isMember bool = true
	var hargaSatuan int = 0

	// 2. tentukan harga dengan switch
	switch namaMenu {
	case "Espresso" :
		hargaSatuan = 15000
	case "Kopi Susu":
		hargaSatuan = 20000
	default:
		hargaSatuan = 18000
	}

	// 3. Hitung diskon nyata dengan if-else
	subtotal := hargaSatuan * jumlah
	diskon := 0

	if isMember && subtotal >= 35000 {
		diskon = 5000
	} 

	totalBayar := subtotal - diskon
	fmt.Println("Nama Menu:",namaMenu)
	fmt.Println("Subtotal:",subtotal)
	fmt.Println("Diskon:",diskon)
	fmt.Println("Total Bayar:",totalBayar)

}