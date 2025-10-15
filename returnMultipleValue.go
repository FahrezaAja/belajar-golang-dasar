package main

import "fmt"

func doublevalue() (string, int) {
	return "Sekar", 123
}

func main() {
	name, number := doublevalue()
	fmt.Println(name, number)
	//ketika menggunakan multiple value kita wajib menggunakan senua value yang telah dimasukkan
	//namun kita bisa menghiraukan hal tersebut

	//cara menghiraukan multiple value yaitu dengan menggunakan _ (garis bawah)
	//contoh
	gemoy, _ := doublevalue()
	fmt.Println(gemoy)
}
