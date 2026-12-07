package main

import "fmt"

type Mahasiswa struct {
	Nama  string
	Umur  int
	Aktif bool
}

type Alamat struct {
	Kota  string
	Jalan string
}

type MahasiswaAlamat struct {
	Nama   string
	Umur   int
	Alamat Alamat
}

func ubahUmur(m *Mahasiswa) {
	m.Umur = 25
}

func main() {
	fmt.Println("=== 1. Membuat Variabel dari Struct ===")
	var mhs1 Mahasiswa
	mhs1.Nama = "Budi"
	mhs1.Umur = 20
	mhs1.Aktif = true
	fmt.Println(mhs1)
	fmt.Println()

	fmt.Println("=== 2. Struct Literal ===")
	mhs2 := Mahasiswa{
		Nama:  "Ani",
		Umur:  22,
		Aktif: false,
	}
	fmt.Println(mhs2)
	fmt.Println()

	fmt.Println("=== 3. Akses Field ===")
	fmt.Println("Nama:", mhs2.Nama)
	fmt.Println("Umur:", mhs2.Umur)
	fmt.Println()

	fmt.Println("=== 4. Struct di Dalam Struct ===")
	mhs := MahasiswaAlamat{
		Nama: "Citra",
		Umur: 21,
		Alamat: Alamat{
			Kota:  "Bandung",
			Jalan: "Jl. Merdeka",
		},
	}
	fmt.Println(mhs.Alamat.Kota) // Output: Bandung
	fmt.Println()

	fmt.Println("=== 5. Pointer ke Struct ===")
	m := Mahasiswa{Nama: "Doni", Umur: 20}
	ubahUmur(&m)
	fmt.Println(m.Umur) // Output: 25
}
