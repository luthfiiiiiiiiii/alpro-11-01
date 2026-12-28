package main

import "fmt"

func main() {

    var nilai int
	fmt.Print("masukan nilai : ")
    fmt.Scan(&nilai)

    if nilai < 0 || nilai > 100 {
        fmt.Println("Nilai tidak valid")
    } else if nilai >= 85 {
        fmt.Println("A")
    } else if nilai >= 70 {
        fmt.Println("B")
    } else if nilai >= 60 {
        fmt.Println("C")
    } else if nilai >= 50 {
        fmt.Println("D")
    } else {
        fmt.Println("E")
    }
}
