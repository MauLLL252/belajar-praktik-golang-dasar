package apperror

import "fmt"

type StokKurangError struct {
	NamaProduk        string
	Diminta, Tersedia int
}

func (e *StokKurangError) Error() string {
	return fmt.Sprintf("stok %s kurang: diminta %d, tersedia %d", e.NamaProduk, e.Diminta, e.Tersedia)
}

type SaldoKurangError struct {
	TotalTagihan, UangTersedia int
}

func (e *SaldoKurangError) Error() string {
	return fmt.Sprintf("pembayaran kurang: tagihan %d, tersedia %d", e.TotalTagihan, e.UangTersedia)
}
