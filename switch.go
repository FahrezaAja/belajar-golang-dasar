package main

import "fmt"

func main() {
	name := "Fahreza"

	switch name {
	case "Fahreza":
		fmt.Println(" Hello, Fahreza")
	case "Sekar":
		fmt.Println(" Hello, Sekar")
	default:
		fmt.Println("Boleh Kenalan ?")
	}
	//switch short statement
	switch length := len(name); length > 5 {
	case true:
		fmt.Println("Nama Kepanjangan")
	case false:
		fmt.Println("Nama sudah benar")
	}

	//switch tanpa kondisi
	length := len(name)
	switch {
	case length > 10:
		fmt.Println("Kepanjangan Bang")
	case length < 10:
		fmt.Println("Pas Banget Bang")
	}

}
