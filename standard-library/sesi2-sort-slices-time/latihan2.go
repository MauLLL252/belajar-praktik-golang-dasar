package main

import (
	"fmt"
	"time"
)

func main() {
	raw := "31/12/2026"

	tgl, err := time.Parse("02/01/2006", raw)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(tgl.Format("2006-01-02"))
	fmt.Println(tgl.Format("02 January 2006"))

}
