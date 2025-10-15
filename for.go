package main

import "fmt"

func main() {
	counter := 1

	for counter <= 10 {
		fmt.Println("Perulangan ke-", counter)
		counter++
	}
	fmt.Println("Perulangan Selesai")

	//for dengan statement
	for counter1 := 1; counter1 <= 10; counter1++ {
		fmt.Println("Perulangan ke-", counter1)
	}
	fmt.Println("Perulangan Selesai part 2")

	//for range (for juga dapat digunakan di data collection "Array, slice, map")
	name := []string{"Fahreza", "Mandala", "Putra"}

	for i := 0; i < len(name); i++ {
		fmt.Println(name[i])
	}

	for index, value := range name {
		fmt.Println("Index ke-", index, "=", value)
	}
}
