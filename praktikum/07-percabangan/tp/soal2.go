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