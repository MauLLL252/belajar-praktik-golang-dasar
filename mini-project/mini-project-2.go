package main

import (
	"fmt"
)

func main() {
	/*
		Mini Project: Kasir Batch Pesanan Kedai Kopi
	Kamu diminta membuat satu program di dalam main() untuk memproses daftar pesanan pelanggan dari Slice, menghitung harga & diskon otomatis, lalu menampilkan struk per item sekaligus total pendapatan.
	*/

	// 1.Siapkan Konstanta & Custom Type
	type Rupiah int
	const NamaKedai string = "Titik Kopi"
	const BatasDiskon = 50000
	fmt.Println("Welcome To", NamaKedai)
	fmt.Println("Daftar Pesanan")
	// 2. Buat daftar pesanan pakai slice
	pesanan := []string{"Espresso", "Kopi Susu", "Matcha"}
	pesanan = append(pesanan, "Americano", "Latte")

	// 3. Proses Setiap Pesanan
	var subtotal Rupiah = 0

	for i, menu := range pesanan {
		var harga Rupiah = 0
		switch menu {
		case "Espresso":
			harga = 15000
		case "Kopi Susu":
			harga = 20000
		case "Matcha":
			harga = 25000
		default:
			harga = 18000
		}
		fmt.Println("No Urut:", i+1, menu, ", Harga:", harga)
		subtotal += harga
	}
	// fmt.Println(subtotal)

	// 4. Hitung Diskon
	var diskon Rupiah = 0
	isMember := true

	if isMember && subtotal >= BatasDiskon {
		diskon = Rupiah(float64(subtotal) * 0.10)
	}

	totalBayar := subtotal - diskon

	// 5. Cetak Rekap Struk
	fmt.Println("Total Pesanan", len(pesanan))
	fmt.Println("SubTotal Biaya:", subtotal)
	fmt.Println("Diskon yg didapatkan:", diskon)
	fmt.Println("Total Bayar", totalBayar)

}
	