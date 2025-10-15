package main

import "fmt"

type Man struct {
	Name string
}

func (man *Man) Married() {
	man.Name = "Mr. " + man.Name
}

func main() {
	EJa := Man{Name: "EJa"}
	EJa.Married()
	fmt.Println(EJa.Name)
}
