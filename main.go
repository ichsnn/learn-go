package main

import (
	"fmt"
)

func main() {
	fmt.Println("Hello World")

	fmt.Println("Hello", "How", "Are", "You", "I", "am", "Fine")

	// This is how to write comment with Golang

	/*
		This is how to write multi line comment with Golang
	*/

	// Declare and initialization
	var greetings string = "Good Morning"
	var firstName string = "David"
	lastName := "Beckham"

	fmt.Printf("Hello, %s %s %s!\n", greetings, firstName, lastName)

	// Reasign

	greetings = "Good Afternoon"
	firstName = "Jonathan"
	lastName = "David"

	fmt.Printf("Hello, %s %s %s!\n", greetings, firstName, lastName)

	// Multi declare variable
	var satu, dua, tiga string
	satu, dua, tiga = "satu", "dua", "tiga"

	fmt.Printf("%s %s %s\n", satu, dua, tiga)

	var empat, lima, enam string = "empat", "lima", "enam"
	fmt.Printf("%s %s %s\n", empat, lima, enam)

	tujuh, delapan, sembilan := "tujuh", "delapan", "sembilan"
	fmt.Printf("%s %s %s\n", tujuh, delapan, sembilan)

	// Blank variable for unused variable
	_ = "Budi"
	var _ = "Ini Budi"
	name, _ := "john", "wick"

	fmt.Println(name)

	// declared with "new" keyword to create pointer variable

	named := new(string) // cannot printed with print format

	fmt.Println(named)  // hex string
	fmt.Println(*named) // empty string

	// Simultaneous Assignment
	x, y := 10, 20
	println(x, y)

	x, y = y, x
	println(x, y)

	// Data Type
	var positiveNumber uint8 = 89
	var negativeNumber = -1234567890

	fmt.Printf("bilangan positif: %d\n", positiveNumber)
	fmt.Printf("bilangan negatif: %d\n", negativeNumber)

	var decimalNumber = 3.14 // float64 default

	fmt.Printf("bilangan desimal: %f\n", decimalNumber)   // 3.140000
	fmt.Printf("bilangan desimal: %.2f\n", decimalNumber) // 3.14

	var isExist bool = false
	fmt.Printf("Apakah ada? %t\n", isExist)

	var message string = "Halo"
	fmt.Printf("message: %s\n", message)

	// nil & zero value
	// nil is not data type. variable with value nil not have value
	// nil != zero value
	// zero value is default value
	// zero value from string is "" (empty string)
	// zero value from bool is false
	// zero value from non-decimal is 0
	// zero value from decimal numeric is 0.0

	// nil cannot assign to zero value above
	// nil can assign to pointer, func, slice, map, channel, empty interface or any (interface{})

	fmt.Println()

	// Constant
	const userId string = "abcdefghij"
	const phi = "3.14"

	fmt.Print("userId: ", userId, "\n")
	fmt.Print("phu: ", phi, "\n")

	// multi const
	const (
		square         = "kotak"
		isTody   bool  = true
		numeric  uint8 = 1
		floatNum       = 2.2
	)
	fmt.Println(square, isTody, numeric, floatNum)

	const (
		a = "a"
		b
	)
	fmt.Println(a, b)

	const (
		sekarang = "Kamis"
		today
		isFriday = false
	)
	fmt.Println(sekarang, today, isFriday)

	const one, two = 1, 2
	const three, four string = "three", "four"

	fmt.Println(one, two)
	fmt.Println(three, four)

	// Aritmatika
	var value = (((2+6)%3)*4 - 2) / 3
	fmt.Println(value) // 2

	// Operator Perbandingan
	var isEqual = value == 2
	fmt.Printf("value = %d, 2 = value? %t\n", value, isEqual) // true

	// Operator Logika
	var left = true
	var right = false

	var leftAndRight = left && right
	fmt.Println(leftAndRight) // false

	var leftOrRight = left || right
	fmt.Println(leftOrRight) // true

	var notLeft = !left
	fmt.Println(notLeft)

	var notRight = !right
	fmt.Println(notRight) // true

	// fungsi built in
	fmt.Println(min(5, 1, 3)) // 1
	fmt.Println(max(5, 1, 3)) // 5

	// Seleksi kondisi
	var nilai = 80

	if nilai >= 90 {
		fmt.Println("Sangat Baik")
	} else if nilai >= 80 {
		fmt.Println("Baik")
	} else if nilai >= 70 {
		fmt.Println("Cukup")
	} else {
		fmt.Println("Coba lagi")
	}

	// temporary variable in seleksi kondisi
	if ipk := float32(nilai) / 25; ipk >= 3.5 {
		println("Cumlaude")
	} else if ipk >= 3 {
		fmt.Printf("IPK %f, Predikat Sangat Memuaskan\n", ipk)
	} else if ipk >= 2.5 {
		fmt.Printf("IPK %f, Predikat Bagus\n", ipk)
	} else {
		fmt.Printf("IPK %f, Predikat Cukup Bagus\n", ipk)
	}

	// switch - case
	var kategori = "elektronik"

	switch kategori {
	case "elektronik":
		fmt.Println("Handphone, TV, Kulkas")
	case "kecantikan":
		fmt.Println("Skincare, Body Lotion, Bedak, Parfum")
	default:
		fmt.Println("Pilih dulu kategori!")
	}

	// switch-case dengan style if-else

	var point = 6

	switch {
	case point == 8:
		fmt.Println("perfect")
	case (point < 8) && (point > 3):
		fmt.Println("awesome")
	default:
		{ // kurung kurawal option bisa di case dan default
			fmt.Println("not bad")
			fmt.Println("you need to learn more")
		}
	}

	switch {
	case point == 8:
		fmt.Println("perfect")
	case (point < 8) && (point > 3):
		fmt.Println("awesome")
		fallthrough // Membuat case selanjutnya dicek lagi
	case point < 5:
		fmt.Println("you need to learn more")
	default:
		{
			fmt.Println("not bad")
			fmt.Println("you need to learn more")
		}
	}

	// perulangan
	for i := 0; i < 5; i++ {
		fmt.Printf("Angka ke %d\n", i)
	}

	var i = 0
	for i < 5 {
		fmt.Printf("Angka ke %d\n", i)
		i++
	}

	i = 0

	for {
		fmt.Printf("Angka ke %d\n", i)
		i++
		if i == 5 {
			break
		}
	}

	var xs = "123" // string
	for i, v := range xs {
		fmt.Println("Index = ", i, "value = ", v)
	}

	var ys = [5]int{10, 20, 30, 40, 50}
	for _, v := range ys {
		fmt.Println("Value : ", v)
	}

	var zs = ys[0:2] // slice
	for _, v := range zs {
		fmt.Println("Value : ", v)
	}

	var kvs = map[byte]int{'a': 0, 'b': 1, 'c': 2} // map
	for k, v := range kvs {
		fmt.Println("Key : ", k, ", Value : ", v)
	}

	for i := range kvs {
		fmt.Println("Done", kvs[i])
	}

	for i := range 5 {
		fmt.Println(i)
	}

	// Penggunaan break dan continue
	for z := 1; 1 <= 10; z++ {
		if z%2 == 1 {
			continue
		}

		if z > 8 {
			break
		}
		fmt.Println("Angka ", z)
	}

	// nested loop
	for x := 0; x < 5; x++ {
		for y := x; y < 5; y++ {
			fmt.Printf("%d%d ", x, y)
		}
		fmt.Println()
	}

	// pemanfaatan label dalam nested loop
outerLoop:
	for i := range 5 {
		for j := range 5 {
			if i == 3 {
				break outerLoop // will stop all if i == 3, if without label only skip i == 3
			}
			fmt.Printf("matrik [%d][%d]\n", i, j)
		}
	}

	repeat := func(n int) func(yield func() bool) {
		return func(yield func() bool) {
			for i := 0; i < n; i++ {
				if !yield() {
					return
				}
			}
		}
	}

	count := 0
	for range repeat(5) {
		count++
		fmt.Println("iterasi ke", count)
	}

	counter := func(n int) func(yield func(int) bool) {
		return func(yield func(int) bool) {
			for i := 1; i <= n; i++ {
				if !yield(i) {
					return
				}
			}
		}
	}
	for v := range counter(5) {
		fmt.Println(v)
	}

	enumerate := func(items []string) func(yield func(int, string) bool) {
		return func(yield func(int, string) bool) {
			for i, v := range items {
				if !yield(i, v) {
					return
				}
			}
		}
	}

	fruits := []string{"Apel", "Mangga", "Pisang"}
	for i, v := range enumerate(fruits) {
		fmt.Println(i, v)
	}

	for v := range counter(10) {
		if v == 3 {
			break
		}
		fmt.Println(v)
	}
	// output: 1 2 3

	// Array
	var names [4]string
	names[0] = "Budi"
	names[1] = "Andi"
	names[2] = "Rudi"
	names[3] = "Randi"
	// names[4] = "Kardi" this is error because out of length from array

	for i := range len(names) {
		fmt.Println(names[i])
	}
	fmt.Println(len(names))

	// horizontal
	var buahBuahan [4]string
	fmt.Println(buahBuahan) // zero value / default value "[]" empty array
	fmt.Println(len(buahBuahan))
	buahBuahan = [4]string{"Apel", "Strawberry", "Mangga", "Nanas"}

	buahBuahan = [4]string{
		"Apel",
		"Nanas",
		"Anggur",
		"Sirsak",
	}

	fmt.Println(buahBuahan)

	var numbers = [...]int{2, 3, 2, 4, 3} // sama aja dengan []int{2, 3, 2, 4, 3} tapi []int{} adalah slice (array dynamis)
	fmt.Println("Data array \t", numbers)
	fmt.Println("Jumlah elemen \t", len(numbers))

	// Array multidimensi
	var numbers1 = [2][3]int{{3, 2, 3}, {3, 4, 5}}
	var numbers2 = [2][3]int{{3, 2, 3}, {3, 4, 5}}

	fmt.Println("numbers1", numbers1)
	fmt.Println("numbers2", numbers2)

	var daftarBuah = [4]string{"apple", "grape", "banana", "melon"}

	for i := 0; i < len(daftarBuah); i++ {
		fmt.Printf("elemen %d : %s\n", i, daftarBuah[i])
	}

	for i, buah := range daftarBuah {
		fmt.Printf("elemen %d : %s\n", i, buah)
	}

	for _, buah := range daftarBuah {
		fmt.Printf("Buah : %s\n", buah)
	}
}
