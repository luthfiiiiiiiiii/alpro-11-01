# <h1 align="center">laporan praktikum Modul 06</h1>
<p align="center">Luthfi Shibghotillah - 109092600003</p>

### 1. penonton

```go
package main

import "fmt"

const NMAX = 100

type Penonton struct {
	ID         int
	NomorKursi int
	Nama       string
}

type arrPenonton [NMAX]Penonton

func selectionSortKursi(T *arrPenonton, n int) {
	for i := 0; i < n-1; i++ {
		idx := i

		for j := i + 1; j < n; j++ {
			if T[j].NomorKursi < T[idx].NomorKursi {
				idx = j
			}
		}

		T[i], T[idx] = T[idx], T[i]
	}
}

func cariKursi(T arrPenonton, n, k int) int {
	kiri := 0
	kanan := n - 1

	for kiri <= kanan {
		tengah := (kiri + kanan) / 2

		if T[tengah].NomorKursi == k {
			return tengah
		} else if T[tengah].NomorKursi < k {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}

	return -1
}

func main() {
	var T arrPenonton
	var n, q, k int

	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}

	selectionSortKursi(&T, n)

	fmt.Println("=== DAFTAR PENONTON (URUT NOMOR KURSI) ===")

	for i := 0; i < n; i++ {
		fmt.Printf("Kursi %d: %s (ID %d)\n",
			T[i].NomorKursi, T[i].Nama, T[i].ID)
	}

	fmt.Scan(&q)

	fmt.Println("=== HASIL PENCARIAN ===")

	for i := 0; i < q; i++ {
		fmt.Scan(&k)

		idx := cariKursi(T, n, k)

		if idx == -1 {
			fmt.Printf("Kursi %d kosong\n", k)
		} else {
			fmt.Printf("Kursi %d ditempati %s\n",
				k, T[idx].Nama)
		}
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/14-sorting/unguided/hasil/hasil.png)


#### Deskripsi
Panitia sebuah konser menyimpan data penonton yang terdiri dari ID, nama, dan nomor kursi (setiap nomor kursi hanya ditempati satu penonton). Petugas di pintu masuk sering ditanya "kursi nomor sekian sudah ada yang menempati atau belum?". Bantu panitia dengan membuat program yang:
1.mengurutkan data penonton berdasarkan nomor kursi secara ascending menggunakan Selection Sort;
2.menampilkan daftar penonton yang sudah terurut;
3.menjawab Q pertanyaan nomor kursi menggunakan Binary Search berdasarkan nomor kursi.

## Kesimpulan
program melakukan sorting berdasarkan kriteria yang diberikan
