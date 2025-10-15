package main

import "fmt"

func main() {

	var nilai = 90
	var absen = 14

	var lulusNilai = nilai > 75
	var lulusAbsen = absen >= 11

	var lulus = lulusNilai && lulusAbsen

	fmt.Println(lulus)
}
