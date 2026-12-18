# <h1 align="center">laporan Tugas Pendahuluan Modul 10</h1>
<p align="center">Luthfi Shibghotillah - 109092600003</p>

### 1. sekolah

```go
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const NMAX = 1001

type tabMurid [NMAX]string

func cariMurid(T tabMurid, n int, nama string,
	posisi *int, ketemu *bool) {

	*posisi = -1
	*ketemu = false

	for i := 0; i < n; i++ {
		if T[i] == nama {
			*posisi = i + 1
			*ketemu = true
			return
		}
	}
}

func hitungHuruf(T tabMurid, n int, h byte,
	jumlah *int) {

	*jumlah = 0

	for i := 0; i < n; i++ {
		if len(T[i]) > 0 && T[i][0] == h {
			*jumlah++
		}
	}
}

func main() {
	var T tabMurid
	var n, posisi, jumlah int
	var ketemu bool

	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	n, _ = strconv.Atoi(strings.TrimSpace(scanner.Text()))

	for i := 0; i < n; i++ {
		scanner.Scan()
		T[i] = strings.TrimSpace(scanner.Text())
	}

	scanner.Scan()
	nama := strings.TrimSpace(scanner.Text())

	scanner.Scan()
	huruf := strings.TrimSpace(scanner.Text())

	cariMurid(T, n, nama, &posisi, &ketemu)

	if ketemu {
		fmt.Printf("Murid terdaftar dan berada di urutan absen ke-%d\n",
			posisi)
	} else {
		fmt.Println("Murid tidak terdaftar")
	}

	if len(huruf) > 0 {
		hitungHuruf(T, n, huruf[0], &jumlah)

		fmt.Printf("Jumlah murid dengan huruf awal %s: %d\n",
			huruf, jumlah)
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/10-fungsi/tp/hasil/hasil%202%20prosedur.png)


#### Deskripsi
Sebuah sekolah menyimpan daftar nama murid berdasarkan urutan absen. Buatlah program untuk mencari apakah seorang murid terdaftar, sekaligus menghitung banyaknya murid yang namanya diawali huruf yang sama dengan huruf pertama nama yang dicari.

## Kesimpulan


### 2. penduduk

```go
package main

import "fmt"

const NMAX = 1000

type penduduk struct {
	nama  string
	tahun int
	kota  string
}

type tabPenduduk [NMAX]penduduk

func cariTahun(T tabPenduduk, n, th int, idx *int) {
	*idx = -1

	for i := 0; i < n; i++ {
		if T[i].tahun == th {
			*idx = i
			return
		}
	}
}

func tertuaTermuda(T tabPenduduk, n int,
	tua, muda *penduduk) {

	*tua = T[0]
	*muda = T[0]

	for i := 1; i < n; i++ {

		if T[i].tahun < tua.tahun {
			*tua = T[i]
		}

		if T[i].tahun > muda.tahun {
			*muda = T[i]
		}
	}
}

func main() {
	var T tabPenduduk
	var n, th, idx int
	var tua, muda penduduk

	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nama,
			&T[i].tahun,
			&T[i].kota)
	}

	fmt.Scan(&th)

	cariTahun(T, n, th, &idx)

	if idx == -1 {
		fmt.Println("Data tidak ditemukan")
	} else {
		fmt.Printf("%s %d %s ditemukan di index ke-%d\n",
			T[idx].nama,
			T[idx].tahun,
			T[idx].kota,
			idx)
	}

	tertuaTermuda(T, n, &tua, &muda)

	fmt.Printf("Penduduk tertua: %s (%d)\n",
		tua.nama, tua.tahun)

	fmt.Printf("Penduduk termuda: %s (%d)\n",
		muda.nama, muda.tahun)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/10-fungsi/tp/hasil/hasil%202%20prosedur.png)


#### Deskripsi
Sebuah program digunakan untuk menyimpan data penduduk yang terdiri dari nama, tahun lahir, dan kota asal. Program akan mencari data penduduk berdasarkan tahun lahir, lalu menampilkan penduduk tertua dan termuda.

## Kesimpulan
