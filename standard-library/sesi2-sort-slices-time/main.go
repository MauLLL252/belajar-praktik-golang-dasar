package main

import (
	"fmt"
	"slices"

	"sort"
	"time"
)

type Tugas struct {
	Judul    string
	Deadline string
	Waktu    time.Time
}

func main() {
	prioritas := []int{3, 1, 5, 2}

	daftarTugas := []Tugas{
		{Judul: "Deploy API", Deadline: "2027-01-20"},
		{Judul: "Fix Bug Login", Deadline: "2026-12-20"},
		{Judul: "Setup Database", Deadline: "2027-01-05"},
	}

	slices.Sort(prioritas)

	fmt.Println("Daftar Prioritas: ", prioritas, " | Ada prioritas 1:", slices.Contains(prioritas, 1))

	for i := range daftarTugas {
		hasil, err := time.Parse("2006-01-02", daftarTugas[i].Deadline)

		if err != nil {
			fmt.Println("Tanggal gagal dibaca:", err)
			return
		}
		daftarTugas[i].Waktu = hasil
	}

	sort.Slice(daftarTugas, func(i, j int) bool {
		return daftarTugas[i].Waktu.Before(daftarTugas[j].Waktu)
 	})

	sekarang := time.Now()
	for i, v := range daftarTugas {
		tgl := v.Waktu.Format("02 Jan 2006")
		
		status := "MENDATANG"
		if v.Waktu.Before(sekarang){
			status = "LEWAT"
		}

		fmt.Printf("%d. %s | %s | %s\n", i+1, v.Judul, tgl, status )
	}
}
