package main

import "fmt"

type Mahasiswa struct {
	Nama string
	Umur int
}

func (m Mahasiswa) Perkenalan() {
	fmt.Printf("Halo, nama saya %s dan umur saya %d\n", m.Nama, m.Umur)
}

func (m Mahasiswa) TahunLahir(tahunSekarang int) int {
	return tahunSekarang - m.Umur
}

func (m Mahasiswa) UbahNamaBaru(nama string) {
	m.Nama = nama
}

func (m *Mahasiswa) UbahNama(nama string) {
	m.Nama = nama
}

func main() {
	fmt.Println("=== 1. Method Sederhana ===")
	mhs := Mahasiswa{Nama: "Adit", Umur: 21}
	mhs.Perkenalan()
	fmt.Println()

	fmt.Println("=== 2. Method dengan Return Value ===")
	fmt.Println("Tahun lahir:", mhs.TahunLahir(2026))
	fmt.Println()

	fmt.Println("=== 3. Value Receiver (copy) ===")
	mhs.UbahNamaBaru("Budi")
	fmt.Println("Nama setelah UbahNamaBaru:", mhs.Nama) // Tetap Adit
	fmt.Println()

	fmt.Println("=== 4. Pointer Receiver (langsung ubah) ===")
	mhs.UbahNama("Santi")
	fmt.Println("Nama setelah UbahNama:", mhs.Nama) // Jadi Santi
}
