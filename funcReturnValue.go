package main

import "fmt"

func hallo(name string) string {
	return "Hello " + name
}

func main() {

	result := hallo("Sekar")
	fmt.Println(result)
	fmt.Println(hallo("Fahreza"))

}
