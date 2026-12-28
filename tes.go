package main

import "fmt"

type InvalidErr struct{ Nilai int }

func (e *InvalidErr) Error() string {
	return fmt.Sprintf("nilai invalid: %d", e.Nilai)
}

func cek(n int) error {
	if n <= 0 {
		return &InvalidErr{Nilai: n}
	}
	return nil
}

func main() {
	if err := cek(0); err != nil{
		fmt.Println("Gagal:", err.Error())
	}
}