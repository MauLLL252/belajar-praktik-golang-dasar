package main

import (
	"fmt"
	"os"
)

func main() {
	isi := "Belajar Go Sesi 3\nStatus: Makin paham!"
	err := os.WriteFile("catatan.txt", []byte(isi), 0644)
	if err != nil {
		fmt.Println("Gagal membuat file:", err)
		return
	}

	isiFile, err := os.ReadFile("catatan.txt")
	if err != nil {
		fmt.Println("Gagal membaca file:", err)
		return
	}

	fmt.Print("File berhasil ditulis!\n", "Isi File:\n", string(isiFile))

}
