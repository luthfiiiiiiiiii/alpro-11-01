package main
import "fmt"

const NMAX int = 1000

type tabArray [NMAX]int

func mencarimodus(A tabArray, n int) {
	var modus, frekuensi int
	var status bool

	for i := 0; i < n; i++ {
		kemunculan := 0

		for j := 0; j < n; j++ {
			if A[i] == A[j] {
				kemunculan++
			}
		}

		if kemunculan > frekuensi {
			frekuensi = kemunculan
			modus = A[i]
		}
	}

	if frekuensi <= 1 {
		fmt.Println("array bilangan tidak memiliki modus")
	} else {
		status = true
	}

	if status {
		fmt.Println(modus)
		fmt.Println(frekuensi)
	}
}

func main() {
	var n int
	var A tabArray

	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	mencarimodus(A, n)
}