package main

import "fmt"

func main() {
	var tgl, bln, thn int

	fmt.Scan(&tgl, &bln, &thn)

	kabisat := (thn%4 == 0 && thn%100 != 0) || (thn%400 == 0)

	hariMax := 0

	switch bln {
	case 1, 3, 5, 7, 8, 10, 12:
		hariMax = 31
	case 4, 6, 9, 11:
		hariMax = 30
	case 2:
		if kabisat {
			hariMax = 29
		} else {
			hariMax = 28
		}
	default:
		fmt.Println("Tidak valid")
		return
	}

	if tgl < 1 || tgl > hariMax {
		fmt.Println("Tidak valid")
		return
	}

	fmt.Println("Valid")

	tgl++

	if tgl > hariMax {
		tgl = 1
		bln++

		if bln > 12 {
			bln = 1
			thn++
		}
	}

	fmt.Printf("%d/%d/%d\n", tgl, bln, thn)
}