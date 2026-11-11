package main

import "fmt"

func main() {
	var banyakDaun, lebar, tersempit int

	fmt.Scan(&banyakDaun)

	for i := 1 ; i <= banyakDaun ; i++ {

		fmt.Scan(&lebar)

		if i == 1 {
			tersempit = lebar
		} else if lebar < tersempit {
			tersempit = lebar
		}
	}

	fmt.Println(tersempit)
}