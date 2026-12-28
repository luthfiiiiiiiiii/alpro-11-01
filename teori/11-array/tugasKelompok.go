package main

import (
	"fmt"
	"math"
)

type Titik struct {
	x, y float64
}

func jarak(P1, P2 Titik) float64 {
	return math.Sqrt(
		math.Pow(P1.x-P2.x, 2) +
			math.Pow(P1.y-P2.y, 2))
}

func main() {
	var P1, P2 Titik

	fmt.Scan(&P1.x, &P1.y)
	fmt.Scan(&P2.x, &P2.y)

	fmt.Println(jarak(P1, P2))
}