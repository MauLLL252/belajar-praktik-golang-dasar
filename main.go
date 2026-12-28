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


type Majalah struct{
	Nama string
	Edisi int
}

func (m Majalah) Info() string {
	return fmt.Sprintf("Majalah %s - Edisi %d", m.Nama, m.Edisi)
}

type Bacaan interface{
	Info() string
}

func CetakInfo(b Bacaan)  {
	fmt.Println(b.Info())
}

type JumlahInvalidError struct{
	JudulBuku string
	Jumlah int
}

func (e *JumlahInvalidError) Error() string {
	return fmt.Sprintf("tidak bisa tambah %d halaman buku %s: harus lebih dari 0", e.Jumlah,e.JudulBuku)
}

func (b *Buku) TambahHalaman(jumlah int) error {
	if jumlah <= 0 {
		return &JumlahInvalidError{JudulBuku: b.Judul, Jumlah: jumlah}
	} else if jumlah > 500{
		return errors.New("maksimal tambah 500 halaman sekaligus")
	}
	b.Halaman += jumlah
	return nil
}

func tampilkanError(err error)  {
	switch e:= err.(type) {
	case *JumlahInvalidError:
		fmt.Println("[GAGAL - INVALID]", e.Error(), e.JudulBuku, e.Jumlah)
	default:
		fmt.Println("[GAGAL - UMUM]", err.Error())
	}
}

type BisaDitambah interface{
	TambahHalaman(jumlah int) error
}

type BukuArsip struct{
	Judul string
	Halaman int
}

func (a BukuArsip) TambahHalaman(jumlah int) error {
	if jumlah <= 0 {
		return errors.New("jumlah halaman arsip harus lebih dari 0")
	}

	a.Halaman += jumlah
	fmt.Println(a.Halaman)
	return nil
}

func ProsesTambah(item BisaDitambah, jumlah int)  {
	if err := item.TambahHalaman(jumlah); err != nil{
		tampilkanError(err)
	}
}

func main() {
	buku1 := Buku{Judul: "Belajar Go", Halaman: 120}
	fmt.Println(buku1.Info())
	err := buku1.TambahHalaman(600)
	if err != nil {
		tampilkanError(err)
	}
	
	fmt.Println(buku1.Info())
	majalah1 := Majalah{Nama: "Tekno", Edisi: 5}
	CetakInfo(majalah1)
	CetakInfo(buku1)
	
	err = buku1.TambahHalaman(0)
	if err != nil {
		tampilkanError(err)
	}
	fmt.Println(buku1.Info())

	arsip1 := BukuArsip{Judul: "Arsip GO", Halaman: 100}
	ProsesTambah(arsip1, 20)
	ProsesTambah(&buku1, 20)
	fmt.Println(arsip1)
	fmt.Println(buku1.Info())
}
