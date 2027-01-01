# <h1 align="center">laporan Tugas Pendahuluan Modul 12</h1>
<p align="center">Luthfi Shibghotillah - 109092600003</p>

### 1. pelamar

```go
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
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/12-array/tp/hasil_pelamar.png)


#### Deskripsi
Data pelamar disimpan dalam tipe bentukan berisi ID dan nama (string), nilai tes (real, 0–100), dan durasi pengerjaan (integer, dalam menit). menyalin pelamar yang nilainya memenuhi batas kelulusan ke array kedua, lalu menghitung jumlah dan rata-rata durasi pengerjaan pelamar yang lolos.

## Kesimpulan
kesimpulannya adalah pelamar yang memenuhi persyaratan lolos akan disalin, lalu dihitung jumlah dan rata-rata durasi pengerjaannya


### 2. nama

```go
package main

import "fmt"

const NMAX = 9999

type arrString [NMAX]string

func bacaData(A *arrString, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func cetakData(A arrString, n int) {
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(A[i])
	}
	fmt.Println(".")
}

func sisipData(A *arrString, n *int, p int, x string) {
	if *n >= NMAX || p < 1 || p > *n+1 {
		return
	}

	for i := *n; i >= p; i-- {
		A[i] = A[i-1]
	}

	A[p-1] = x
	*n++
}

func hapusData(A *arrString, n *int, q int) {
	if *n == 0 || q < 1 || q > *n {
		return
	}

	for i := q - 1; i < *n-1; i++ {
		A[i] = A[i+1]
	}

	*n--
}

func main() {
	var A arrString
	var n, p, q int
	var x string

	fmt.Scan(&n)

	if n < 1 || n > NMAX {
		return
	}

	bacaData(&A, n)

	fmt.Scan(&p, &x)
	fmt.Scan(&q)

	fmt.Print("Data awal: ")
	cetakData(A, n)

	sisipData(&A, &n, p, x)

	fmt.Print("Setelah penyisipan: ")
	cetakData(A, n)

	hapusData(&A, &n, q)

	fmt.Print("Setelah penghapusan: ")
	cetakData(A, n)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/12-array/tp/hasil_nama.png)


#### Deskripsi
Diberikan N buah nama (1 ≤ N < 9999) yang disimpan dalam array. Lakukan operasi penyisipan sebuah nama baru pada posisi P, kemudian penghapusan nama pada posisi Q. Posisi dihitung mulai dari 1. Tampilkan isi array sebelum dan setelah setiap operasi.

## Kesimpulan
menyisipkan nama yang baru ke suatu posisi, lalu menghapus suatu nama pada posisi lain