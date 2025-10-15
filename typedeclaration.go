package main

import "fmt"

func main() {
	//fungsi dari type declaration yaitu membuat tipe data baru atau alias dari tipe data yang sudah ada

	//contoh

	type NoKTP string

	var ktpEja NoKTP = "11111111111"
	//ini yang bukan type
	var contoh string = "22222222222"
	//jika ingin melakukan konversi variabel contoh, lakukan seperti ini
	var contohKTP NoKTP = NoKTP(contoh)

	fmt.Println(ktpEja)
	fmt.Println(contohKTP)
}
