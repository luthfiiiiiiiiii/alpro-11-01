package main

import "fmt"

func main() {
	var kendaraan string
	var jam int
	var total int

	fmt.Scan(&kendaraan, &jam)

	if kendaraan == "Mobil" {
		total = 5000

		if jam > 1 {
			total += (jam - 1) * 3000
		}

		if jam > 24 {
			total += 50000
		}

		fmt.Println(total)

	} else if kendaraan == "Motor" {
		total = 3000

		if jam > 1 {
			total += (jam - 1) * 2000
		}

		if jam > 24 {
			total += 30000
		}

		fmt.Println(total)
	}
}