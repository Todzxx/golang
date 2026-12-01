package main

import "fmt"

func main() {
	fmt.Println("=== 1. Tipe Data Angka (Number) ===")

	// Integer: bilangan bulat positif maupun negatif
	var usia int = 25
	fmt.Println("usia   =", usia)

	// Float: bilangan desimal
	var tinggi float32 = 175.5
	fmt.Println("tinggi =", tinggi)
	fmt.Println()

	fmt.Println("=== 2. Tipe Data String ===")

	var nama string = "Golang"
	fmt.Println("nama =", nama)

	// String multi-baris menggunakan backtick
	pesan := `Halo,
Ini adalah teks
dengan banyak baris.`
	fmt.Println(pesan)
	fmt.Println()

	fmt.Println("=== 3. Tipe Data Boolean ===")

	var aktif bool = true
	fmt.Println("aktif =", aktif)
	fmt.Println()

	fmt.Println("=== 4. Deklarasi Tanpa Tipe (:=) ===")
	{
		nama := "Belajar Golang"
		umur := 20
		lulus := true

		fmt.Println("nama  =", nama)
		fmt.Println("umur  =", umur)
		fmt.Println("lulus =", lulus)
	}
	fmt.Println()

	fmt.Println("=== 5. Zero Value ===")

	var angka int
	fmt.Println(angka) // Output: 0
	fmt.Println()

	fmt.Println("=== 6. Konversi Tipe Data ===")
	{
		var x int = 10
		var y float64 = float64(x)

		fmt.Println("x =", x)
		fmt.Println("y =", y)
	}
}
