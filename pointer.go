package main

//pointer berfungsi agar value tidak di copy melainkan langsung diganti agar lebih hemat memori
import "fmt"

type Address struct {
	City, Province, Country string
}

func main() {

	//contoh pass by value atau mengcopy yang ada untuk dibuat baru (default golang)
	address1 := Address{"Merauke", "Papua Selatan", "Indonesia"}
	address2 := address1 //copy value

	address2.Country = "USA"

	fmt.Println(address1) //isi tidak berubah karena valuenya di copy dan dimasukkan ke address2
	fmt.Println(address2) //berubah menjadi bandung

	//contoh dengan pointer
	address3 := &address1 //dengan menggunakan operator & maka data di address1 akan berubah
	address3.Province = "Jawa Jawa Jawa"
	fmt.Println(address1) //data ikut berubah
	fmt.Println(address3)

}
