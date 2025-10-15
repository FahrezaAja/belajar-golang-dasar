package main

import "fmt"

type Address struct {
	City, Province, Country string
}

func changeCountryToIndonesia(address *Address) {
	address.Country = "Indonesia"
}

func main() {
	address := Address{}
	changeCountryToIndonesia(&address) //berubah karena menggunakan pointer dan
	fmt.Println(address)               // tidak berubah
}
