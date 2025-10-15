package main

import "fmt"

func main() {
	//konstan adalah variabel yang datanya tidak boleh dirubah setelah pertama kali di deklarasi
	//konstant wajib langsung untuk diinisialisasi
	//beda dengan variabel, konstant tidak masalah jika tidak dipakai
	//contoh

	const firstName = "Fahreza"
	const age = 20

	fmt.Println(firstName)
	fmt.Println(age)

	//age = 21 (Error)

	//kita juga dapat membuat konstan dengan banyak sekaligus

	const (
		middleName = "Mandala"
		lastName   = "Putra"
	)
	fmt.Println(middleName, lastName)
}
