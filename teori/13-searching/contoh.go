package main
import "fmt"
const nMax = 1000
type TabInt [nMax]int

// func minimum(T[]int)int {
// 	min := T[0]
// 	for ... , v := range T[1] {
// 		if v < min {
// 			min = v
// 		}
// 	}
// 	return min
// }



func main() {
	data := TabInt{18, 7, 25, 7, 12, 31}
	n := 6
	aktif := data[:n]

	fmt.Println(len(aktif))
	fmt.Println(aktif[2])
	fmt.Println(aktif[len(aktif)-4])
}