package main

import "fmt"

func main() {

	var simbolKendaraan string
	var motor, mobil, truk_bus int

	for {
		fmt.Scan(&simbolKendaraan)

		if simbolKendaraan == "M" {
			motor++
		} else if simbolKendaraan == "K" {
			mobil++
		} else if simbolKendaraan == "T" {
			truk_bus++
		} else {
			break
		}
	}

	fmt.Println("tipe M : ",motor)
	fmt.Println("tipe K : ",mobil)
	fmt.Println("tipe T : ",truk_bus)
}