package main

import (
	"errors"
	"fmt"
)

type SaldoKurangError struct {
	Message string
}

func (s *SaldoKurangError) Error() string {
	return s.Message
}

func tarikSaldo(saldo, jumlah int) error {
	if jumlah <= 0 {
		return errors.New("jumlah penarikan harus lebih dari 0")
	} else if jumlah > saldo {
		return &SaldoKurangError{Message: "saldo tidak mencukupi"}
	}
	return nil

}

func main() {
	err := tarikSaldo(50000, 75000)

	if err != nil {
		switch e := err.(type) {
		case *SaldoKurangError:
			fmt.Println("Gagal tarik tunai:", e.Message)
		default:
			fmt.Println(e.Error())
		}
	}

}
