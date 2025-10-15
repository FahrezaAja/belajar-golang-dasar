package main

import "fmt"

type Address struct {
	City, Province, Country string
}

func main() {
	address1 := Address{"Merauke", "Papua Selatan", "Indonesia"}
	address2 := &address1 //copy value

	address2.Country = "USA"

	fmt.Println(address1) //isi tidak berubah karena valuenya di copy dan dimasukkan ke address2
	fmt.Println(address2) //berubah menjadi bandung

	//namun ketika kita mengubah semuanya
	*address2 = Address{"Magelang", "Jawa Tengah", "Amerisya"} //jika diberi * maka seluruh data yang menuju pada address1 akan berubah
	fmt.Println(address1)                                      //tidak berubah karena pointer hanya merubah value, jika address2 diberi * maka seluruh data yang mengacu ke address1 akan berubah
	fmt.Println(address2)

}
