package main

import (
	"fmt"
	"os"
)

func main() {
	// isi := "Belajar Go Sesi 3\nStatus: Makin paham!"
	// err := os.WriteFile("catatan.txt", []byte(isi), 0644)
	// if err != nil {
	// 	fmt.Println("Gagal membuat file:", err)
	// 	return
	// }

	isiFile, err := os.ReadFile("catatan.txt")
	if err != nil {
		fmt.Println("Gagal membaca file:", err)
		return
	}
	
	fmt.Println("File berhasil ditulis!")
	fmt.Println("Isi File:")
	fmt.Println(string(isiFile))
	
	file, err := os.OpenFile("catatan.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Gagal membuka file:", err)
		return
	}

	defer file.Close()

	_, err = file.WriteString("\nUpdate: Berhasil append tanpa menimpa!")
	if err != nil {
		fmt.Println("Gagal menulis ke file:", err)
		return
	}
	
	fileAppend, err := os.ReadFile("catatan.txt")
	if err != nil {
		fmt.Println("Gagal membaca file:", err)
		return
	}
	fmt.Println("=================================")
	fmt.Println("Baris baru berhasil ditambahkan!")
	fmt.Println("Isi File:")
	fmt.Println(string(fileAppend))
}
