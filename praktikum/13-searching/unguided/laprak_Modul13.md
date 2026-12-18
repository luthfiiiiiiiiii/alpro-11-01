# <h1 align="center">laporan praktikum Modul 13</h1>
<p align="center">Luthfi Shibghotillah - 109092600003</p>

### 1. penonton

```go
package main

import "fmt"

const NMAX = 100

type Penonton struct {
	ID          int
	NomorKursi  int
	Nama        string
}

type arrPenonton [NMAX]Penonton

func idxGanjilMin(T arrPenonton, n int) int {
	idx := -1

	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 != 0 {
			if idx == -1 || T[i].NomorKursi < T[idx].NomorKursi {
				idx = i
			}
		}
	}

	return idx
}

func idxGenapMax(T arrPenonton, n int) int {
	idx := -1

	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 == 0 {
			if idx == -1 || T[i].NomorKursi > T[idx].NomorKursi {
				idx = i
			}
		}
	}

	return idx
}

func cetakPenonton(p Penonton) {
	fmt.Printf("ID: %d | Nama: %s | Kursi: %d\n",
		p.ID, p.Nama, p.NomorKursi)
}

func main() {
	var T arrPenonton
	var n int

	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}

	ganjil := idxGanjilMin(T, n)
	genap := idxGenapMax(T, n)

	fmt.Println("=== KURSI GANJIL (NOMOR TERKECIL) ===")

	if ganjil == -1 {
		fmt.Println("Tidak ada penonton kursi ganjil")
	} else {
		cetakPenonton(T[ganjil])
	}

	fmt.Println("=== KURSI GENAP (NOMOR TERBESAR) ===")

	if genap == -1 {
		fmt.Println("Tidak ada penonton kursi genap")
	} else {
		cetakPenonton(T[genap])
	}
}

```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/13-searching/unguided/hasil/hasil.png)


#### Deskripsi
program ini mengatur penonton konser yang akan masuk ke dalam auditorium

## Kesimpulan
array menampung nama nama penonton yang mengikuti konser, program searching mencari nama penonton berdasarkan kriteria yang diberi
