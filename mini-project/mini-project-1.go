package main

import (
	"fmt"
	
)

/*
Mini Project: Kalkulator Estimasi & Kelayakan Promo Pesanan
Kamu diminta membuat satu program di dalam fungsi main() untuk menghitung rincian biaya satu transaksi pesanan serta mengecek kelayakan promo menggunakan ekspresi boolean.
*/

func main() {

	// Custom Type
	type rupiah int

	// 1. Bikin konstanta dan variable menu
	const NamaAplikasi string = "Kalkulator Estimasi & Kelayakan Promo Pesanan"
	const BiayaLayanan rupiah = 2500
	const Pajak = 0.11
	var namaBarang string = "Permen"
	var hargaBarang rupiah = 3500 // misal per item
	var jumlahBarang  rupiah= 4 // misal ada 4 pcs
	var namaPembeli = "Maulana Riski"
	// 2. Hitung subtotal
	var subtotal = hargaBarang * jumlahBarang + BiayaLayanan 
	var konversiPajak = float64(subtotal) * Pajak
	var totalAkhir = konversiPajak + float64(subtotal)
	// 3. Cek syarat promo (true/false)
	var isMember = true
	var isGetPromo = subtotal >= 10000 && isMember
	// 4. Print hasilnya
	fmt.Println(NamaAplikasi)
	fmt.Println("Rincian Pesanan")
	fmt.Println("Nama Pembeli:", namaPembeli)
	fmt.Println("Nama Barang:", namaBarang)
	fmt.Println("harga Barang Per Item: Rp", hargaBarang)
	fmt.Println("Jumlah yang dibeli:", jumlahBarang)
	fmt.Println("Apakah Member?", isMember)
	fmt.Println("Apakah mendapatkan diskon?", isGetPromo)
	fmt.Println("Total Bayar tanpa Pajak: Rp", subtotal)
	fmt.Println("Total Bayar dengan Pajak: Rp", totalAkhir)
}