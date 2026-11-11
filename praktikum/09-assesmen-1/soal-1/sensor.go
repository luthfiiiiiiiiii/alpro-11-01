package main

import "fmt"

func main() {
	var angka, angkaSama int
	var max, min, total, jumlah int

	fmt.Scan(&angkaSama)

	max = angkaSama
	min = angkaSama
	total = angkaSama
	jumlah = 1

	for {
		fmt.Scan(&angka)

		if angka == angkaSama {
			break
		}

		if angka > max {
			max = angka
		}

		if angka < min {
			min = angka
		}

		total += angka
		jumlah++

		angkaSama = angka
	}

	rata := float64(total) / float64(jumlah)

	fmt.Printf("%d %d %.2f\n", max, min, rata)
}