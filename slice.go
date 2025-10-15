package main

import "fmt"

func main() {

	//dalam slice terdapat : pointer,length, capacity
	//yang dimana length tidak boleh lebih dari capacity
	//pointer adalah titik awal penunjuk
	//length adalah panjang dari slicenya
	//capacity adalah kapasitas dari slice, dan dihitung dari pointer hingga index terakhir

	names := [...]string{"Fahreza", "Sekar", "John", "Johnson", "Baloy", "Ujang", "Rapsody"}
	//mengambil dari index ke 4 sampai index sebelum 6
	slice1 := names[4:6]

	fmt.Println(slice1)
	//mengambil dari index paling awal hingga index sebelum 2
	slice2 := names[:2]

	fmt.Println(slice2)

	//mengambil dari index ke 3 hingga index terakhir
	slice3 := names[3:]
	fmt.Println(slice3)

	//mengambik dari index pertama hingga index terakhir
	slice4 := names[:]
	fmt.Println(slice4)

	//jika membuat slice secara manual, akan terlihat seperti ini
	//var slice5 []string = names[1:2]
	//perbedaan slice dan array adalah, array wajib diisi panjangnya, sedangkan slice tidak

	//slice juga memiliki len(slice) untuk menghitung panjang dari slice nya
	//contoh
	fmt.Println(len(slice1))
	//dan untuk mengecek kapasitasnya, kita akan menggunakan cap(slice)
	//contoh
	fmt.Println(cap(slice1))

	//append adalah kodingan yang digunakan untuk menambah slice, dengan menggunakan
	//append(destination, data yang ingin dimasukkan)
	//contoh

	days := [...]string{"Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu", "Minggu"}
	daySlice1 := days[5:] //sabtu, minggu
	daySlice1[0] = "Sabtu Baru"
	daySlice1[1] = "Minggu Baru"
	//ketika kita mengubah isi dari slice, maka array juga akan berubah pada posisi yang dimasukkan pada pointer slice;
	fmt.Println(days)

	//kita akan melakukan append
	daySlice2 := append(daySlice1, "Libur Baru") //destinasi yang dipilih yaitu daySlice1, maka kita akan menggunakan array yang digunakan oleh daySLice1
	//yaitu array days.
	//karena array tidak dapat ditambah, maka slice akan membuat array baru dan array lama "days" tidak akan berubah
	fmt.Println(daySlice1)
	fmt.Println(daySlice2)
	fmt.Println(days)
	//walaupun kita mengubah data pada index dari daySlice2, tidak akan mengubah apapun
	daySlice2[0] = "Sabtu Lama"
	fmt.Println(daySlice1)
	fmt.Println(daySlice2)
	fmt.Println(days)
	fmt.Println(daySlice1)

	//jika ingin membuat slice dari awal, kita akn menggunakan kodingan berikut
	//namaSlice := make([]TipeData, Panjang, Kapasitas)
	//kenapa kita perlu memasukkan kapasitas? karena jika panjang dari slice belum mencapai kapasitas, kita tetap dapat memasukkan data baru ke dalam array dan tidak perlu membuang buang array atau membuat array baru
	//contoh jika kita mempunyai panjang 2 dengan kapasitas 5, kita dapat menambah data agar mencapai kapasitas tersebut tanpa harus membuat array baru ketika menggunakan append untuk menambah data
	newSlice := make([]string, 2, 5) //atau dapat menggunakan : var newSlice []string = make([]string, 2, 5)
	newSlice[0] = "Fahreza"
	newSlice[1] = "Mandala"
	//newSlice[2] = "Libur Baru" ini akan error karena kita wajib menggunakan append jika ingin menambah array
	//kenapa? karena kita telah menentukan panjangnya adalah 2
	fmt.Println(newSlice)
	fmt.Println(len(newSlice))
	fmt.Println(cap(newSlice))

	//jika ingin menambahkan, gunakan ini

	newSlice2 := append(newSlice, "Putra")
	fmt.Println(newSlice2)
	fmt.Println(len(newSlice2))
	fmt.Println(cap(newSlice2))
	fmt.Println(newSlice) //tetapi tidak akan bertambah pada newSlice
	//dan panjangnya akan bertambah

	//jika kita mengubah data index pada newSlice2, maka data pada index tersebut juga akan berubah pada newSlice
	//karena mereka masih menggunakan array yang sama, kecuali jika kapasitas penuh.
	//jika penuh, maka akan membuat array baru
	newSlice2[0] = "Sekar"
	fmt.Println(newSlice2)
	fmt.Println(len(newSlice2))
	fmt.Println(cap(newSlice2))
	fmt.Println(newSlice) //index ke 0 akan berubah, namun data tidak akan ditambah

	//kodingan untuk copy slice
	//copy(SliceYangInginDiPaste, sliceYangInginDiCopy) atau copy(tujuan, Asal) atau copy(ToSlice,FromSLice)
	//contoh kita akan membuat slice baru, tapi hanya akan menggunakan slice yang telah dibuat sebelumnya
	fromSlice := days[:]
	//kita akan membuat slice baru
	toSlice := make([]string, len(fromSlice), cap(fromSlice))

	copy(toSlice, fromSlice)

	fmt.Println(fromSlice)
	fmt.Println(toSlice)
	// maka hasilnya akan sama

	//hati hati jika ingin membuat array, karena jika salah kita bisa saja membuat slice
	//contoh
	iniArray := [...]int{1, 2, 3} //array wajib memiliki isi pada [] atau ketika dideklarasi memiliki jumlah data
	iniSlice := []int{1, 2, 3}    //slice tidak memiliki isi pada [] atau ketika dideklarasi tidak memiliki jumlah data

	fmt.Println(iniArray)
	fmt.Println(iniSlice)

	dataDaerah := [...]string{"Jakarta", "Yogyakarta", "Magelang", "Wonogiri"}
	bagiDaerah := dataDaerah[:2]
	bagiDaerah2 := dataDaerah[2:]

	fmt.Println(bagiDaerah)
	fmt.Println(bagiDaerah2)

	provinsiPapuaSelatan := [...]string{"Merauke", "Bovendigoel", "Muting", "Bupul"}

	PilihPPS1 := provinsiPapuaSelatan[2:]
	fmt.Println(PilihPPS1)
	pilihPPS2 := provinsiPapuaSelatan[:2]
	fmt.Println(pilihPPS2)

}
