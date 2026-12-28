package main

import "fmt"

func main() {
	
    var totalBelanja float64
    var status bool

    fmt.Scan(&totalBelanja)
    fmt.Scan(&status)

    if status {
        diskon := 0.35 * totalBelanja
        totalBelanja -= diskon
    }

    fmt.Println(totalBelanja)
}
