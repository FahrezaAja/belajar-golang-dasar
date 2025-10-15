package main

import "fmt"

func main() {
	name := "Sekar"

	if name == "Fahreza" {
		fmt.Println("Hallo " + name)
	} else if name == "Sekar" {
		fmt.Println("Hallo " + name)
	} else {
		fmt.Println("Hi, Boleh Kenalan ?")
	}

	//short statement
	if length := len(name); length > 5 {
		fmt.Println("Nama Terlalu Panjang")

	} else {
		fmt.Println("Nama Sudah Benar")
	}
}
