package main

import "fmt"

func cekInput(data any) {
	switch v := data.(type) {
	case nil:
		fmt.Println("Input Kosong")
	case string:
		fmt.Println("Input berupa teks: ", v)
	case int:
		fmt.Println("Input berupa angka: ", v)
	default:
		fmt.Println("Tipe input tidak dikenali")
	}
}

func main() {
	cekInput("Gopay")
	cekInput(50000)
	cekInput(nil)
	cekInput(true)
}