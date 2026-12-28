package main

import "fmt"

// Prosedur Insertion Sort
func insertionSort(a []int, n int) {
	var i, j, key int

	for i = 1; i < n; i++ {
		key = a[i]
		j = i - 1

		for j >= 0 && a[j] > key {
			a[j+1] = a[j]
			j--
		}

		a[j+1] = key
	}
}

// Fungsi mencari modus
func cariModus(a []int, n int) int {
	modus := a[0]
	frekMax := 1
	frek := 1

	for i := 1; i < n; i++ {
		if a[i] == a[i-1] {
			frek++
		} else {
			frek = 1
		}

		if frek > frekMax {
			frekMax = frek
			modus = a[i]
		}
	}

	return modus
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

	insertionSort(a, n)

	modus := cariModus(a, n)

	fmt.Println(modus)
}