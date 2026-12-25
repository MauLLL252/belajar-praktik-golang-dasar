package helper

import "fmt"

func init() {
	fmt.Println("Package helper siap digunakan!")
}

func Tambah(a, b int)  int{
	return a + b
}

func kurang(a, b int) int  {
	return a - b
}