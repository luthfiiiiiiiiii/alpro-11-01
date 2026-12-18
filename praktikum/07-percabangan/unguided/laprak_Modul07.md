# <h1 align="center">laporan praktikum Modul 07</h1>
<p align="center">Luthfi Shibghotillah - 109092600003</p>

### 1. besok

```go
package main

import "fmt"

func main() {
	var tgl, bln, thn int

	fmt.Scan(&tgl, &bln, &thn)

	kabisat := (thn%4 == 0 && thn%100 != 0) || (thn%400 == 0)

	hariMax := 0

	switch bln {
	case 1, 3, 5, 7, 8, 10, 12:
		hariMax = 31
	case 4, 6, 9, 11:
		hariMax = 30
	case 2:
		if kabisat {
			hariMax = 29
		} else {
			hariMax = 28
		}
	default:
		fmt.Println("Tidak valid")
		return
	}

	if tgl < 1 || tgl > hariMax {
		fmt.Println("Tidak valid")
		return
	}

	fmt.Println("Valid")

	tgl++

	if tgl > hariMax {
		tgl = 1
		bln++

		if bln > 12 {
			bln = 1
			thn++
		}
	}

	fmt.Printf("%d/%d/%d\n", tgl, bln, thn)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/07-percabangan/unguided/hasil/hasil%20soal%201.png)


#### Deskripsi
program ini menentukan valid atau tidaknya tanggal, bulan, dan tahun yang dimasukan

## Kesimpulan
menentukan tanggal, bulan, dan tahun


### 1. parkir

```go
package main

import "fmt"

func main() {
	var kendaraan string
	var jam int
	var total int

	fmt.Scan(&kendaraan, &jam)

	if kendaraan == "Mobil" {
		total = 5000

		if jam > 1 {
			total += (jam - 1) * 3000
		}

		if jam > 24 {
			total += 50000
		}

		fmt.Println(total)

	} else if kendaraan == "Motor" {
		total = 3000

		if jam > 1 {
			total += (jam - 1) * 2000
		}

		if jam > 24 {
			total += 30000
		}

		fmt.Println(total)
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/07-percabangan/unguided/hasil/hasil%20soal%202.png)


#### Deskripsi
program ini berfungsi untuk menentukan total biaya parkir motor atau mobil berdasarkan lama parkirnya

## Kesimpulan
biaya parkir akan dikalikan dengan lama waktu yang berlalu dan berdasarkan ketentuan motor atau mobil