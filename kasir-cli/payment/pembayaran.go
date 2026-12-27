package payment

import (
	"errors"
	"fmt"
	"kasir-cli/apperror"
)

func init()  {
	fmt.Println("Modul pembayaran siap digunakan")
}

type Pembayaran interface{
	Bayar(total int) (string, error)
}

type Tunai struct{
	UangDiberikan int
}

func (t Tunai) Bayar(total int) (string,error) {
	if total <= 0 {
		return "", errors.New("total pembayaran harus lebih dari 0")
	} else if t.UangDiberikan < total {
		return "", &apperror.SaldoKurangError{TotalTagihan: total, UangTersedia: t.UangDiberikan}
	}

	kembalian := t.UangDiberikan - total
	return fmt.Sprintf("Tunai diterima Rp%d, kembalian Rp%d", t.UangDiberikan, kembalian), nil
}

type EWallet struct{
	Nama string
	Saldo int
}

func (e *EWallet) Bayar(total int) (string,error)  {
	if total <= 0 {
		return "", errors.New("total saldo harus lebih dari 0")
	} else if total > e.Saldo {
		return "", &apperror.SaldoKurangError{TotalTagihan: total, UangTersedia: e.Saldo}
	}

	e.Saldo -= total
	return fmt.Sprintf("Berhasil bayar Rp%d via %s (sisa saldo: Rp%d)", total, e.Nama, e.Saldo), nil
}