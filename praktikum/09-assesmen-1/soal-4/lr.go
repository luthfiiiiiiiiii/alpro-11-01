package main

import "fmt"

func prima(n int) bool {
	if n < 2 {
		return false
	}

	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}

	return true
}

func nonDecreasing(n int) bool {
	if n < 10 {
		return true
	}

	var digit [20]int
	idx := 0

	for n > 0 {
		digit[idx] = n % 10
		n /= 10
		idx++
	}

	for i := idx - 1; i > 0; i-- {
		if digit[i] > digit[i-1] {
			return false
		}
	}

	return true
}

func jumlahDigit(n int) int {
	if n == 0 {
		return 0
	}

	jumlah := 0

	for n > 0 {
		jumlah += n % 10
		n /= 10
	}

	return jumlah
}

func main() {
	var L, R int
	var hasil int

	fmt.Scan(&L, &R)

	for i := L; i <= R; i++ {
		if nonDecreasing(i) && prima(jumlahDigit(i)) {
			hasil++
		}
	}

	fmt.Println(hasil)
}