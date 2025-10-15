package main

import "fmt"

type Customer struct {
	Name, Address string
	Age           int
}

func (customer Customer) sayHello(name string) {
	fmt.Println("Hello ", name, " My name is ", customer.Name)
}

func main() {
	var eja Customer
	eja.Name = "Fahreza"
	eja.Address = "Merauke"
	eja.Age = 21

	fmt.Println(eja)
	fmt.Println(eja.Name)
	fmt.Println(eja.Age)

	sekar := Customer{
		Name:    "Sekar",
		Address: "Bonjour",
		Age:     12,
	}

	fmt.Println(sekar)

	kita := Customer{"Sekar", "Bebi", 12}
	fmt.Println(kita)

	sekar.sayHello("Eja")
}
