# <h1 align="center">laporan praktikum Modul 12</h1>
<p align="center">Luthfi Shibghotillah - 109092600003</p>

### 1. perpustakaan

```go
package main

import "fmt"

const NMAX int = 100

type book struct {
	code     string
	title    string
	borrowed int
	pages    int
}

type books [NMAX]book

func bacaData(T *books, n *int) {
	*n = 0

	for {
		var kode string
		fmt.Scan(&kode)

		if kode == "SELESAI" {
			break
		}

		fmt.Scan(
			&T[*n].title,
			&T[*n].borrowed,
			&T[*n].pages,
		)

		T[*n].code = kode
		*n++
	}
}

func cetakData(T books, n int) {
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %d %d\n",
			T[i].code,
			T[i].title,
			T[i].borrowed,
			T[i].pages)
	}
}

func hapusBuku(T *books, n *int, x int) {
	i := 0

	for i < *n {
		if T[i].borrowed < x {
			for j := i; j < *n-1; j++ {
				T[j] = T[j+1]
			}
			*n--
		} else {
			i++
		}
	}
}

func totalPinjam(T books, n int) int {
	total := 0

	for i := 0; i < n; i++ {
		total += T[i].borrowed
	}

	return total
}

func idxFavorit(T books, n int) int {
	idx := 0

	for i := 1; i < n; i++ {
		if T[i].borrowed > T[idx].borrowed {
			idx = i
		} else if T[i].borrowed == T[idx].borrowed {
			if T[i].pages < T[idx].pages {
				idx = i
			}
		}
	}

	return idx
}

func main() {
	var T books
	var n, x int

	bacaData(&T, &n)

	fmt.Scan(&x)

	fmt.Println("Data awal:")
	cetakData(T, n)

	hapusBuku(&T, &n, x)

	fmt.Printf("Data setelah penghapusan (peminjaman >= %d):\n", x)

	if n == 0 {
		fmt.Println("Tidak ada buku tersisa")
		return
	}

	cetakData(T, n)

	fmt.Printf("Total peminjaman: %d\n", totalPinjam(T, n))

	idx := idxFavorit(T, n)

	fmt.Println("Buku paling sering dipinjam:")
	fmt.Printf("%s %s %d %d\n",
		T[idx].code,
		T[idx].title,
		T[idx].borrowed,
		T[idx].pages)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/12-array/unguided/hasil.png)


#### Deskripsi
menghapus dari array semua buku yang jumlah peminjamannya kurang dari batas X, lalu menampilkan total peminjaman dan buku paling sering dipinjam dari data yang tersisa. Jika terdapat beberapa buku dengan jumlah peminjaman tertinggi yang sama, pilih buku dengan jumlah halaman lebih sedikit.

## Kesimpulan
merapihkan array
