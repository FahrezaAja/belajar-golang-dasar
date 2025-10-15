package main

import "fmt"

func main() {
	var nilai32 int32 = 32768
	var nilai64 int64 = int64(nilai32)
	var nilai16 int16 = int16(nilai32) //jika dikonversi yang lebih kecil, dan nilainya melebihi kapasitas dari tipe data. maka akan kembali dari yang paling bawah lagi

	fmt.Println(nilai32)
	fmt.Println(nilai64)
	fmt.Println(nilai16)

	//cara konversi dari byte menjadi string kembali
	var name = "Fahreza Mandala Putra"
	var e = name[0]
	var eString = string(e)

	fmt.Println(name)
	fmt.Println(e)
	fmt.Println(eString)
}
