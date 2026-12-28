package main
import "fmt"
func add(a, b int32)int32{ //fungsi memiliki keyword tipe data kembali dan return
	return a + b
}
func eating() { //proswdur memilik keyword void dan tidak return
	fmt.Println("saya lapar")
	fmt.Println("saya ngambiil piring")
	fmt.Println("saya mengambil nasi dan beberpa lauk")
	fmt.Println("saya makan nasi dan lauk")
}

func hitungF(x, y int) {
	var hasil int
	hasil  2 * x + y - 5
	fmt.Println(hasil)
}
func hitungFF(x, y int) int {
	var hasil int
	hasil = 2 * x + y - 5
	return hasil
}
func main() {
	fmt.Println(hitungFF(2, 3))
	x := 2
	y := 3
	hitungF(x, y) //cara panggil prosedur semua argumen adalah variabel
	hitungF(x, 3) //cara panggil prosedur semua argumen adalah campuran
	hitungF(2, 3) //cara panggil prosedur semua argumen adalah nilai
	fmt.Println(add(2, 3)) //memanggil fungsi
	eating() //memanggil prosedur
	//fmt.Println(eating()) //memanggil prosedur dengan return
}
