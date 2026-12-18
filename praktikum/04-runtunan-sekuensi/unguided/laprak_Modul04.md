# <h1 align="center">laporan praktikum Modul 04</h1>
<p align="center">Luthfi Shibghotillah - 109092600003</p>

### 1. grade

```go
package main

import (
    "bufio"
    "fmt"
    "os"
    "strings"
)

func main() {
    reader := bufio.NewReader(os.Stdin)

    fmt.Print("Masukkan nama siswa: ")
    namaInput, _ := reader.ReadString('\n')
    nama := strings.TrimSpace(namaInput)

    var nilai int
    fmt.Print("Masukkan nilai siswa: ")
    fmt.Scan(&nilai)

    var grade string
    switch {
    case nilai >= 90 && nilai <= 100:
        grade = "A"
    case nilai >= 80 && nilai < 90:
        grade = "B"
    case nilai >= 70 && nilai < 80:
        grade = "C"
    case nilai >= 60 && nilai < 70:
        grade = "D"
    default:
        grade = "F"
    }

    fmt.Printf("%s mendapatkan nilai %s\n", nama, grade)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/04-runtunan-sekuensi/tp/Screenshot 2026-10-14 095302.png)


#### Deskripsi
program ini bertujuan untuk menentukan nilai huruf siswa berdasarkan nilai yang didapatkan

## Kesimpulan
kesimpulannya adalah switch case bisa digunakan untuk memeriksa kondisi yang tepat

### 2. pajak

```go
package main

import (fmt)

func main() {
    var penghasilan float64
    fmt.Print("Masukkan penghasilan (juta): ")
    fmt.Scan(&penghasilan)

    var pajak float64

    if penghasilan <= 50 {
        pajak = penghasilan * 0.05
    } else if penghasilan <= 100 {
        pajak = (50 * 0.05) + ((penghasilan - 50) * 0.10)
    } else if penghasilan <= 200 {
        pajak = (50 * 0.05) + (50 * 0.10) + ((penghasilan - 100) * 0.15)
    } else {
        pajak = (50 * 0.05) + (50 * 0.10) + (100 * 0.15) + ((penghasilan - 200) * 0.20)
    }

    fmt.Printf("Total pajak yang harus dibayar: %.2f juta\n", pajak)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/03-tipe-data-dan-instruksi-dasar/tp/)


#### Deskripsi
program ini bertujuan untuk menghitung total pajak yang harus dibayar

## Kesimpulan
kesimpulannya adalah percabangan else if digunakan ketika kita memiliki beberapa persyaratan kondisi