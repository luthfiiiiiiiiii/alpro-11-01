// package main
// import "fmt"
// const nMax = 1000
// type wisudawan struct {
// 	nim string
// 	nama string
// 	eprt float32
// 	semester int8
// 	ipk float32
// }





package main

import (
	"fmt"
)

const MAX = 1000

type Wisudawan struct {
	NIM      string
	Nama     string
	EPRT     int
	Semester int
	IPK      float64
}

// Procedure untuk mengisi data
func isiData(data *[MAX]Wisudawan, n *int) {
	var nim string

	*n = 0

	for {
		fmt.Print("Masukkan NIM (atau none untuk selesai): ")
		fmt.Scan(&nim)

		if nim == "none" {
			break
		}

		data[*n].NIM = nim

		fmt.Print("Masukkan Nama: ")
		fmt.Scan(&data[*n].Nama)

		fmt.Print("Masukkan EPRT: ")
		fmt.Scan(&data[*n].EPRT)

		fmt.Print("Masukkan Jumlah Semester: ")
		fmt.Scan(&data[*n].Semester)

		fmt.Print("Masukkan IPK: ")
		fmt.Scan(&data[*n].IPK)

		*n++
	}
}

// Function mencari EPRT tertinggi
func eprtTertinggi(data [MAX]Wisudawan, n int) int {
	max := data[0].EPRT

	for i := 1; i < n; i++ {
		if data[i].EPRT > max {
			max = data[i].EPRT
		}
	}

	return max
}

// Function mencari IPK terendah
func ipkTerendah(data [MAX]Wisudawan, n int) float64 {
	min := data[0].IPK

	for i := 1; i < n; i++ {
		if data[i].IPK < min {
			min = data[i].IPK
		}
	}

	return min
}

// Function menghitung rata-rata semester
func rataSemester(data [MAX]Wisudawan, n int) float64 {
	total := 0

	for i := 0; i < n; i++ {
		total += data[i].Semester
	}

	return float64(total) / float64(n)
}

func main() {
	var data [MAX]Wisudawan
	var n int

	isiData(&data, &n)

	if n == 0 {
		fmt.Println("Tidak ada data")
		return
	}

	fmt.Printf("EPRT tertinggi : %d\n", eprtTertinggi(data, n))
	fmt.Printf("IPK terendah   : %.2f\n", ipkTerendah(data, n))
	fmt.Printf("Rata semester  : %.2f\n", rataSemester(data, n))
}