package main

import "fmt"

// 1. Deklarasi konstanta dengan keyword const
const phi = 3.14
const aplikasi = "Belajar Golang"

// 2. Konstanta tanpa tipe: tipe disesuaikan saat digunakan
const angka = 10

// 3. Konstanta dengan tipe tertentu
const umur int = 25

// 4. Grup konstanta
const (
	satu = 1
	dua  = 2
	tiga = 3
)

// 5. Keyword iota untuk nilai berurutan otomatis
const (
	A = iota // 0
	B        // 1
	C        // 2
)

func main() {
	fmt.Println("=== 1. Deklarasi Konstanta ===")
	fmt.Println("phi      =", phi)
	fmt.Println("aplikasi =", aplikasi)
	fmt.Println()

	fmt.Println("=== 2. Konstanta Tanpa Tipe ===")
	fmt.Println("angka =", angka)
	fmt.Println()

	fmt.Println("=== 3. Konstanta Dengan Tipe Tertentu ===")
	fmt.Println("umur =", umur)
	fmt.Println()

	fmt.Println("=== 4. Grup Konstanta ===")
	fmt.Println("satu, dua, tiga =", satu, dua, tiga)
	fmt.Println()

	fmt.Println("=== 5. Keyword iota ===")
	fmt.Println("A, B, C =", A, B, C)
	fmt.Println()

	fmt.Println("=== 6. Perbedaan Variabel dan Konstanta ===")
	// Variabel dapat diubah nilainya
	var skor int = 80
	fmt.Println("skor awal =", skor)
	skor = 95
	fmt.Println("skor baru =", skor)

	// Konstanta tidak dapat diubah. Baris berikut akan error jika diaktifkan:
	// phi = 3.15 // compile error: cannot assign to phi (needs explicit conversion)
	fmt.Println("Konstanta phi tetap =", phi)
}
