package main

import "fmt"

func main() {
	counter := 0

	increment := func() { //closure adalah function anonym yang dapat berinteraksi hingga mengambil data yang berada satu scope dengan func anonym tersebut
		fmt.Println("Increment")
		counter++
	}

	increment()
	increment()
	fmt.Println(counter)

}
