package main

import "fmt"

func random() any {
	return true
}

func main() {
	result := random()
	//resultStr := result.(string) //mengubah data any menjadi string
	//fmt.Println(resultStr)

	//resultInt := result.(int) //ini akan terjadi panic karena isi data berupa string
	//fmt.Println(resultInt)

	switch value := result.(type) {
	case string:
		fmt.Println(value)
	case int:
		fmt.Println(value)
	default:
		fmt.Println("Unknown")
	} //menggunakan switch agar tidak terjadi panic

}
