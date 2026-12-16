package main

import "fmt"

type Monster struct {
	Nama    string
	HP      int
	Attack  int
	Defense int
	Speed   int
}

func cariData(monsters []Monster, x string) {
	maxIdx := 0
	minIdx := 0

	for i := 1; i < len(monsters); i++ {
		if monsters[i].HP > monsters[maxIdx].HP {
			maxIdx = i
		}

		if monsters[i].HP < monsters[minIdx].HP {
			minIdx = i
		}
	}

	fmt.Println(monsters[maxIdx].Nama)
	fmt.Println(monsters[minIdx].Nama)

	ditemukan := false

	for i := 0; i < len(monsters); i++ {
		if monsters[i].Nama == x {
			fmt.Println(
				monsters[i].Nama,
				monsters[i].HP,
				monsters[i].Attack,
				monsters[i].Defense,
				monsters[i].Speed,
			)
			ditemukan = true
			break
		}
	}

	if !ditemukan {
		fmt.Println("Monster tidak ditemukan")
	}
}

func main() {
	var n int
	fmt.Scan(&n)

	var monsters [100]Monster

	for i := 0; i < n; i++ {
		fmt.Scan(
			&monsters[i].Nama,
			&monsters[i].HP,
			&monsters[i].Attack,
			&monsters[i].Defense,
			&monsters[i].Speed,
		)
	}

	var x string
	fmt.Scan(&x)

	cariData(monsters[:n], x)
}