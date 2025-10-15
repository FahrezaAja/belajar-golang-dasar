package main

import "fmt"

func main() {

	var a = 10
	var b = 20

	var c = a + b

	fmt.Println(c)

	//augmented assignment
	//adalah dimana variabel itu di operasikan dengan dirinya sendiri
	//contoh i = i + 10 menjadi i+= 10

	var i = 10
	i += 10

	fmt.Println(i)

	//unary operator
	// ++ adalah a += 1
	//-- adalah a -= 1
	// - negatif
	// + positif
	// ! boolean kebalikan (true menjadi false, atau sebaliknya)

	//contoh

	var j = 1
	j++ //sama seperti j += 1
	fmt.Println(j)
	j++
	fmt.Println(j)
	j--
	fmt.Println(j)
	j--
	fmt.Println(j)
}
