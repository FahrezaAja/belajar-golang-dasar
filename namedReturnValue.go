package main

import "fmt"

func namaeja() (firstName, middleName, lastName string) {
	firstName = "Fahreza"
	middleName = "Mandala"
	lastName = "Putra"

	return firstName, middleName, lastName
}

func main() {
	a, b, c := namaeja()
	fmt.Println(a, b, c)
}
