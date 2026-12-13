package main

import "fmt"

func main() {
	// Deklarasi variabel utama
	var pilihanMenu int
	var pilihanRasio int
	var jenisRoast int
	var beratKopi float64
	var rasioAngka float64
	var volumeAir float64
	var suhuAir float64
	var ulang string = "y"

	// Perulangan utama program
	for ulang == "y" || ulang == "Y" {
		fmt.Println("\n==================================================")
		fmt.Println("ASISTEN SEDUH KOPI MANUAL (V60)")
		fmt.Println("==================================================")
		fmt.Println("1. Hitung Kebutuhan Air Seduh")
		fmt.Println("2. Cek Suhu Air dan Profil Roasting")
		fmt.Println("3. Keluar")
		fmt.Print("Pilih Menu (1-3): ")
		fmt.Scan(&pilihanMenu)

		switch pilihanMenu {
		case 1:
			var inputValid bool = false

			for !inputValid {
				fmt.Println("\n--- KALKULATOR RASIO SEDUH ---")
				fmt.Print("Masukkan Berat Kopi (gram): ")
				fmt.Scan(&beratKopi)

				fmt.Println("Pilihan Target Rasio Seduh:")
				fmt.Println(" 1. 1 : 14 (Kuat / Strong)")
				fmt.Println(" 2. 1 : 15 (Balanced / Standar)")
				fmt.Println(" 3. 1 : 18 (Ringan / Light)")
				fmt.Print("Pilih Rasio (1-3): ")
				fmt.Scan(&pilihanRasio)

				if beratKopi <= 0 {
					fmt.Println("\n[ERROR] Berat kopi harus lebih dari 0 gram!")
				} else if pilihanRasio < 1 || pilihanRasio > 3 {
					fmt.Println("\n[ERROR] Pilihan rasio tidak valid!")
				} else {
					inputValid = true
				}
			}

			if pilihanRasio == 1 {
				rasioAngka = 14.0
			} else if pilihanRasio == 2 {
				rasioAngka = 15.0
			} else if pilihanRasio == 3 {
				rasioAngka = 18.0
			}

			volumeAir = beratKopi * rasioAngka

			fmt.Println("\n--------------------------------------------------")
			fmt.Printf("Dosis Kopi    : %.1f gram\n", beratKopi)
			fmt.Printf("Rasio Seduh   : 1 : %.0f\n", rasioAngka)
			fmt.Printf("Kebutuhan Air : %.1f ml (gram)\n", volumeAir)
			fmt.Println("--------------------------------------------------")

		case 2:
			var inputValid bool = false

			for !inputValid {
				fmt.Println("\n--- REKOMENDASI SUHU AIR ---")
				fmt.Println("Pilih Roast Level:")
				fmt.Println(" 1. Light Roast")
				fmt.Println(" 2. Medium Roast")
				fmt.Println(" 3. Dark Roast")
				fmt.Print("Pilih Roast Level (1-3): ")
				fmt.Scan(&jenisRoast)

				fmt.Print("Masukkan Suhu Air (°C): ")
				fmt.Scan(&suhuAir)

				if jenisRoast < 1 || jenisRoast > 3 {
					fmt.Println("\n[ERROR] Pilihan roast level tidak valid!")
				} else if suhuAir < 80.0 || suhuAir > 98.0 {
					fmt.Println("\n[ERROR] Suhu air harus di antara 80°C - 98°C!")
				} else {
					inputValid = true
				}
			}

			fmt.Println("\n--------------------------------------------------")
			if jenisRoast == 1 && suhuAir < 90.0 {
				fmt.Println("Catatan: Light roast disarankan menggunakan suhu 90-96°C.")
			} else if jenisRoast == 3 && suhuAir > 85.0 {
				fmt.Println("Catatan: Dark roast disarankan menggunakan suhu 80-85°C.")
			} else {
				fmt.Printf("Status: Suhu %.1f°C sudah sesuai untuk profil sangrai ini.\n", suhuAir)
			}
			fmt.Println("--------------------------------------------------")

		case 3:
			ulang = "n"
			fmt.Println("\nTerima kasih telah menggunakan program ini!")

		default:
			fmt.Println("\n[ERROR] Menu tidak tersedia! Silakan pilih 1-3.")
		}

		if pilihanMenu != 3 {
			fmt.Print("\nApakah ingin menghitung lagi? (y/n): ")
			fmt.Scan(&ulang)
		}
	}

	fmt.Println("Program Selesai.")
}
