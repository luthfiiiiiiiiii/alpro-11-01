# <h1 align="center">laporan praktikum Modul 10</h1>
<p align="center">Luthfi Shibghotillah - 109092600003</p>

### 1. gempa

```go
package main

import "fmt"

const NMAX = 999

type gempa struct {
	nama      string
	tahun     int
	magnitudo float64
}

type tabGempa [NMAX]gempa

func kategori(m float64) string {
	if m < 4.0 {
		return "Minor"
	} else if m < 6.0 {
		return "Sedang"
	} else if m < 7.0 {
		return "Kuat"
	} else {
		return "Besar"
	}
}

func rataMagnitudo(T tabGempa, n int) float64 {
	total := 0.0

	for i := 0; i < n; i++ {
		total += T[i].magnitudo
	}

	return total / float64(n)
}

func idxTerkuat(T tabGempa, n int) int {
	idx := 0

	for i := 1; i < n; i++ {
		if T[i].magnitudo > T[idx].magnitudo {
			idx = i
		}
	}

	return idx
}

func hitungKategori(T tabGempa, n int, k string) int {
	jumlah := 0

	for i := 0; i < n; i++ {
		if kategori(T[i].magnitudo) == k {
			jumlah++
		}
	}

	return jumlah
}

func main() {
	var T tabGempa
	var n int

	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nama, &T[i].tahun, &T[i].magnitudo)
	}

	for i := 0; i < n; i++ {
		fmt.Printf("%s %d %.1f %s\n",
			T[i].nama,
			T[i].tahun,
			T[i].magnitudo,
			kategori(T[i].magnitudo))
	}

	rata := rataMagnitudo(T, n)
	fmt.Printf("Rata-rata magnitudo: %.2f\n", rata)

	idx := idxTerkuat(T, n)
	fmt.Printf("Gempa terkuat: %s %d %.1f\n",
		T[idx].nama,
		T[idx].tahun,
		T[idx].magnitudo)

	jumlah := hitungKategori(T, n, "Besar")
	fmt.Println("Jumlah gempa kategori Besar:", jumlah)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/10-fungsi/unguided/hasil/hasil%20fungsi.png)


#### Deskripsi
Seorang peneliti memiliki data gempa bumi yang berisi nama wilayah, tahun kejadian, dan nilai magnitudo gempa. Peneliti ingin setiap gempa diberi kategori berdasarkan magnitudonya, lalu mengetahui rata-rata magnitudo, gempa terkuat, dan banyaknya gempa berkategori Besar.

## Kesimpulan
