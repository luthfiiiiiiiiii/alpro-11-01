package main

import "fmt"

func hitungTarif(jam int) int {
    var tarif int

    if jam <= 2 {
        tarif = 5000
    } else {
        tarif = 5000 + (jam-2)*3000
    }

    return tarif
}

func main() {
    var jam, total int

    fmt.Scan(&jam)

    if jam <= 0 {
        fmt.Println("Lama parkir harus positif")
        return
    }

    total = hitungTarif(jam)

    fmt.Println(total)
}