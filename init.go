package main

import (
	"belajar-golang-dasar/database"
	_ "belajar-golang-dasar/internal" //gunakan blank identifier "_" agar dijalankan namun kita tidak ingin memanggil fungsi apapun di dalamnya
	//karena normalnya golang akan melakukan error jika kita memanggil sesuatu namun tidak digunakan isinya
	"fmt"
)

func main() {
	database1 := database.GetDatabase()
	fmt.Println(database1)

	fmt.Println(database.GetDatabase())
}
