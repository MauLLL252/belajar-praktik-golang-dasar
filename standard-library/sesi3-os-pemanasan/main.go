package main

import (
	"fmt"
	"os"
)

func main() {
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development" //default
	}

	komputer, err := os.Hostname()
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Mode:", env, "Host:", komputer)

	// cara jalanin nya go run main.go [nama] [role]

	if len(os.Args) < 3 {
		fmt.Println("Cara pakai: go run main.go [nama] [role]")
		return
	}

	nama := os.Args[1]
	role := os.Args[2]

	fmt.Println("Halo,", nama, "| Role:", role, "| Total args:", len(os.Args))
}
