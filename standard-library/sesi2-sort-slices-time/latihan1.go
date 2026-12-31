package main

import (
	"fmt"
	
	"time"
)

func main() {
	raw := "2027-08-17"


	tgl, err := time.Parse("2006-01-02", raw)
	if err != nil {
		fmt.Println("Tanggal salah:", err)
		return 
	}

	fmt.Println(tgl.Format("02 Jan 2006"))
	
}