# <h1 align="center">laporan Tugas Pendahuluan Modul 07</h1>
<p align="center">Luthfi Shibghotillah - 109092600003</p>

### 1. soal 1

soal tp no.1
a. if digunakan untuk menjalankan suatu perintah dengan 1 kondisi
b. if-else digunakan untuk menjalankan suatu perintah yang memiliki 2 kemungkinan kondisi
c. else if digunakan untuk menjalankan suatu perintah yang memiliki 3 kemungkinan atau lebih
d. switch digunakan untuk memilih salah satu kondisi yang tepat dari banyaknya kemungkinan yang ada, switch juga memiliki susunan kode yang lebih rapih
e. 2 perbedaan switch pada go dan java adalah :
1) Pada Go, setiap case akan langsung berhenti setelah dijalankan sehingga tidak perlu menambahkan break. Sedangkan pada Java biasanya harus menggunakan break agar program tidak lanjut ke case berikutnya.

2) Pada Go, switch lebih fleksibel karena bisa digunakan langsung untuk memeriksa beberapa kondisi, mirip seperti rangkaian if-else. Sedangkan pada Java, switch  digunakan untuk mencocokkan suatu nilai dengan beberapa pilihan yang sudah ditentukan.


##### Output

#### Deskripsi

## Kesimpulan

### 2. soal 2

```go
package main

import "fmt"

func main() {
    var n int

    fmt.Scan(&n)

    if n == 0 {
        fmt.Println("0 adalah bilangan nol")
    } else {
        if n%2 == 0 {
            if n > 0 {
                fmt.Println("Genap, Positif")
            } else {
                fmt.Println("Genap, Negatif")
            }
        } else {
            if n > 0 {
                fmt.Println("Ganjil, Positif")
            } else {
                fmt.Println("Ganjil, Negatif")
            }
        }
    }
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/07-percabangan/tp/fototp/hasil%20soal%202.png)


#### Deskripsi
program ini menentukan bilangan yang diinputkan berupa ganjil atau genap

## Kesimpulan
penentuan ganjil atau genap
### 3. soal 3

```go
package main

import "fmt"

func main() {
    var hari int

    fmt.Scan(&hari)

    switch hari {
    case 1:
        fmt.Println("Senin")
    case 2:
        fmt.Println("Selasa")
    case 3:
        fmt.Println("Rabu")
    case 4:
        fmt.Println("Kamis")
    case 5:
        fmt.Println("Jumat")
    case 6:
        fmt.Println("Sabtu (akhir pekan)")
    case 7:
        fmt.Println("Minggu (akhir pekan)")
    default:
        fmt.Println("Nomor hari tidak valid")
    }
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/07-percabangan/tp/fototp/hasil%20soal%203.png)

#### Deskripsi
program ini berfungsi untuk menentukan nama hari berdasarkan angka yang dimasukan

## Kesimpulan

### 4. soal 4

```go
package main

import "fmt"

func main() {
    var a, b, c int
    var terbesar int

    fmt.Scan(&a, &b, &c)

    if a >= b && a >= c {
        terbesar = a
    } else if b >= a && b >= c {
        terbesar = b
    } else {
        terbesar = c
    }

    fmt.Println(terbesar)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/alpro-11-01/praktikum/07-percabangan/tp/fototp/hasil%20soal%204.png)

#### Deskripsi
program ini menentukan angka yang terbesar dari beberapa angka yang dimasukan

## Kesimpulan
