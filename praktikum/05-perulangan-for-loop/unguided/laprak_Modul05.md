# <h1 align="center">laporan praktikum modul 05</h1>
<p align="center">Luthfi Shibghotillah - 109092600003</p>

### 1. ecct

```go
package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)

	jumlahLolos := 0

	for i := 1; i <= n; i++ {
		var PI, V, GA, FS, CI, TC int

		fmt.Scan(&PI, &V, &GA, &FS, &CI, &TC)

		total := PI + V + GA + FS + CI + TC
		rataRata := float64(total) / 6.0

		if rataRata >= 3.33 {
			fmt.Println("Ya")
			jumlahLolos++
		} else {
			fmt.Println("Tidak")
		}
	}

	fmt.Println(jumlahLolos)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/05-perulangan-for-loop/unguided/)


#### Deskripsi

## Kesimpulan

### 2. prima

```go
package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)

	jumlahFaktor := 0

	fmt.Print("Faktor dari ", n, " adalah : ")

	for i := 1; i <= n; i++ {
		if n%i == 0 {
			fmt.Print(i, " ")
			jumlahFaktor++
		}
	}

	fmt.Println()

	if jumlahFaktor == 2 {
		fmt.Println("ya, bilangan tersebut adalah bilangan prima")
	} else {
		fmt.Println("Tidak, bilangan tersebut bukan bilangan prima")
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/05-perulangan-for-loop/unguided/)

#### Deskripsi

## Kesimpulan
