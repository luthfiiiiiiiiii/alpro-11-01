package main

import "fmt"

type Pembalap struct {
	nama      string
	waktuLap  float64
	topSpeed  int
	pitStop   int
	poin      int
}

func cariEkstrim(A []Pembalap, n int) {
	if n == 0 {
		fmt.Println("Data kosong")
		return
	}

	idxMaxSpeed := 0
	idxMinSpeed := 0
	idxLapCepat := 0

	for i := 1; i < n; i++ {

		if A[i].topSpeed > A[idxMaxSpeed].topSpeed {
			idxMaxSpeed = i
		}

		if A[i].topSpeed < A[idxMinSpeed].topSpeed {
			idxMinSpeed = i
		}

		if A[i].waktuLap < A[idxLapCepat].waktuLap {
			idxLapCepat = i
		}
	}

	fmt.Println(A[idxMaxSpeed].nama)
	fmt.Println(A[idxMinSpeed].nama)

	p := A[idxLapCepat]
	fmt.Printf("%s %.2f %d %d %d\n",
		p.nama, p.waktuLap, p.topSpeed, p.pitStop, p.poin)
}

func main() {
	var n int
	fmt.Scan(&n)

	var data [100]Pembalap

	for i := 0; i < n; i++ {
		fmt.Scan(
			&data[i].nama,
			&data[i].waktuLap,
			&data[i].topSpeed,
			&data[i].pitStop,
			&data[i].poin,
		)
	}

	cariEkstrim(data[:], n)
}