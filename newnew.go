package main

import "fmt"

func main() {
	// 1. Deklarasi Tipe Data Dasar (int, float64, string, bool)
	var nim, nama, statusAbsen string
	var pilihan, hadir, izin, sakit, alpha, totalPertemuan int
	var persentase float64
	var sudahAdaData, jalan, validInput bool

	// Tambahan 2 data contoh bawaan (Evita & Hanna)
	var nim1, nama1, nim2, nama2 string
	var hadir1, izin1, sakit1, alpha1, total1 int
	var hadir2, izin2, sakit2, alpha2, total2 int

	nim1 = "103032600155"
	nama1 = "Evita"
	hadir1 = 14
	izin1 = 1
	sakit1 = 1
	alpha1 = 0
	total1 = 16 // 87.50% -> LAYAK

	nim2 = "103032600133"
	nama2 = "Hanna"
	hadir2 = 10
	izin2 = 2
	sakit2 = 2
	alpha2 = 2
	total2 = 16 // 62.50% -> TIDAK LAYAK

	sudahAdaData = false
	jalan = true

	// 2. Perulangan gaya WHILE (mengulang selama kondisi jalan == true)
	for jalan == true {
		fmt.Println("\n=== SISTEM MONITORING KEHADIRAN MAHASISWA ===")
		fmt.Println("1. Input Data Mahasiswa")
		fmt.Println("2. Input Kehadiran (Absensi)")
		fmt.Println("3. Lihat Rekap & Kelayakan UAS")
		fmt.Println("4. Keluar")
		fmt.Print("Pilih menu (1-4): ")
		fmt.Scan(&pilihan)

		// 3. Percabangan IF - ELSE IF - ELSE
		if pilihan == 1 {
			fmt.Print("Masukkan NIM (tanpa spasi): ")
			fmt.Scan(&nim)

			// Jika yang dimasukkan NIM contoh (Evita / Hanna), datanya langsung terisi otomatis
			if nim == nim1 {
				nama = nama1
				hadir = hadir1
				izin = izin1
				sakit = sakit1
				alpha = alpha1
				totalPertemuan = total1
				sudahAdaData = true
				fmt.Println("Berhasil: Data contoh Evita ditemukan! Silakan pilih menu 3 untuk lihat rekap.")
			} else if nim == nim2 {
				nama = nama2
				hadir = hadir2
				izin = izin2
				sakit = sakit2
				alpha = alpha2
				totalPertemuan = total2
				sudahAdaData = true
				fmt.Println("Berhasil: Data contoh Hanna ditemukan! Silakan pilih menu 3 untuk lihat rekap.")
			} else {
				fmt.Print("Masukkan Nama Panggilan (tanpa spasi): ")
				fmt.Scan(&nama)

				// Reset nilai awal
				hadir = 0
				izin = 0
				sakit = 0
				alpha = 0
				totalPertemuan = 0
				sudahAdaData = true

				fmt.Println("Berhasil: Data mahasiswa tersimpan!")
			}

		} else if pilihan == 2 {
			// Cek boolean apakah data mahasiswa sudah diisi
			if sudahAdaData == false {
				fmt.Println("Error: Data mahasiswa belum ada! Pilih menu 1 dulu.")
			} else if totalPertemuan >= 16 {
				fmt.Println("Error: Batas maksimal 16 pertemuan sudah tercapai!")
			} else {
				// 4. Perulangan gaya REPEAT - UNTIL untuk validasi input kode absen
				validInput = false
				for {
					fmt.Print("Masukkan Status (H = Hadir, I = Izin, S = Sakit, A = Alpha): ")
					fmt.Scan(&statusAbsen)

					if statusAbsen == "H" || statusAbsen == "h" {
						hadir = hadir + 1
						totalPertemuan = totalPertemuan + 1
						validInput = true
						fmt.Println("Berhasil: Status Hadir tercatat.")
					} else if statusAbsen == "I" || statusAbsen == "i" {
						izin = izin + 1
						totalPertemuan = totalPertemuan + 1
						validInput = true
						fmt.Println("Berhasil: Status Izin tercatat.")
					} else if statusAbsen == "S" || statusAbsen == "s" {
						sakit = sakit + 1
						totalPertemuan = totalPertemuan + 1
						validInput = true
						fmt.Println("Berhasil: Status Sakit tercatat.")
					} else if statusAbsen == "A" || statusAbsen == "a" {
						alpha = alpha + 1
						totalPertemuan = totalPertemuan + 1
						validInput = true
						fmt.Println("Berhasil: Status Alpha tercatat.")
					} else {
						fmt.Println("Error: Kode salah! Ulangi masukkan H, I, S, atau A.")
					}

					// Syarat berhenti (UNTIL validInput == true)
					if validInput == true {
						break
					}
				}

				// 5. Penggunaan MOD (%) untuk cek evaluasi tiap kelipatan 4 pertemuan
				if totalPertemuan%4 == 0 {
					fmt.Println("Info: Sudah mencapai kelipatan 4 pertemuan (Evaluasi Bulanan).")
				}
			}

		} else if pilihan == 3 {
			if sudahAdaData == false {
				fmt.Println("Error: Belum ada data mahasiswa!")
			} else if totalPertemuan == 0 {
				fmt.Println("Error: Belum ada data absensi yang diinput!")
			} else {
				// 6. Penggunaan DIV (/) untuk menghitung persentase dan jumlah minggu
				var jumlahMinggu int
				jumlahMinggu = totalPertemuan / 4 // DIV (pembagian bilangan bulat)
				persentase = (float64(hadir) / float64(totalPertemuan)) * 100.0

				fmt.Println("\n--- REKAP KEHADIRAN MAHASISWA ---")
				fmt.Println("NIM             :", nim)
				fmt.Println("Nama            :", nama)
				fmt.Println("Total Pertemuan :", totalPertemuan, "kali (", jumlahMinggu, "bulan perkuliahan)")
				fmt.Println("Rincian         : H =", hadir, "| I =", izin, "| S =", sakit, "| A =", alpha)
				fmt.Printf("Persentase Hadir: %.2f%%\n", persentase)

				// Percabangan kelayakan UAS
				if persentase >= 75.0 {
					fmt.Println("Status Ujian    : LAYAK MENGIKUTI UAS")
				} else {
					fmt.Println("Status Ujian    : TIDAK LAYAK MENGIKUTI UAS")
				}
			}

		} else if pilihan == 4 {
			jalan = false // Menghentikan perulangan WHILE
			fmt.Println("Program selesai. Terima kasih!")

		} else {
			fmt.Println("Error: Pilihan menu tidak valid! Masukkan angka 1-4.")
		}
	}
}
