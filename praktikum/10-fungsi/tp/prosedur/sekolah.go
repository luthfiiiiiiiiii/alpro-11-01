package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const NMAX = 1001

type tabMurid [NMAX]string

func cariMurid(T tabMurid, n int, nama string,
	posisi *int, ketemu *bool) {

	*posisi = -1
	*ketemu = false

	for i := 0; i < n; i++ {
		if T[i] == nama {
			*posisi = i + 1
			*ketemu = true
			return
		}
	}
}

func hitungHuruf(T tabMurid, n int, h byte,
	jumlah *int) {

	*jumlah = 0

	for i := 0; i < n; i++ {
		if len(T[i]) > 0 && T[i][0] == h {
			*jumlah++
		}
	}
}

func main() {
	var T tabMurid
	var n, posisi, jumlah int
	var ketemu bool

	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	n, _ = strconv.Atoi(strings.TrimSpace(scanner.Text()))

	for i := 0; i < n; i++ {
		scanner.Scan()
		T[i] = strings.TrimSpace(scanner.Text())
	}

	scanner.Scan()
	nama := strings.TrimSpace(scanner.Text())

	scanner.Scan()
	huruf := strings.TrimSpace(scanner.Text())

	cariMurid(T, n, nama, &posisi, &ketemu)

	if ketemu {
		fmt.Printf("Murid terdaftar dan berada di urutan absen ke-%d\n",
			posisi)
	} else {
		fmt.Println("Murid tidak terdaftar")
	}

	if len(huruf) > 0 {
		hitungHuruf(T, n, huruf[0], &jumlah)

		fmt.Printf("Jumlah murid dengan huruf awal %s: %d\n",
			huruf, jumlah)
	}
}