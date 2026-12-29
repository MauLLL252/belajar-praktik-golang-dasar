package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func haloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Halo World")

}

type Profil struct {
	Nama  string `json:"nama"`
	Role  string `json:"role"`
	Aktif bool   `json:"aktif"`
}

var daftarProfil = []Profil{
	{Nama: "Alok", Role: "Backend Developer", Aktif: true},
} 

func profilHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(daftarProfil); err != nil {
		fmt.Println("Gagal encode JSON:", err)
	}
}

func tambahProfilHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Gunakan method POST", http.StatusMethodNotAllowed)
		return
	}
	var data Profil
	
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, "JSON tidak valid"+err.Error(), http.StatusBadRequest)
		return
	}
	daftarProfil = append(daftarProfil, data)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err:= json.NewEncoder(w).Encode(data); err != nil {
		fmt.Println("Gagal encode JSON:",err)
	}
}

func main() {
	http.HandleFunc("/halo", haloHandler)
	http.HandleFunc("/profil", profilHandler)
	http.HandleFunc("/profil/tambah", tambahProfilHandler)
	fmt.Println("Server jalan di http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Server gagal:", err)
	}
}
