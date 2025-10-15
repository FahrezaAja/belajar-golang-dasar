package main

import "fmt"

func main() {
	//map tidak
	person := map[string]string{
		"name":    "Fahreza",
		"Address": "Merauke",
	}
	fmt.Println(person["name"])
	fmt.Println(person["address"])
	fmt.Println(person)

	//jika kita ingin menggunakan kunci yang tidak ada di dalam map maka map akan menggunakan nilai default

	//contoh
	fmt.Println(person["Ujang"])

	//membuat contoh untuk map
	book := make(map[string]string)
	book["Book1"] = "Naruto"
	book["Book2"] = "Kimetsu No Yaiba"

	fmt.Println(book)
	delete(book, "Book2")
	fmt.Println(book)

}
