package main

import "fmt"

func sayHelloWithFilter(name string, filter func(name string) string) {
	filteredname := filter(name)
	fmt.Println("Hello " + filteredname)
}

//type declatarion

type Filter func(name string) string //membuat alias pada function sebagai filter
func sayHelloWithFilter2(name string, filter Filter) {
	filteredname := filter(name)
	fmt.Println("Hello " + filteredname)
}

func spamFilter(name string) string {
	if name == "Anjing" {
		return "..."
	} else {
		return name
	}

}

func main() {
	sayHelloWithFilter("Anjing", spamFilter)

	filter := spamFilter

	sayHelloWithFilter("Fahreza", filter)

	sayHelloWithFilter2("Fahreza", filter)

}
