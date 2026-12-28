package main

import "fmt"

// Prosedur pengurutan menggunakan Bubble Sort
func bubbleSort(a []int, n int) {
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if a[j] > a[j+1] {
				a[j], a[j+1] = a[j+1], a[j]
			}
		}
	}
}

// Fungsi mencari median
func cariMedian(a []int, n int) float64 {
	if n%2 == 1 {
		return float64(a[n/2])
	} else {
		return float64(a[n/2-1]+a[n/2]) / 2
	}
}

func main() {
	var n int
	fmt.Scan(&n)

	if n <= 0 {
		return
	}

	a := make([]int, n)

	for i := 0; i < n; i++ {
		fmt.Scan(&a[i])
	}

	bubbleSort(a, n)

	median := cariMedian(a, n)

	fmt.Println(median)
}