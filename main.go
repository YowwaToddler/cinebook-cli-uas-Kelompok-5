package main

import "fmt"

// paksa user input integer yang valid; kalau salah ketik huruf, bersihin buffer biar ga infinite loop
func bacaInt(prompt string) int {
	var val int
	var buang string
	for {
		fmt.Print(prompt)
		_, err := fmt.Scan(&val)
		if err == nil {
			return val
		}
		fmt.Scanln(&buang)
		fmt.Println("Input harus berupa angka.")
	}
}

// sama kayak bacaInt, khusus buat nominal desimal/uang
func bacaFloat(prompt string) float64 {
	var val float64
	var buang string
	for {
		fmt.Print(prompt)
		_, err := fmt.Scan(&val)
		if err == nil {
			return val
		}
		fmt.Scanln(&buang)
		fmt.Println("Nominal harus berupa angka.")
	}
}

func main() {
	// array film dan kursi dibikin paralel, indeks 0-9 saling berpasangan
	film := [10]string{
		"Interstellar (Re-Release)",
		"Spider-Man: Beyond",
		"Agak Laen 2",
		"Dune: Messiah",
		"Avatar: Fire and Ash",
		"Avengers: Doomsday",
		"Mencuri Raden Saleh 2",
		"The Batman Part II",
		"Pengabdi Setan 3",
		"Toy Story 5",
	}
	kursi := [10]int{30, 25, 20, 35, 40, 50, 20, 30, 25, 20}

	// ditaruh di luar loop utama biar data rekap terus keakumulasi antar transaksi
	var trx, tiketTerjual int
	var omzet float64
	var selesai bool

	for !selesai {
		// cek akumulasi kursi semua studio; kalau 0 semua langsung tutup kasir
		totalKursi := 0
		for i := 0; i < len(film); i++ {
			totalKursi += kursi[i]
		}
		if totalKursi == 0 {
			fmt.Println("\nSemua tiket hari ini sudah habis.")
			break
		}

		// render menu film sekaligus tandain yang stoknya habis
		fmt.Println("\n--- CINEBOOK BIOSKOP ---")
		for i := 0; i < len(film); i++ {
			if kursi[i] == 0 {
				fmt.Printf("%2d. %-26s [HABIS]\n", i+1, film[i])
			} else {
				fmt.Printf("%2d. %-26s (%d kursi)\n", i+1, film[i], kursi[i])
			}
		}

		var nama, jenisHari, jawab string
		var pilih, idx, hari, jumlah int
		var harga, subtotal, diskon, total, bayar, kembali float64
		var isPelajar bool

		fmt.Print("\nNama pemesan: ")
		fmt.Scan(&nama)

		// validasi range 1-10, ubah ke indeks 0-9, lalu cek ketersediaan kursinya
		for {
			pilih = bacaInt("Pilih nomor film (1-10): ")
			if pilih < 1 || pilih > 10 {
				fmt.Println("Nomor film harus 1 sampai 10.")
				continue
			}
			idx = pilih - 1
			if kursi[idx] == 0 {
				fmt.Println("Kursi film ini sudah habis.")
				continue
			}
			break
		}

		// mapping pilihan hari ke tarif dasar tiket
		for {
			hari = bacaInt("Hari (1. Weekday 35rb | 2. Weekend 50rb): ")
			if hari == 1 {
				jenisHari = "Weekday"
				harga = 35000
				break
			} else if hari == 2 {
				jenisHari = "Weekend"
				harga = 50000
				break
			}
			fmt.Println("Pilih 1 atau 2.")
		}

		// jumlah tiket wajib > 0 dan ga boleh lebih dari sisa kursi studio
		for {
			jumlah = bacaInt("Jumlah tiket: ")
			if jumlah <= 0 {
				fmt.Println("Minimal beli 1 tiket.")
			} else if jumlah > kursi[idx] {
				fmt.Printf("Sisa kursi hanya %d.\n", kursi[idx])
			} else {
				break
			}
		}

		// konversi input string y/n jadi boolean
		for {
			fmt.Print("Kartu pelajar? Diskon 15% (y/n): ")
			fmt.Scan(&jawab)
			if jawab == "y" || jawab == "Y" {
				isPelajar = true
				break
			} else if jawab == "n" || jawab == "N" {
				isPelajar = false
				break
			}
			fmt.Println("Masukkan y atau n.")
		}

		// jumlah di-cast ke float64 biar bisa dikali harga; pakai dua if terpisah supaya diskon bisa numpuk
		subtotal = float64(jumlah) * harga
		if isPelajar {
			diskon += subtotal * 0.15
		}
		if jumlah >= 4 {
			diskon += subtotal * 0.10
		}
		total = subtotal - diskon

		fmt.Printf("\nSubtotal : Rp%.0f\n", subtotal)
		fmt.Printf("Diskon   : Rp%.0f\n", diskon)
		fmt.Printf("Total    : Rp%.0f\n", total)

		// tahan di loop pembayaran sampai nominal uang >= total bayar
		for {
			bayar = bacaFloat("Uang bayar: Rp")
			if bayar < total {
				fmt.Printf("Uang kurang Rp%.0f.\n", total-bayar)
				continue
			}
			kembali = bayar - total
			break
		}

		// potong stok kursi dan akumulasi data ke rekap harian
		kursi[idx] -= jumlah
		trx++
		tiketTerjual += jumlah
		omzet += total

		fmt.Println("\n--- STRUK PEMBAYARAN ---")
		fmt.Printf("No. TRX  : TRX-%03d\n", trx)
		fmt.Printf("Pemesan  : %s\n", nama)
		fmt.Printf("Studio   : %d\n", idx+1)
		fmt.Printf("Film     : %s\n", film[idx])
		fmt.Printf("Hari     : %s\n", jenisHari)
		fmt.Printf("Tiket    : %d x Rp%.0f\n", jumlah, harga)
		// baris diskon cuma dicetak kalau memang dapat potongan
		if diskon > 0 {
			fmt.Printf("Diskon   : -Rp%.0f\n", diskon)
		}
		fmt.Printf("Total    : Rp%.0f\n", total)
		fmt.Printf("Tunai    : Rp%.0f\n", bayar)
		fmt.Printf("Kembali  : Rp%.0f\n", kembali)
		fmt.Println("------------------------")

		// kalau 'y' cukup break buat lanjut iterasi berikutnya, kalau 'n' set flag selesai
		for {
			fmt.Print("\nTransaksi lagi? (y/n): ")
			fmt.Scan(&jawab)
			if jawab == "y" || jawab == "Y" {
				break
			} else if jawab == "n" || jawab == "N" {
				selesai = true
				break
			}
			fmt.Println("Masukkan y atau n.")
		}
	}

	// laporan akhir setelah loop kasir berhenti
	fmt.Println("\n--- REKAP HARIAN ---")
	fmt.Printf("Transaksi : %d\n", trx)
	fmt.Printf("Terjual   : %d tiket\n", tiketTerjual)
	fmt.Printf("Omzet     : Rp%.0f\n", omzet)
	fmt.Println("\nSisa Kursi:")
	for i := 0; i < len(film); i++ {
		fmt.Printf("%2d. %-26s : %d\n", i+1, film[i], kursi[i])
	}
}