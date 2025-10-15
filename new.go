package main

import "fmt"

type Address struct {
	City, Province, Country string
}

func main() {

	var address1 *Address = new(Address)
	address2 := address1

	address2.Province = "Jawa Jawa Jawa"
	fmt.Println(address1)
	fmt.Println(address2)
}
