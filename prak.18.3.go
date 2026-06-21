package main

import "fmt"

type Domino struct {
	sisi1 int
	sisi2 int
}

func bisaMain(k Domino, kiri, kanan int) bool {
	return k.sisi1 == kiri ||
		k.sisi2 == kiri ||
		k.sisi1 == kanan ||
		k.sisi2 == kanan
}

func main() {

	kiri := 3
	kanan := 5

	kartu := []Domino{
		{1, 2},
		{2, 4},
		{3, 6},
		{0, 0},
	}

	fmt.Println("Papan :", kiri, "-", kanan)

	berhasil := false

	for i := 0; i < len(kartu); i++ {

		if bisaMain(kartu[i], kiri, kanan) {

			fmt.Println("Kartu dimainkan :",
				kartu[i].sisi1, "|", kartu[i].sisi2)

			berhasil = true
			break
		}
	}

	if berhasil {
		fmt.Println("Pemain dapat jalan")
	} else {
		fmt.Println("Gapleh (tidak ada kartu yang bisa dimainkan)")
	}
}
