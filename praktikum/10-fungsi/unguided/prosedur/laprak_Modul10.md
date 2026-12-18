# <h1 align="center">laporan praktikum Modul 10</h1>
<p align="center">Luthfi Shibghotillah - 109092600003</p>

### 1. nim

```go
package main

import "fmt"

const NMAX = 2002

type tabNIM [NMAX]int

func cariNIM(T tabNIM, n, x int, idx *int) {
	*idx = -1

	for i := 0; i < n; i++ {
		if T[i] == x {
			*idx = i
			return
		}
	}
}

func ubahNIM(T *tabNIM, idx, baru int) {
	T[idx] = baru
}

func cetak(T tabNIM, n int) {
	for i := 0; i < n; i++ {
		fmt.Println(T[i])
	}
}

func main() {
	var T tabNIM
	var n, x, baru, idx int

	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i])
	}

	fmt.Scan(&x)

	cariNIM(T, n, x, &idx)

	if idx == -1 {
		fmt.Println("NIM tidak ditemukan dalam sistem")
	} else {
		fmt.Scan(&baru)

		fmt.Printf("Mahasiswa dengan NIM %d terdaftar pada posisi ke-%d\n",
			x, idx+1)

		ubahNIM(&T, idx, baru)

		fmt.Println("Daftar NIM setelah terjadi perubahan data:")
		cetak(T, n)
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/13-searching/unguided/hasil/hasil.png)


#### Deskripsi
Sistem akademik universitas menyimpan daftar NIM mahasiswa. Buatlah program untuk mencari apakah seorang mahasiswa terdaftar berdasarkan NIM-nya. Jika mahasiswa ditemukan, NIM mahasiswa tersebut diubah dengan NIM pengganti.

## Kesimpulan
