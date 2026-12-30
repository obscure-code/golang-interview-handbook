package main

import "fmt"

func main() {

	// слайс с массива является ссылкой на него
	// изменение слайса меняет массив
	a := []int{1, 2, 3, 4, 5, 6}

	b := a[1:4]
	b = append(b, 100)

	fmt.Println(a) // [1 2 3 4 100 6] append заменил значение в исходном массиве
	fmt.Println(b) // [2 3 4 100]

	// использование copy
	// copy(dst, src []T) int
	// copy(dst []byte, src string) int

	c := []int{1, 2, 3, 4, 5, 6}
	d := []int{}

	copy(d, c[1:4])
	fmt.Println(d)
	d = append(d, 100)

	fmt.Println(c) // [1 2 3 4 100 6] append заменил значение в исходном массиве
	fmt.Println(d) // [2 3 4 100]

	/*c := []int{1, 2, 0, 4}
	d := []int{}

	copy(d, c[:2]);


	//d := a[:2]
	//d = append(b, 3)

	fmt.Println(c) // {1,2,0,4}
	fmt.Println(d) // {1,2,3,4}
	*/

	/*

			var a = [...]int{0, 1, 2, 3, 4, 5, 6, 7}
		var s = make([]int, 6)
		var b = make([]byte, 5)
		n1 := copy(s, a[0:])            // n1 == 6, s is []int{0, 1, 2, 3, 4, 5}
		n2 := copy(s, s[2:])            // n2 == 4, s is []int{2, 3, 4, 5, 4, 5}
		n3 := copy(b, "Hello, World!")  // n3 == 5, b is []byte("Hello")
	*/

	/*
		Как устроен слайс внутри:
		type slice struct {
			ptr *T   // указатель на первый элемент подлежащего массива
			len int  // длина — сколько элементов "видно"
			cap int  // ёмкость — сколько влезает до реаллокации
		}
	*/

}
