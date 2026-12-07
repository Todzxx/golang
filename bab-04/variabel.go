package main

import "fmt"

// Variabel di luar fungsi: hanya bisa menggunakan var, bukan :=
var versi = "1.0.0"

func main() {
	fmt.Println("=== 1. Dengan Keyword var ===")
	var nama string = "Golang"
	var umur int = 25
	var status bool // zero value = false

	fmt.Println("nama   =", nama)
	fmt.Println("umur   =", umur)
	fmt.Println("status =", status)
	fmt.Println()

	fmt.Println("=== 2. Dengan Type Inference ===")
	var kota = "Jakarta" // otomatis bertipe string
	fmt.Println("kota =", kota)
	fmt.Println()

	fmt.Println("=== 3. Dengan Short Declaration ===")
	judul := "Belajar Golang"
	nilai := 90
	fmt.Println("judul =", judul)
	fmt.Println("nilai =", nilai)
	fmt.Println()

	fmt.Println("=== 4. Multiple Declaration ===")
	var a, b, c int = 1, 2, 3
	x, y, z := "A", "B", "C"

	fmt.Println("a, b, c =", a, b, c)
	fmt.Println("x, y, z =", x, y, z)
	fmt.Println()

	fmt.Println("=== 5. Mengganti Nilai Variabel ===")
	var jumlah int = 10
	fmt.Println("jumlah sebelum =", jumlah)

	jumlah = 15 // gunakan = bukan := untuk mengubah nilai
	fmt.Println("jumlah sesudah =", jumlah)
	fmt.Println()

	fmt.Println("=== 6. Variabel di Luar Fungsi ===")
	fmt.Println("Versi:", versi)
}
