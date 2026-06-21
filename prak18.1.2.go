package main

import (
	"fmt"
	"math/rand"
	"time"
)

type Domino struct {
	sisi1 int
	sisi2 int
	nilai int
	balak bool
}

type Dominoes struct {
	kartu [28]Domino
	sisa  int
}

func buatDominoes() Dominoes {
	var D Dominoes

	idx := 0
	for i := 0; i <= 6; i++ {
		for j := i; j <= 6; j++ {

			D.kartu[idx].sisi1 = i
			D.kartu[idx].sisi2 = j
			D.kartu[idx].nilai = i + j
			D.kartu[idx].balak = (i == j)

			idx++
		}
	}

	D.sisa = 28

	return D
}

func kocokKartu(D *Dominoes) {
	rand.Seed(time.Now().UnixNano())

	for i := D.sisa - 1; i > 0; i-- {
		j := rand.Intn(i + 1)

		D.kartu[i], D.kartu[j] =
			D.kartu[j], D.kartu[i]
	}
}

func ambilKartu(D *Dominoes) Domino {
	k := D.kartu[D.sisa-1]
	D.sisa--
	return k
}

func gambarKartu(k Domino, suit int) int {

	if k.sisi1 == suit {
		return k.sisi2
	}

	if k.sisi2 == suit {
		return k.sisi1
	}

	return -1
}

func nilaiKartu(k Domino) int {
	return k.nilai
}

func galiKartu(D *Dominoes, acuan Domino) Domino {

	for D.sisa > 0 {

		k := ambilKartu(D)

		if k.sisi1 == acuan.sisi1 ||
			k.sisi1 == acuan.sisi2 ||
			k.sisi2 == acuan.sisi1 ||
			k.sisi2 == acuan.sisi2 {

			return k
		}
	}

	return Domino{}
}

func sepasangKartu(a, b Domino) bool {
	return a.nilai+b.nilai == 12
}

func main() {

	D := buatDominoes()

	kocokKartu(&D)

	fmt.Println("Jumlah kartu :", D.sisa)

	kartu1 := ambilKartu(&D)

	fmt.Println("Kartu pertama :",
		kartu1.sisi1,
		"|",
		kartu1.sisi2)

	fmt.Println("Nilai kartu :",
		nilaiKartu(kartu1))

	fmt.Println("Balak :",
		kartu1.balak)

	kartu2 := galiKartu(&D, kartu1)

	fmt.Println("Kartu hasil gali :",
		kartu2.sisi1,
		"|",
		kartu2.sisi2)

	if sepasangKartu(kartu1, kartu2) {
		fmt.Println("Sepasang kartu bernilai 12")
	} else {
		fmt.Println("Bukan pasangan bernilai 12")
	}

	fmt.Println("Sisa kartu :", D.sisa)
}