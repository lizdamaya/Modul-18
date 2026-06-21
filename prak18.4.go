package main

import "fmt"

var pita string
var pos int
var CC byte

func start() {
	pos = 0
	CC = pita[pos]
}

func maju() {
	pos++
	if pos < len(pita) {
		CC = pita[pos]
	}
}

func eop() bool {
	return CC == '.'
}

func cc() byte {
	return CC
}

func main() {
	var totalKarakter int
	var jumlahA int
	var jumlahLE int
	var frekuensiA float64
	var prev byte

	fmt.Print("Masukkan karakter (akhiri dengan .): ")
	fmt.Scan(&pita)

	start()

	for !eop() {

		totalKarakter++

		if cc() == 'A' {
			jumlahA++
		}

		if prev == 'L' && cc() == 'E' {
			jumlahLE++
		}

		prev = cc()
		maju()
	}

	if totalKarakter > 0 {
		frekuensiA = float64(jumlahA) / float64(totalKarakter)
	}

	fmt.Println("Jumlah karakter :", totalKarakter)
	fmt.Println("Jumlah huruf A :", jumlahA)
	fmt.Printf("Frekuensi A : %.2f\n", frekuensiA)
	fmt.Println("Jumlah kata LE :", jumlahLE)
}
