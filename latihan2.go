package main

import "fmt"

func main() {

	// array
	var values = [3]int{
		1,
		2,
		3,
	}

	fmt.Println(values)
	var names [3] string 
	names [0] = "Maulana"
	names [1] = "Riski"
	names [2] = "Alin"
	fmt.Println(names) 
	fmt.Println(len(values))

// slice 
names := [...]string{"maul","geda","gedi",}
fmt.Println(names)
}