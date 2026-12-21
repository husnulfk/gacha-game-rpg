package main

import "fmt"

func main() {
	var primogem, primogemAwal int
	var pity5, pity4 int
	var totalPull, jumlahWish int
	var jumlahBintang5, jumlahBintang4, jumlahBintang3 int
	var rate5, roll float64
	var jawab, buang string
	var punyaYae bool
	var lanjut bool = true

	fmt.Println("+==========================================================+")
	fmt.Println("|            PROGRAM GACHA GAME RPG - BANNER               |")
	fmt.Println("|                    *** YAE MIKO ***                      |")
	fmt.Println("+==========================================================+")
	fmt.Println("| Biaya 10x Wish : 1600 Primogem                           |")
	fmt.Println("| Rate Bintang 5 : 0.6% (Soft Pity: 74 | Hard Pity: 90)    |")
	fmt.Println("| Rate Bintang 4 : 5.1% (Garansi setiap 10 pull)           |")
	fmt.Println("+----------------------------------------------------------+")
	fmt.Println()

	for primogem < 1600 {
		fmt.Print(">> Masukkan jumlah Primogem (min 1600): ")
		n, err := fmt.Scan(&primogem)
		if n == 0 || err != nil {
			fmt.Scan(&buang)
			fmt.Println("   [!] Input tidak valid. Harus berupa angka.")
		} else if primogem < 1600 {
			fmt.Println("   [!] Primogem minimal 1600 untuk melakukan 10x Wish.")
		}
	}

	primogemAwal = primogem
	seed := primogem % 1000

	for primogem >= 1600 && lanjut {
		primogem -= 1600
		jumlahWish++

		fmt.Println()
		fmt.Println("+==========================================================+")
		fmt.Printf("|                   HASIL 10x WISH #%-3d                    |\n", jumlahWish)
		fmt.Println("+----+------+------------+--------------+---------+--------+")
		fmt.Println("| No | Pull | Rarity     | Karakter     | Rate 5* | Pity   |")
		fmt.Println("+----+------+------------+--------------+---------+--------+")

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

			pityTampil := pity5
			var rarity, nama string

			if pity5 >= 90 || roll < rate5 {
				pity5 = 0
				punyaYae = true
				jumlahBintang5++
				rarity = "***** (5*)"
				nama = "YAE MIKO"
			} else if pity4 >= 10 || roll < rate5+5.1 {
				pity4 = 0
				jumlahBintang4++
				rarity = "****  (4*)"
				nama = "Xiangling"
				if seed%3 == 0 {
					nama = "Bennett"
				} else if seed%3 == 1 {
					nama = "Xingqiu"
				}
			} else {
				jumlahBintang3++
				rarity = "***   (3*)"
				nama = "Lisa"
				if seed%3 == 0 {
					nama = "Amber"
				} else if seed%3 == 1 {
					nama = "Kaeya"
				}
			}

			fmt.Printf("| %2d | #%-3d | %-10s | %-12s | %6.1f%% |  %2d/90 |\n",
				i, totalPull, rarity, nama, rate5, pityTampil)
		}

		// Progress bar untuk Pity Bintang 5 (lebar 30 karakter)
		terisi := (pity5 * 30) / 90
		bar := ""
		for b := 0; b < 30; b++ {
			if b < terisi {
				bar += "#"
			} else {
				bar += "-"
			}
		}
		persenPity := (pity5 * 100) / 90

		statusYae := "BELUM DAPAT"
		if punyaYae {
			statusYae = "SUDAH DAPAT!"
		}

		fmt.Println("+----+------+------------+--------------+---------+--------+")
		fmt.Printf("| Sisa Primogem : %-10d | Sisa 10x Wish : %-11d |\n", primogem, primogem/1600)
		fmt.Printf("| Total Pull    : %-10d | Pity 4*       : %2d/10       |\n", totalPull, pity4)
		fmt.Printf("| Status Yae    : %-40s |\n", statusYae)
		fmt.Printf("| Pity 5* : [%-30s] %2d/90 (%3d%%)  |\n", bar, pity5, persenPity)
		fmt.Println("+----------------------------------------------------------+")

		if primogem < 1600 {
			fmt.Println("   [i] Primogem tidak cukup untuk 10x Wish lagi.")
		} else {
			fmt.Print(">> Lanjut 10x Wish lagi? (y/n): ")
			fmt.Scan(&jawab)
			if jawab != "y" && jawab != "Y" {
				lanjut = false
			}
		}
	}

	statusAkhir := "BELUM DAPAT YAE MIKO"
	if punyaYae {
		statusAkhir = "BERHASIL DAPAT YAE MIKO!"
	}

	fmt.Println()
	fmt.Println("+==========================================================+")
	fmt.Println("|                    RINGKASAN GACHA                       |")
	fmt.Println("+==========================================================+")
	fmt.Printf("| Primogem Awal      : %-35d |\n", primogemAwal)
	fmt.Printf("| Primogem Terpakai  : %-35d |\n", primogemAwal-primogem)
	fmt.Printf("| Sisa Primogem      : %-35d |\n", primogem)
	fmt.Println("+----------------------------------------------------------+")
	fmt.Printf("| Total Pull         : %-35d |\n", totalPull)
	fmt.Printf("| Bintang 5 (Yae)    : %-35d |\n", jumlahBintang5)
	fmt.Printf("| Bintang 4          : %-35d |\n", jumlahBintang4)
	fmt.Printf("| Bintang 3          : %-35d |\n", jumlahBintang3)
	fmt.Printf("| Pity Terakhir      : 5* (%2d/90) | 4* (%2d/10)             |\n", pity5, pity4)
	fmt.Println("+----------------------------------------------------------+")
	fmt.Printf("| Status Akhir       : %-35s |\n", statusAkhir)
	fmt.Println("+==========================================================+")
}
