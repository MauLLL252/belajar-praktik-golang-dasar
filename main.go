package main

import (
	"errors"
	"fmt"
)

type Buku struct {
	Judul   string
	Halaman int
}

func (b Buku) Info() string {
	return fmt.Sprintf("Buku %s - %d halaman", b.Judul, b.Halaman)
}

func (b *Buku) TambahHalaman(jumlah int) error {
	if jumlah <= 0 {
		return errors.New("jumlah halaman harus lebih dari 0")
	} 
	b.Halaman += jumlah
	return nil
}

func main() {
	buku1 := Buku{Judul: "Belajar Go", Halaman: 120}
	fmt.Println(buku1.Info())
	err := buku1.TambahHalaman(30)
	if err != nil {
		fmt.Println("Gagal", err.Error())
	}
	
	fmt.Println(buku1.Info())
	
	err = buku1.TambahHalaman(0)
	if err != nil {
		fmt.Println("Gagal", err.Error())
	}
	fmt.Println(buku1.Info())
}
