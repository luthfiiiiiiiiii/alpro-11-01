package main

import "fmt"

const NMAX = 100

type applicant struct {
	id           string
	name         string
	nilai    float64
	durasi int
}

type applicants [NMAX]applicant

func lolos(A *applicants, n int, batas float64, B *applicants, m *int) {
	*m = 0

	for i := 0; i < n; i++ {
		if A[i].nilai >= batas {
			B[*m] = A[i]
			*m++
		}
	}
}

func rataDurasi(B applicants, m int) float64 {
	if m == 0 {
		return 0
	}

	total := 0

	for i := 0; i < m; i++ {
		total += B[i].durasi
	}

	return float64(total) / float64(m)
}

func main() {
	var A, B applicants
	var n, m int
	var batas float64

	n = 0

	for n < NMAX {
		fmt.Scan(&A[n].id)

		if A[n].id == "END" {
			break
		}

		fmt.Scan(&A[n].name, &A[n].nilai, &A[n].durasi)
		n++
	}

	fmt.Scan(&batas)

	lolos(&A, n, batas, &B, &m)

	fmt.Println("Data awal:")
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %.1f %d\n",
			A[i].id, A[i].name, A[i].nilai, A[i].durasi)
	}

	if m == 0 {
		fmt.Println("Tidak ada pelamar yang lolos")
	} else {
		fmt.Printf("Pelamar lolos (hasil >= %.1f):\n", batas)

		for i := 0; i < m; i++ {
			fmt.Printf("%s %s %.1f %d\n",
				B[i].id, B[i].name, B[i].nilai, B[i].durasi)
		}

		fmt.Printf("Jumlah pelamar yang lolos: %d\n", m)
		fmt.Printf("Rata-rata durasi: %.2f menit\n", rataDurasi(B, m))
	}
}