# <h1 align="center">laporan Tugas Pendahuluan Modul 14</h1>
<p align="center">Luthfi Shibghotillah - 109092600003</p>

### 1. digit puluhan

```go
package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func insertionSortPuluhan(A *arrInt, n int) {
	for i := 1; i < n; i++ {
		temp := A[i]
		j := i - 1

		for j >= 0 && (puluhan(A[j]) > puluhan(temp) ||
			(puluhan(A[j]) == puluhan(temp) && A[j] > temp)) {
			A[j+1] = A[j]
			j--
		}

		A[j+1] = temp
	}
}

func cariPuluhan(A arrInt, n, d int) {
	ada := false

	for i := 0; i < n; i++ {
		if puluhan(A[i]) == d {
			if ada {
				fmt.Print(" ")
			}
			fmt.Print(A[i])
			ada = true
		}
	}

	if !ada {
		fmt.Print("tidak ada")
	}

	fmt.Println()
}

func main() {
	var A arrInt
	var n, d int

	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	fmt.Scan(&d)

	insertionSortPuluhan(&A, n)

	fmt.Print("Data setelah sorting: ")
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(A[i])
	}
	fmt.Println()

	fmt.Printf("Bilangan dengan digit puluhan %d:\n", d)
	cariPuluhan(A, n, d)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/14-sorting/tp/hasiltp/hasil%201.png)


#### Deskripsi
Sebuah sistem pengolahan data angka ingin mengurutkan sekumpulan bilangan bulat positif menggunakan metode Insertion Sort Modifikasi. Pengurutan dilakukan berdasarkan digit puluhan (digit kedua dari kanan) secara ascending. Jika terdapat dua bilangan dengan digit puluhan yang sama, bilangan diurutkan berdasarkan nilainya secara ascending. Setelah data terurut, program mencari semua bilangan yang memiliki digit puluhan D menggunakan Sequential Search.

## Kesimpulan
program melakukan sorting dengan insertion dan sequential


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

func selectionSortPeserta(T *TabPeserta, n int) {
	for i := 0; i < n-1; i++ {
		idx := i

		for j := i + 1; j < n; j++ {
			if T[j].nilai > T[idx].nilai {
				idx = j
			} else if T[j].nilai == T[idx].nilai {
				if T[j].durasi < T[idx].durasi {
					idx = j
				}
			}
		}

		T[i], T[idx] = T[idx], T[i]
	}
}

func cariID(T TabPeserta, n int, id string) int {
	for i := 0; i < n; i++ {
		if T[i].id == id {
			return i
		}
	}

	return -1
}

func main() {
	var T TabPeserta
	var n int
	var idCari string

	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama,
			&T[i].nilai, &T[i].durasi)
	}

	fmt.Scan(&idCari)

	selectionSortPeserta(&T, n)

	fmt.Println("Data setelah diurutkan:")

	for i := 0; i < n; i++ {
		fmt.Println(T[i].id, T[i].nama,
			T[i].nilai, T[i].durasi)
	}

	idx := cariID(T, n, idCari)

	if idx == -1 {
		fmt.Println("ID peserta tidak ditemukan")
	} else {
		fmt.Printf("Peserta %s (%s) berada di peringkat ke-%d\n",
			T[idx].id, T[idx].nama, idx+1)
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/14-sorting/tp/hasiltp/hasil%202.png)

#### Deskripsi
 Panitia sebuah lomba coding ingin mengelola data peserta lomba. Setiap peserta memiliki ID, nama, nilai akhir tes, dan durasi pengerjaan tes (dalam menit). Panitia ingin mengurutkan data peserta menggunakan metode Selection Sort berdasarkan nilai akhir secara descending; jika nilai sama, diurutkan berdasarkan durasi pengerjaan lebih cepat (ascending). Setelah itu, panitia ingin mengetahui peringkat seorang peserta berdasarkan ID-nya menggunakan Sequential Search.

## Kesimpulan
program melakukan sorting dengan insertion dan sequential