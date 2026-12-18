# <h1 align="center">laporan Tugas Pendahuluan Modul 13</h1>
<p align="center">Luthfi Shibghotillah - 109092600003</p>

### 1. raport

```go
package main

import "fmt"

const NMAX = 999

type raport struct {
	matkul string
	nilai  int
}

type tabRapot [NMAX]raport

func nilaiHuruf(x int) string {
	if x > 80 {
		return "A"
	} else if x > 70 {
		return "AB"
	} else if x > 65 {
		return "B"
	} else if x > 60 {
		return "BC"
	} else if x > 50 {
		return "C"
	} else if x > 40 {
		return "D"
	} else {
		return "E"
	}
}

func rataRata(T tabRapot, n int) float64 {
	total := 0

	for i := 0; i < n; i++ {
		total += T[i].nilai
	}

	if n == 0 {
		return 0
	}

	return float64(total) / float64(n)
}

func main() {
	var T tabRapot
	var n int

	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].matkul, &T[i].nilai)
	}

	for i := 0; i < n; i++ {
		fmt.Println(T[i].matkul,
			T[i].nilai,
			nilaiHuruf(T[i].nilai))
	}

	fmt.Printf("Rata-rata nilai: %.2f\n",
		rataRata(T, n))
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/10-fungsi/tp/hasil/hasil%201%20fungsi.png)


#### Deskripsi
Seorang mahasiswa memiliki data raport yang berisi daftar mata kuliah dan nilai angka yang diperoleh. Buatlah program yang menampilkan setiap mata kuliah beserta nilai huruf-nya, kemudian menampilkan rata-rata nilai seluruh mata kuliah. 

## Kesimpulan


### 2. input nilai

```go
package main

import "fmt"

const NMAX = 100

type student struct {
	nim, nama string
	grade     float64
}

type students [NMAX]student

func cariNIM(T students, n int, nim string) int {
	for i := 0; i < n; i++ {
		if T[i].nim == nim {
			return i
		}
	}

	return -1
}

func rataRata(T students, n int) float64 {
	total := 0.0

	for i := 0; i < n; i++ {
		total += T[i].grade
	}

	if n == 0 {
		return 0
	}

	return total / float64(n)
}

func main() {
	var T students
	var nim, nama string
	var nilai float64
	n := 0

	for {
		fmt.Scan(&nim)

		if nim == "STOP" {
			break
		}

		fmt.Scan(&nama, &nilai)

		if cariNIM(T, n, nim) == -1 {
			if n < NMAX {
				T[n].nim = nim
				T[n].nama = nama
				T[n].grade = nilai
				n++
			}
		}
	}

	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %g\n",
			T[i].nim,
			T[i].nama,
			T[i].grade)
	}

	fmt.Printf("Rata-rata nilai: %.2f\n",
		rataRata(T, n))
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/10-fungsi/tp/hasil/hasil%202%20fungsi.png)


#### Deskripsi
Seorang dosen bernama Pak Albus harus mengejar deadline untuk input nilai ujian mahasiswa-mahasiswinya. Data mahasiswa dicatat dalam tipe bentukan berisi NIM dan nama (string) serta nilai (real).Karena terburu-buru, Pak Albus sering lupa bahwa data mahasiswa sudah pernah diinputkan sehingga terjadi data duplikat. Data dianggap duplikat jika NIM yang sama muncul lebih dari satu kali. Buatlah program untuk membersihkan data duplikat (hanya data pertama yang disimpan) dan menghitung rata-rata nilai dari data yang sudah bersih. 

## Kesimpulan
