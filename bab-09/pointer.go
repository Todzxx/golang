package main

import "fmt"

func ubahTanpaPointer(x int) {
	x = 100
}

func ubahDenganPointer(x *int) {
	*x = 100
}

func main() {
	fmt.Println("=== 1. Mengambil Alamat Variabel (&) ===")
	var angka int = 10
	var ptr *int = &angka

	fmt.Println("Nilai angka:", angka)
	fmt.Println("Alamat angka:", &angka)
	fmt.Println("Pointer ptr:", ptr)
	fmt.Println()

	fmt.Println("=== 2. Mengakses Nilai dari Pointer (*) ===")
	fmt.Println("Nilai melalui pointer:", *ptr)
	fmt.Println()

	fmt.Println("=== 3. Pointer dan Fungsi ===")
	fmt.Println("-- Tanpa pointer (nilai tidak berubah) --")
	a := 10
	ubahTanpaPointer(a)
	fmt.Println("a =", a) // Tetap 10

	fmt.Println("-- Dengan pointer (nilai berubah) --")
	b := 10
	ubahDenganPointer(&b)
	fmt.Println("b =", b) // Jadi 100
	fmt.Println()

	fmt.Println("=== 4. Pointer Default (new) ===")
	c := new(int)
	*c = 50
	fmt.Println(*c) // Output: 50
}
