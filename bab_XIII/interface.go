package main

import "fmt"

type BisaBerjalan interface {
	Jalan()
}

type Manusia struct {
	Nama string
}

type Robot struct {
	Kode string
}

func (m Manusia) Jalan() {
	fmt.Println(m.Nama, "sedang berjalan")
}

func (r Robot) Jalan() {
	fmt.Println("Robot", r.Kode, "berjalan otomatis")
}

func Gerakkan(b BisaBerjalan) {
	b.Jalan()
}

func CetakData(data interface{}) {
	fmt.Println(data)
}

func main() {
	fmt.Println("=== 1. Menggunakan Interface ===")
	m := Manusia{Nama: "Andi"}
	r := Robot{Kode: "RX-01"}

	Gerakkan(m)
	Gerakkan(r)
	fmt.Println()

	fmt.Println("=== 2. Interface Kosong (interface{}) ===")
	CetakData("Belajar Golang")
	CetakData(2026)
	CetakData(true)
}
