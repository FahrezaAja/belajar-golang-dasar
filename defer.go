package main

import "fmt"

func logging() {
	fmt.Println("Function berhasil di eksekusi")
}

func runApplication() {
	defer logging() //defer digunakan untuk mengeksekusi function di akhir walaupun function error.
	fmt.Println("Aplikasi Dijalankan")
}

func main() {
	runApplication()
}
