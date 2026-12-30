package main

import "fmt"

func main() {
	var primogem int
	var pity5, pity4 int
	var totalPull int
	var rate5, roll float64
	var jawab, buang string
	var punyaYae bool
	var lanjut bool = true

	fmt.Println("==========================================")
	fmt.Println("     GACHA GAME RPG - BANNER YAE MIKO     ")
	fmt.Println("==========================================")
	fmt.Println("Biaya 10x Wish : 1600 Primogem")
	fmt.Println("------------------------------------------")

	for primogem < 1600 {
		fmt.Print("Masukkan Primogem (min 1600): ")
		n, err := fmt.Scan(&primogem)
		if n == 0 || err != nil {
			fmt.Scan(&buang)
			fmt.Println("[!] Input harus berupa angka.")
		} else if primogem < 1600 {
			fmt.Println("[!] Primogem minimal 1600.")
		}
	}

	seed := primogem % 1000

	for primogem >= 1600 && lanjut {
		primogem -= 1600

		fmt.Println("\n==========================================")
		fmt.Println("              HASIL 10x WISH              ")
		fmt.Println("------------------------------------------")
		fmt.Println("No  | Rarity    | Karakter    | Rate 5*")
		fmt.Println("------------------------------------------")

		for i := 1; i <= 10; i++ {
			totalPull++
			pity5++
			pity4++

			rate5 = 0.6
			if pity5 >= 90 {
				rate5 = 100.0
			} else if pity5 >= 74 {
				rate5 = 0.6 + float64(pity5-73)*6.0
			}

			seed = (seed*41 + 7) % 1000
			roll = float64(seed) / 10.0

			if pity5 >= 90 || roll < rate5 {
				pity5 = 0
				punyaYae = true
				fmt.Printf("%2d  | BINTANG 5 | %-11s | %5.1f%%\n", i, "YAE MIKO", rate5)
			} else if pity4 >= 10 || roll < rate5+5.1 {
				pity4 = 0
				nama := "Xiangling"
				if seed%3 == 0 {
					nama = "Bennett"
				} else if seed%3 == 1 {
					nama = "Xingqiu"
				}
				fmt.Printf("%2d  | Bintang 4 | %-11s | %5.1f%%\n", i, nama, rate5)
			} else {
				nama := "Lisa"
				if seed%3 == 0 {
					nama = "Amber"
				} else if seed%3 == 1 {
					nama = "Kaeya"
				}
				fmt.Printf("%2d  | Bintang 3 | %-11s | %5.1f%%\n", i, nama, rate5)
			}
		}

		fmt.Println("------------------------------------------")
		fmt.Printf("Sisa Primogem : %d\n", primogem)
		fmt.Printf("Total Pull    : %d\n", totalPull)
		fmt.Printf("Pity 5*       : %d/90\n", pity5)
		fmt.Printf("Pity 4*       : %d/10\n", pity4)
		fmt.Println("------------------------------------------")

		if primogem < 1600 {
			fmt.Println("[i] Primogem tidak cukup untuk 10x wish lagi.")
		} else {
			fmt.Print("Lanjut 10x wish lagi? (y/n): ")
			fmt.Scan(&jawab)
			if jawab != "y" && jawab != "Y" {
				lanjut = false
			}
		}
	}

	fmt.Println("\n==========================================")
	fmt.Println("             RINGKASAN AKHIR              ")
	fmt.Println("------------------------------------------")
	fmt.Printf("Total Pull    : %d\n", totalPull)
	fmt.Printf("Sisa Primogem : %d\n", primogem)
	fmt.Printf("Pity 5*       : %d/90\n", pity5)
	if punyaYae {
		fmt.Println("Status        : Dapat Yae Miko")
	} else {
		fmt.Println("Status        : Belum dapat Yae Miko")
	}
	fmt.Println("==========================================")
}
