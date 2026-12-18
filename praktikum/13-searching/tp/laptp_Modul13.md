# <h1 align="center">laporan Tugas Pendahuluan Modul 13</h1>
<p align="center">Luthfi Shibghotillah - 109092600003</p>

### 1. digit puluhan

```go
package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func idxPuluhanMax(A arrInt, n int) int {
	idx := 0

	for i := 1; i < n; i++ {
		if puluhan(A[i]) > puluhan(A[idx]) {
			idx = i
		} else if puluhan(A[i]) == puluhan(A[idx]) {
			if A[i] > A[idx] {
				idx = i
			}
		}
	}

	return idx
}

func idxPuluhanMin(A arrInt, n int) int {
	idx := 0

	for i := 1; i < n; i++ {
		if puluhan(A[i]) < puluhan(A[idx]) {
			idx = i
		} else if puluhan(A[i]) == puluhan(A[idx]) {
			if A[i] < A[idx] {
				idx = i
			}
		}
	}

	return idx
}

func main() {
	var A arrInt
	var n int

	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	max := idxPuluhanMax(A, n)
	min := idxPuluhanMin(A, n)

	fmt.Println("Digit puluhan terbesar:", A[max])
	fmt.Println("Digit puluhan terkecil:", A[min])
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/13-searching/tp/hasiltp/hasil%201.png)


#### Deskripsi
Sebuah sistem pengolahan data angka ingin mencari bilangan dengan digit puluhan (digit kedua dari kanan) terbesar dan terkecil dari sekumpulan bilangan bulat positif.

## Kesimpulan
program menentukan digit puluhan yang terbesar dan terkecil dari beberapa angka yang diberikan

### 2. lomba

```go
package main

import "fmt"

const NMAX = 100

type Peserta struct {
	id, nama string
	nilai    int
	durasi   int
}

type TabPeserta [NMAX]Peserta

func idxTerbaik(T TabPeserta, n int) int {
	idx := 0

	for i := 1; i < n; i++ {
		if T[i].nilai > T[idx].nilai {
			idx = i
		} else if T[i].nilai == T[idx].nilai {
			if T[i].durasi < T[idx].durasi {
				idx = i
			}
		}
	}

	return idx
}

func idxTerendah(T TabPeserta, n int) int {
	idx := 0

	for i := 1; i < n; i++ {
		if T[i].nilai < T[idx].nilai {
			idx = i
		} else if T[i].nilai == T[idx].nilai {
			if T[i].durasi > T[idx].durasi {
				idx = i
			}
		}
	}

	return idx
}

func diAtasRata(T TabPeserta, n int) int {
	total := 0
	jumlah := 0

	for i := 0; i < n; i++ {
		total += T[i].nilai
	}

	rata := float64(total) / float64(n)

	for i := 0; i < n; i++ {
		if float64(T[i].nilai) > rata {
			jumlah++
		}
	}

	return jumlah
}

func main() {
	var T TabPeserta
	var n int

	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama,
			&T[i].nilai, &T[i].durasi)
	}

	terbaik := idxTerbaik(T, n)
	terendah := idxTerendah(T, n)
	jumlah := diAtasRata(T, n)

	fmt.Println("Peserta terbaik:")
	fmt.Println(T[terbaik].id, T[terbaik].nama,
		T[terbaik].nilai, T[terbaik].durasi)

	fmt.Println("Peserta dengan nilai terendah:")
	fmt.Println(T[terendah].id, T[terendah].nama,
		T[terendah].nilai, T[terendah].durasi)

	fmt.Println("Jumlah peserta di atas rata-rata:")
	fmt.Println(jumlah)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/13-searching/tp/hasiltp/hasil%202.png)


#### Deskripsi
program ini menentukan peserta terbaik, peserta dengan nilai terendah, dan banyak peserta yang memiliki nilai diatas rata rata

## Kesimpulan
program ini mencari peserta berdasarkan kriteria yang diberikan
