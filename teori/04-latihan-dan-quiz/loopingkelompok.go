package main

import "fmt"

func main() {
    
    var n int
    fmt.Scan(&n)

    var total float64

    for i := 1; i <= n; i++ {
        var jam float64
        fmt.Scan(&jam)
        total += jam
    }

    rataRata := total / float64(n)
    fmt.Printf("%.3f\n", rataRata)
}
