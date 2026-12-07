package main

import "fmt"

func main() {
	fmt.Println("=== 1. Array ===")
	{
		var angka [3]int
		angka[0] = 10
		angka[1] = 20
		angka[2] = 30
		fmt.Println(angka)

		langsung := [3]int{10, 20, 30}
		fmt.Println("Akses indeks 1:", langsung[1])
	}
	fmt.Println()

	fmt.Println("=== 2. Slice ===")
	{
		angka := []int{10, 20, 30}
		fmt.Println(angka[0])

		angka = append(angka, 40)
		fmt.Println(angka)

		arr := [5]int{1, 2, 3, 4, 5}
		slice := arr[1:4]
		fmt.Println(slice)
	}
	fmt.Println()

	fmt.Println("=== 3. Map ===")
	{
		nilai := map[string]int{
			"Andi": 90,
			"Budi": 85,
		}
		fmt.Println(nilai["Andi"])

		nilai["Citra"] = 88
		delete(nilai, "Budi")
		fmt.Println(nilai)

		val, ok := nilai["Dina"]
		if ok {
			fmt.Println("Ada:", val)
		} else {
			fmt.Println("Tidak ditemukan")
		}
	}
}
