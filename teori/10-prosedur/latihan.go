package main

import "fmt"

func pecahUang(uang int, k10, k2, k1 *int) {
	sisa := uang

	*k10 = sisa / 10000
	sisa = sisa % 10000

	*k2 = sisa / 2000
	sisa = sisa % 2000

	*k1 = sisa / 1000
}

func main() {
	var uang int
	var k10, k2, k1 int

	fmt.Scan(&uang)

	pecahUang(uang, &k10, &k2, &k1)

	fmt.Printf("%d lembar 10000\n", k10)
	fmt.Printf("%d lembar 2000\n", k2)
	fmt.Printf("%d lembar 1000\n", k1)
}