package main

import "fmt"

func main() {

	hasil1 := (hitungPangkat(2, 4))
	fmt.Println("2 pangkat 4 = ",hasil1)
	hasil2 := (hitungPangkat(3, 3))
	fmt.Println("3 pangkat 3 = ",hasil2)

}

func hitungPangkat(angka, pangkat int) int {
	if pangkat == 0 {
		return 1
	}
	
	return angka * hitungPangkat(angka, pangkat-1)
}