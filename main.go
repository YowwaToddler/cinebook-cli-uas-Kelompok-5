package main

import "fmt"

func main() {
	// jumlah film disimpan di const biar gampang kalau nanti mau ditambah
	const jmlFilm = 10

	// indeks array films dan kursi saling berpasangan (indeks 0 = film pertama)
	films := [jmlFilm]string{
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

	kursi := [jmlFilm]int{30, 25, 20, 35, 40, 50, 20, 30, 25, 20}

	// variabel rekap ditaruh di luar loop biar nilainya nggak ke-reset tiap ganti pembeli
	var totalTrx, totalTiket int
	var omzet float64
	jalan := true // kontrol loop utama (bool)

	fmt.Println("=== CineBook CLI ===")

	// loop utama, jalan terus selama user masih mau transaksi
	for jalan {
		// cek dulu total semua kursi, kalau 0 semua langsung berhenti
		sisaSemua := 0
		for i := 0; i < jmlFilm; i++ {
			sisaSemua += kursi[i]
		}
		if sisaSemua == 0 {
			fmt.Println("\nSemua tiket hari ini sudah habis.")
			break
		}

		// tampilkan menu film, %2d biar nomor sejajar, %-26s biar judul rata kiri
		fmt.Println("\nDaftar Film:")
		for i := 0; i < jmlFilm; i++ {
			if kursi[i] == 0 {
				fmt.Printf("%2d. %-26s [HABIS]\n", i+1, films[i])
			} else {
				fmt.Printf("%2d. %-26s (%d kursi)\n", i+1, films[i], kursi[i])
			}
		}

		// variabel lokal per transaksi
		var nama, jawab, ketHari string
		var pilih, idx, hari, qty int
		var harga, subtotal, diskon, total, bayar, kembali float64
		var pelajar bool

		fmt.Print("\nNama pemesan (1 kata): ")
		fmt.Scan(&nama)

		// validasi pilih film (loop terus sampai input benar)
		for {
			fmt.Printf("Pilih film (1-%d): ", jmlFilm)
			// cek error kalau user malah ketik huruf bukan angka
			if _, err := fmt.Scan(&pilih); err != nil {
				var dump string
				fmt.Scanln(&dump) // buang sisa karakter salah di buffer biar nggak infinite loop
				fmt.Println("Input harus angka.")
				continue
			}

			if pilih < 1 || pilih > jmlFilm {
				fmt.Printf("Pilih angka 1 sampai %d.\n", jmlFilm)
				continue
			}

			idx = pilih - 1 // ubah nomor menu (1-10) jadi indeks array (0-9)
			if kursi[idx] == 0 {
				fmt.Println("Kursi film ini habis, pilih yang lain.")
				continue
			}
			break // input valid, keluar dari loop validasi
		}

		// validasi pilih hari pakai switch biar lebih rapi dari if-else
		for {
			fmt.Print("Hari (1. Weekday 35rb / 2. Weekend 50rb): ")
			if _, err := fmt.Scan(&hari); err != nil {
				var dump string
				fmt.Scanln(&dump)
				fmt.Println("Input harus angka 1 atau 2.")
				continue
			}

			switch hari {
			case 1:
				ketHari = "Weekday"
				harga = 35000
			case 2:
				ketHari = "Weekend"
				harga = 50000
			default:
				fmt.Println("Pilihan cuma 1 atau 2.")
				continue
			}
			break
		}

		// validasi jumlah tiket, nggak boleh <= 0 atau lebih dari sisa kursi
		for {
			fmt.Printf("Jumlah tiket (maks %d): ", kursi[idx])
			if _, err := fmt.Scan(&qty); err != nil {
				var dump string
				fmt.Scanln(&dump)
				fmt.Println("Masukkan angka bulat.")
				continue
			}

			if qty <= 0 {
				fmt.Println("Minimal pesan 1 tiket.")
			} else if qty > kursi[idx] {
				fmt.Printf("Kursi nggak cukup, sisa %d.\n", kursi[idx])
			} else {
				break
			}
		}

		// validasi status pelajar buat ngisi variabel bool
		for {
			fmt.Print("Kartu pelajar? Diskon 15% (y/n): ")
			fmt.Scan(&jawab)
			if jawab == "y" || jawab == "Y" {
				pelajar = true
				break
			} else if jawab == "n" || jawab == "N" {
				pelajar = false
				break
			}
			fmt.Println("Ketik y atau n.")
		}

		// qty (int) harus di-cast ke float64 dulu sebelum dikali harga (float64)
		subtotal = float64(qty) * harga

		// pakai dua if terpisah biar diskon pelajar dan rombongan bisa digabung
		if pelajar {
			diskon += subtotal * 0.15
		}
		if qty >= 4 {
			diskon += subtotal * 0.10
		}
		total = subtotal - diskon

		// %.0f buat tampilkan float tanpa angka di belakang koma
		fmt.Printf("\nSubtotal : Rp%.0f\n", subtotal)
		fmt.Printf("Diskon   : Rp%.0f\n", diskon)
		fmt.Printf("Total    : Rp%.0f\n", total)

		// validasi uang bayar biar nggak kurang dari total
		for {
			fmt.Print("Uang bayar: Rp")
			if _, err := fmt.Scan(&bayar); err != nil {
				var dump string
				fmt.Scanln(&dump)
				fmt.Println("Nominal harus angka.")
				continue
			}
			if bayar < total {
				fmt.Printf("Uang kurang Rp%.0f.\n", total-bayar)
				continue
			}
			kembali = bayar - total
			break
		}

		// update sisa kursi film dan tambah data rekap harian
		kursi[idx] -= qty
		totalTrx++
		totalTiket += qty
		omzet += total

		// cetak struk tiket sederhana (%t untuk menampilkan tipe bool)
		fmt.Println("\n---------------------------------")
		fmt.Println("          TIKET BIOSKOP          ")
		fmt.Println("---------------------------------")
		fmt.Printf("Pemesan : %s\n", nama)
		fmt.Printf("Film    : %s\n", films[idx])
		fmt.Printf("Hari    : %s\n", ketHari)
		fmt.Printf("Jumlah  : %d tiket\n", qty)
		fmt.Printf("Pelajar : %t\n", pelajar)
		fmt.Println("---------------------------------")
		fmt.Printf("Total   : Rp%.0f\n", total)
		fmt.Printf("Bayar   : Rp%.0f\n", bayar)
		fmt.Printf("Kembali : Rp%.0f\n", kembali)
		fmt.Println("---------------------------------")

		// konfirmasi lanjut transaksi atau keluar ke rekap harian
		for {
			fmt.Print("\nTransaksi lagi? (y/n): ")
			fmt.Scan(&jawab)
			if jawab == "y" || jawab == "Y" {
				jalan = true
				break
			} else if jawab == "n" || jawab == "N" {
				jalan = false
				break
			}
			fmt.Println("Ketik y atau n.")
		}
	}

	// rekap akhir sebelum program tutup
	fmt.Println("\n=== Rekap Harian ===")
	fmt.Printf("Transaksi : %d\n", totalTrx)
	fmt.Printf("Terjual   : %d tiket\n", totalTiket)
	fmt.Printf("Omzet     : Rp%.0f\n", omzet)
	fmt.Println("\nSisa Kursi:")
	for i := 0; i < jmlFilm; i++ {
		fmt.Printf("%2d. %-26s : %d\n", i+1, films[i], kursi[i])
	}
}