package main

import "fmt"

func main() {
    var n, m, kpk int

    fmt.Scan(&n, &m)

    kpk = n

    for kpk%n != 0 || kpk%m != 0 {
        kpk++
    }

    fmt.Println(kpk)
}