package main

import "fmt"

func endAPP() {
	fmt.Println("EndAPP")

	pesan := recover() //recover berfungsi agar panic tidak menghentikan seluruh program
	// panic harus berada di dalam defer agar program tetap dijalankan
	fmt.Println("Terjadi ERROR", pesan)
}

func startApp(error bool) {
	defer endAPP()

	if error {
		panic("ERROR") //panic digunakan untuk menghentikan program
	}
}

func main() {
	startApp(true)
	fmt.Println("Fahreza Mandala Putra")
}
