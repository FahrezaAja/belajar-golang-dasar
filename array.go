package main

import "fmt"

func main() {
	var name [3]string

	name[0] = "Fahreza"
	name[1] = "Mandala"
	name[2] = "Putra"

	fmt.Println(name)
	fmt.Println(name[0])
	fmt.Println(name[1])
	fmt.Println(name[2])

	//array multi
	var values = [...]int{ //atau bisa gunakan ... di dalam array jika jumlah isi dari array tidak pasti
		1,
		2,
		3,
	}

	fmt.Println(values)
	fmt.Println(values[0])
	fmt.Println(values[1])
	fmt.Println(values[2])
	//untuk menghitung panjang dari array
	fmt.Println(len(values))
	//mengubah index ke 0 dari 1 menjadi 100
	values[0] = 100

	fmt.Println(values[0])

}
