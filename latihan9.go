package main

import "fmt"

func tarikTunai(saldo, jumlah int) {
	defer func() {
		if pesanError := recover(); pesanError != nil {
			fmt.Println("Transaksi dibatalkan:", pesanError)
		}
		fmt.Println("Sesi transaksi selesai")
	}()

	if jumlah > saldo {
		panic("Saldo tidak mencukupi")
	}

	saldo -= jumlah
	fmt.Println("Berhasil tarik tunai. Sisa saldo:", saldo)
}

func main() {
	jumlahPercobaan := 0

	catatPercobaan := func() {
		jumlahPercobaan++
	}

	catatPercobaan()
	tarikTunai(100000, 30000)

	catatPercobaan()
	tarikTunai(50000, 750000)
	fmt.Println("Total percoabaan transaksi:",jumlahPercobaan)

}
