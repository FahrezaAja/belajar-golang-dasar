package main

import "fmt"

func main() {

	var name string //namun tipe data tidak wajib atau selalu digunakan, karena golang tau tipe data pada variable secara otomatis

	name = "Fahreza Mandala Putra"

	fmt.Println(name)

	name = "Fahreza MP"
	fmt.Println(name)

	//jika tidak ingin menggunakan var, maka dapat menggunakan " := " untuk mengganti var
	//dan harus langsung diinisialisasi (dan hanya untuk pertama kali deklarasi saja, selanjutnya tidak perlu menggunakan :=)
	//contoh
	umur := 20

	fmt.Println(umur)

	//jika ingin membuat banyak variabel sekaligus, dapat menggunakan
	//dan ini akan membuat kodingan lebih rapih dan mudah untuk dibaca
	var (
		firstName  = "Fahreza"
		middleName = "Mandala"
		lastName   = "Putra"
	)

	fmt.Println(firstName)
	fmt.Println(middleName)
	fmt.Println(lastName)

}
