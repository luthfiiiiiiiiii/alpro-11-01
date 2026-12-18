# <h1 align="center">laporan Tugas Pendahuluan Modul 06</h1>
<p align="center">Luthfi Shibghotillah - 109092600003</p>

### 1. biaya

```go
package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)

	biaya := 10000000.0

	tahun := 1
	for tahun < n {
		biaya = biaya * 1.06
		tahun++
	}

	fmt.Printf("%.0f\n", biaya)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum)


#### Deskripsi

## Kesimpulan

### 2. deret

```go
package main

import "fmt"

func main() {
	
	var n int
	fmt.Scan(&n)

	jumlah := 0
	i := 1

	for i <= n {
		jumlah += i
		i++
	}

	fmt.Println(jumlah)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/)


#### Deskripsi

## Kesimpulan

### 3. duaTerendah

```go
package main

import "fmt"

func main() {

	var n, nilai int	
	var nama string

	fmt.Scan(&n)


	var namaMin1, namaMin2 string
	min1 := 999999
	min2 := 999999

	i := 1
	for i <= n {
		fmt.Scan(&nama, &nilai)

		if nilai < min1 {
			min2 = min1
			namaMin2 = namaMin1

			min1 = nilai
			namaMin1 = nama
		} else if nilai < min2 {
			min2 = nilai
			namaMin2 = nama
		}

		i++
	}

	fmt.Println(namaMin1)
	fmt.Println(namaMin2)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum)

#### Deskripsi

## Kesimpulan

### 4. lulus

```go
package main

import "fmt"

func main() {

		var nilai int

	for {
		fmt.Scan(&nilai)
		if nilai <= -1{
			fmt.Println("program selesai")
			break
		} 
		if nilai >= 60 {
			fmt.Println("anda lulus ujian")
		} else {
			fmt.Println("anda tidak lulus ujian")
		}
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum)

#### Deskripsi

## Kesimpulan
