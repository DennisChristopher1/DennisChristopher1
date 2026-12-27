package main

import (
	"fmt"
	"time"
)

func main() {
	var T tabTiang
	var n, hasilRekursif, hasilIteratif int
	var mulai time.Time
	var durasiRek, durasiIter time.Duration

	fmt.Println("PROGRAM MENARA HANOI")
	fmt.Print("Masukkan jumlah piringan (1 - ", NMAX, "): ")
	fmt.Scan(&n)

	if n < 1 || n > NMAX {
		fmt.Println("Jumlah piringan harus antara 1 sampai", NMAX)
		return
	}

	// Tiang disiapkan di luar pengukuran waktu untuk kedua metode.
	resetTiang(&T, n)
	mulai = time.Now()
	hasilRekursif = hanoiRekursif(&T, n, 0, 2, 1)
	durasiRek = time.Since(mulai)

	resetTiang(&T, n)
	mulai = time.Now()
	hasilIteratif = hanoiIteratif(&T, n)
	durasiIter = time.Since(mulai)

	fmt.Println()
	fmt.Println("HASIL PERBANDINGAN")
	fmt.Println("Jumlah perpindahan minimum:", hasilIteratif)
	fmt.Println("Perpindahan rekursif:", hasilRekursif, "| Waktu:", durasiRek)
	fmt.Println("Perpindahan iteratif:", hasilIteratif, "| Waktu:", durasiIter)
}
