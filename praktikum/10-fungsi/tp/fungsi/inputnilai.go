package main

import "fmt"

const NMAX = 100

type student struct {
	nim, nama string
	grade     float64
}

type students [NMAX]student

func cariNIM(T students, n int, nim string) int {
	for i := 0; i < n; i++ {
		if T[i].nim == nim {
			return i
		}
	}

	return -1
}

func rataRata(T students, n int) float64 {
	total := 0.0

	for i := 0; i < n; i++ {
		total += T[i].grade
	}

	if n == 0 {
		return 0
	}

	return total / float64(n)
}

func main() {
	var T students
	var nim, nama string
	var nilai float64
	n := 0

	for {
		fmt.Scan(&nim)

		if nim == "STOP" {
			break
		}

		fmt.Scan(&nama, &nilai)

		if cariNIM(T, n, nim) == -1 {
			if n < NMAX {
				T[n].nim = nim
				T[n].nama = nama
				T[n].grade = nilai
				n++
			}
		}
	}

	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %g\n",
			T[i].nim,
			T[i].nama,
			T[i].grade)
	}

	fmt.Printf("Rata-rata nilai: %.2f\n",
		rataRata(T, n))
}