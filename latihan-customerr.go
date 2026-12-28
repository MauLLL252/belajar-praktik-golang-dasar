package main

import "fmt"

type UmurError struct {
	Umur int
}

func (e *UmurError) Error() string {
	return fmt.Sprintf("umur %d tidak valid", e.Umur)
}

func cekUmur(umur int) error {
	if umur <= 0 {
		return &UmurError{Umur: umur}
	}
	return nil
}

// Cek Nilai Custom Err
type NilaiErr struct {
	Nilai int
}

func (e *NilaiErr) Error() string {
	return fmt.Sprintf("nilai %d di bawah kkm/salah", e.Nilai)
}

func cekNilai(nilai int) error {
	if nilai < 0 || nilai > 100 || nilai < 75 {
		return &NilaiErr{Nilai: nilai}
	}
	return nil
}

func main() {
	if err := cekUmur(-5); err != nil {
		fmt.Println("Gagal:", err.Error())
	}
	if err := cekUmur(0); err != nil {
		fmt.Println("Gagal:", err.Error())
	}

	if nilai := cekNilai(0); nilai != nil {
		fmt.Println("Gagal,", nilai.Error())
	}

	nilai := 100
	if err := cekNilai(nilai); err != nil {
		fmt.Println("Gagal,", err.Error())
	} else {
		fmt.Println("Berhasil, nilai anda:", nilai)
	}
}
