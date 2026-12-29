package main

import (
	"errors"
	"fmt"
)

func cekKuota(sisa int) (int, error) {
	if sisa <= 0 {
		return 0, errors.New("kuota habis atau tidak valid")
	} 
	return sisa, nil
}

func main()  {
	if kuota, err := cekKuota(50); err != nil{
		fmt.Println("Gagal:", err.Error())
	} else if kuota > 0 {
		fmt.Println("Aman, sisa kuota:", kuota)
	}

	if kuota, err := cekKuota(0); err != nil{
		fmt.Println("Gagal:", err.Error())
	} else if kuota > 0 {
		fmt.Println("Aman, sisa kuota:", kuota)
	}
}