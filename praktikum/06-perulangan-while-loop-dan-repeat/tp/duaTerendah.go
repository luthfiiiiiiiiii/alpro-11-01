package main

import "fmt"

func main() {

	var n, nilai int	
	var nama string

	fmt.Scan(&n)


	var namaMin1, namaMin2 string
	min1 := 999999
	min2 := 999999

	i := 1
	for i <= n {
		fmt.Scan(&nama, &nilai)

		if nilai < min1 {
			min2 = min1
			namaMin2 = namaMin1

			min1 = nilai
			namaMin1 = nama
		} else if nilai < min2 {
			min2 = nilai
			namaMin2 = nama
		}

		i++
	}

	fmt.Println(namaMin1)
	fmt.Println(namaMin2)
}