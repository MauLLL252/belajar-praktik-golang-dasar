package main

import (
	"fmt"
	"strconv"
	"strings"
)

func parsePeserta(raw string) {
	daftarNama := strings.Split(raw, "|")

	if len(daftarNama) != 3 {
		fmt.Println("Format tidak valid")
		return
	}

	// s0 := daftarNama[0]
	s1 := daftarNama[1]
	s2 := daftarNama[2]

	// slice0 := strings.TrimSpace(s0)
	slice1 := strings.TrimSpace(s1)
	slice2 := strings.TrimSpace(s2)

	// tl0:=strings.ToLower(slice0)

	// perbaikan lebih ringkas
	nama := strings.ToLower(strings.TrimSpace(daftarNama[0]))

	umur, err := strconv.Atoi(slice1)
	if err != nil {
		fmt.Println("Error umur:", err) // .Error()
		return
	}

	aktif, err := strconv.ParseBool(slice2)
	if err != nil {
		fmt.Println("Error:", err) //tanpa .Error() sudah manggil otomatis
		return
	}

	fmt.Println("Nama:", nama, "| Umur:", umur, "| Aktif:", aktif)
}

func main() {
	parsePeserta("  Raka Pratama | 22 | true  ")
	parsePeserta("  Dina Putri | dua-puluh | true  ")
}
