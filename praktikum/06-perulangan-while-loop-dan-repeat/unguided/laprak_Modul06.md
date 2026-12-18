# <h1 align="center">laporan praktikum Modul 06</h1>
<p align="center">Luthfi Shibghotillah - 109092600003</p>

### 1. atm

```go
package main

import "fmt"

func main() {
	passwordBenar := "1234"
	password := ""
	kesempatan := 3
	login := false
	saldo := 10000000

	// Proses Login
	for kesempatan > 0 && !login {
		fmt.Print("Masukkan password ATM: ")
		fmt.Scan(&password)

		if password == passwordBenar {
			login = true
			fmt.Println("Login berhasil!")
		} else {
			fmt.Println("Password salah. Silakan coba lagi.")
			kesempatan--
		}
	}

	if !login {
		fmt.Println("ATM terblokir. Program selesai.")
		return
	}

	// Menu ATM
	pilihan := 0
	for pilihan != 3 {
		fmt.Println("\nMenu ATM:")
		fmt.Println("1. Lihat Saldo")
		fmt.Println("2. Tarik Uang")
		fmt.Println("3. Keluar")
		fmt.Print("Pilih: ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {
			fmt.Println("Saldo Anda: Rp", saldo)
		} else if pilihan == 2 {
			var tarik int

			fmt.Print("Masukkan jumlah uang yang ingin ditarik: Rp ")
			fmt.Scan(&tarik)

			if tarik <= saldo {
				saldo -= tarik
				fmt.Println("Anda berhasil menarik uang sebesar Rp", tarik)
				fmt.Println("Saldo tersisa: Rp", saldo)
			} else {
				fmt.Println("Saldo tidak mencukupi.")
			}
		} else if pilihan == 3 {
			fmt.Println("Keluar dari sistem. Terima kasih!")
		} else {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/06-perulangan-while-loop-dan-repeat/unguided/hasil/hasilunguided.png)


#### Deskripsi
program ini memunculkan sistem atm yang memiliki tampilan menu pilihan

## Kesimpulan

