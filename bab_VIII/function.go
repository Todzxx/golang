package main

import "fmt"

// Fungsi sederhana tanpa parameter dan tanpa return
func sapa() {
	fmt.Println("Halo dari fungsi!")
}

// Fungsi dengan parameter
func halo(nama string) {
	fmt.Println("Halo", nama)
}

func tambah(a, b int) {
	fmt.Println("Hasil:", a+b)
}

// Fungsi dengan return value
func kali(a, b int) int {
	return a * b
}

// Multiple return value
func hitung(a, b int) (int, int) {
	return a + b, a * b
}

// Fungsi dengan return bernama
func bagi(a, b int) (hasil int) {
	hasil = a / b
	return
}

func main() {
	fmt.Println("=== 1. Fungsi Sederhana ===")
	sapa()
	fmt.Println()

	fmt.Println("=== 2. Fungsi dengan Parameter ===")
	halo("Golang")
	tambah(5, 3)
	fmt.Println()

	fmt.Println("=== 3. Fungsi dengan Return Value ===")
	hasil := kali(3, 4)
	fmt.Println("Hasil:", hasil)
	fmt.Println()

	fmt.Println("=== 4. Multiple Return Value ===")
	jumlah, perkalian := hitung(2, 5)
	fmt.Println("Jumlah:", jumlah)
	fmt.Println("Perkalian:", perkalian)
	fmt.Println()

	fmt.Println("=== 5. Fungsi dengan Return Bernama ===")
	fmt.Println("Hasil bagi:", bagi(10, 2))
	fmt.Println()

	fmt.Println("=== 6. Fungsi di dalam Fungsi (Function as Value) ===")
	f := func(nama string) {
		fmt.Println("Hai", nama)
	}
	f("Golang")
}
