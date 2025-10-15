package main

import "fmt"

func main() {
	fmt.Println("Fahreza")
	fmt.Println("Mandala")
	fmt.Println("Putra")

	//gunakan len("String") untuk menghitung panjang dari string
	//contoh

	fmt.Println(len("Fahreza"))
	//hasilnya adalah number dari panjang string

	//gunakan [x] untuk mengambil index dari string tersebut, dan dimulai dari index ke 0
	fmt.Println("Fahreza Mandala Putra"[0]) //mengambil index 0 atau F
	fmt.Println("Fahreza Mandala Putra"[1]) //mengambil index 1 atau a
	//namun setelah diambil, dia akan menampilkan hasil dary byte, bukan string
}
