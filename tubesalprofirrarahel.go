package main

import "fmt"

type Pengeluaran struct {
	ID       int
	Kategori string
	Jumlah   int 
	Catatan  string
}

func main() {
	var totalBudget int = 5000000 
	var daftar [100]Pengeluaran   
	var jumlahData int = 0        
	var nextID int = 1

	daftar[0] = Pengeluaran{ID: nextID, Kategori: "transportasi", Jumlah: 1200000, Catatan: "Tiket Kereta PP"}
	jumlahData++
	nextID++
	daftar[1] = Pengeluaran{ID: nextID, Kategori: "akomodasi", Jumlah: 2000000, Catatan: "Hotel 3 Malam"}
	jumlahData++
	nextID++
	daftar[2] = Pengeluaran{ID: nextID, Kategori: "makanan", Jumlah: 500000, Catatan: "Makan Kuliner"}
	jumlahData++
	nextID++

	var pilihan int = 0

	for pilihan != 7 {
		fmt.Println("\n=== APLIKASI PENGELOLAAN BUDGET TRAVELING ===")
		fmt.Println("1. Tambah Pengeluaran")
		fmt.Println("2. Ubah Pengeluaran")
		fmt.Println("3. Hapus Pengeluaran")
		fmt.Println("4. Urutkan Data (Selection / Insertion)")
		fmt.Println("5. Cari Data Kategori (Sequential / Binary)")
		fmt.Println("6. Tampilkan Laporan & Saran")
		fmt.Println("7. Keluar")
		fmt.Print("Pilih menu (1-7): ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {
			if jumlahData >= 100 {
				fmt.Println("Maaf, memori penyimpanan penuh!")
			} else {
				var kat, cat string
				var jml int
				fmt.Print("Masukkan Kategori (transportasi/akomodasi/makanan/hiburan): ")
				fmt.Scan(&kat)
				fmt.Print("Masukkan Jumlah (Rp): ")
				fmt.Scan(&jml)
				fmt.Print("Masukkan Catatan: ")
				fmt.Scan(&cat)

				daftar[jumlahData] = Pengeluaran{ID: nextID, Kategori: kat, Jumlah: jml, Catatan: cat}
				jumlahData++
				nextID++
				fmt.Println("Data berhasil ditambahkan!")
			}

		} else if pilihan == 2 {
			var idCari int
			var ketemu bool = false
			fmt.Print("Masukkan ID pengeluaran yang ingin diubah: ")
			fmt.Scan(&idCari)

			for i := 0; i < jumlahData; i++ {
				if daftar[i].ID == idCari {
					ketemu = true
					fmt.Print("Masukkan Kategori Baru: ")
					fmt.Scan(&daftar[i].Kategori)
					fmt.Print("Masukkan Jumlah Baru (Rp): ")
					fmt.Scan(&daftar[i].Jumlah)
					fmt.Print("Masukkan Catatan Baru: ")
					fmt.Scan(&daftar[i].Catatan)
					fmt.Println("Data berhasil diperbarui!")
					break
				}
			}
			if !ketemu {
				fmt.Println("ID tidak ditemukan!")
			}

		} else if pilihan == 3 {
			var idHapus int
			var indexHapus int = -1
			fmt.Print("Masukkan ID pengeluaran yang ingin dihapus: ")
			fmt.Scan(&idHapus)

			for i := 0; i < jumlahData; i++ {
				if daftar[i].ID == idHapus {
					indexHapus = i
					break
				}
			}

			if indexHapus != -1 {
				for i := indexHapus; i < jumlahData-1; i++ {
					daftar[i] = daftar[i+1]
				}
				jumlahData--
				fmt.Println("Data pengeluaran berhasil dihapus!")
			} else {
				fmt.Println("ID tidak ditemukan!")
			}

		} else if pilihan == 4 {
			var subPilihan int
			fmt.Println("1. Urutkan Jumlah (Ascending - Selection Sort)")
			fmt.Println("2. Urutkan Kategori (Ascending - Insertion Sort)")
			fmt.Print("Pilih jenis urutan: ")
			fmt.Scan(&subPilihan)

			if subPilihan == 1 {
				for i := 0; i < jumlahData-1; i++ {
					var minIdx int = i
					for j := i + 1; j < jumlahData; j++ {
						if daftar[j].Jumlah < daftar[minIdx].Jumlah {
							minIdx = j
						}
					}
					var temp Pengeluaran = daftar[i]
					daftar[i] = daftar[minIdx]
					daftar[minIdx] = temp
				}
				fmt.Println("Data berhasil diurutkan berdasarkan Jumlah!")
			} else if subPilihan == 2 {
				for i := 1; i < jumlahData; i++ {
					var key Pengeluaran = daftar[i]
					var j int = i - 1
					for j >= 0 && daftar[j].Kategori > key.Kategori {
						daftar[j+1] = daftar[j]
						j--
					}
					daftar[j+1] = key
				}
				fmt.Println("Data berhasil diurutkan berdasarkan Kategori!")
			}

			fmt.Println("\nHasil setelah diurutkan:")
			for i := 0; i < jumlahData; i++ {
				fmt.Printf("ID: %d | Kategori: %s | Jumlah: Rp%d | Ket: %s\n", daftar[i].ID, daftar[i].Kategori, daftar[i].Jumlah, daftar[i].Catatan)
			}

		} else if pilihan == 5 {
			var subPilihan int
			var katCari string
			fmt.Print("Masukkan kategori yang dicari: ")
			fmt.Scan(&katCari)

			fmt.Println("1. Metode Sequential Search")
			fmt.Println("2. Metode Binary Search (Pastikan sudah disort kategori dulu!)")
			fmt.Print("Pilih metode pencarian: ")
			fmt.Scan(&subPilihan)

			var adaHasil bool = false

			if subPilihan == 1 {
				for i := 0; i < jumlahData; i++ {
					if daftar[i].Kategori == katCari {
						fmt.Printf("Ditemukan -> ID: %d, Jumlah: Rp%d, Catatan: %s\n", daftar[i].ID, daftar[i].Jumlah, daftar[i].Catatan)
						adaHasil = true
					}
				}
			} else if subPilihan == 2 {
				var low int = 0
				var high int = jumlahData - 1
				var idxKetemu int = -1

				for low <= high {
					var mid int = (low + high) / 2
					if daftar[mid].Kategori == katCari {
						idxKetemu = mid
						break
					} else if daftar[mid].Kategori < katCari {
						low = mid + 1
					} else {
						high = mid - 1
					}
				}

				if idxKetemu != -1 {
					adaHasil = true
					var l int = idxKetemu
					for l >= 0 && daftar[l].Kategori == katCari {
						fmt.Printf("Ditemukan -> ID: %d, Jumlah: Rp%d, Catatan: %s\n", daftar[l].ID, daftar[l].Jumlah, daftar[l].Catatan)
						l--
					}
					var r int = idxKetemu + 1
					for r < jumlahData && daftar[r].Kategori == katCari {
						fmt.Printf("Ditemukan -> ID: %d, Jumlah: Rp%d, Catatan: %s\n", daftar[r].ID, daftar[r].Jumlah, daftar[r].Catatan)
						r++
					}
				}
			}

			if !adaHasil {
				fmt.Println("Kategori tersebut tidak ditemukan dalam daftar pengeluaran.")
			}

		} else if pilihan == 6 {
			var totalPengeluaran int = 0
			for i := 0; i < jumlahData; i++ {
				totalPengeluaran += daftar[i].Jumlah
			}

			var selisih int = totalBudget - totalPengeluaran

			fmt.Println("\n======================================")
			fmt.Println("        LAPORAN ANGGARAN TRAVEL       ")
			fmt.Println("======================================")
			fmt.Printf("Total Alokasi Anggaran : Rp%d\n", totalBudget)
			fmt.Printf("Total Pengeluaran Saat Ini : Rp%d\n", totalPengeluaran)

			if selisih >= 0 {
				fmt.Printf("Sisa Saldo Anda (Hemat) : Rp%d\n", selisih)
			} else {
				fmt.Printf("Anggaran Anda Minus (Over) : Rp%d\n", -selisih)
			}
			fmt.Println("--------------------------------------")

			if totalPengeluaran > totalBudget {
				fmt.Println("Saran: Budget Anda jebol! Mohon kurangi pengeluaran untuk hiburan/akomodasi mewah.")
			} else if totalPengeluaran >= (totalBudget * 80 / 100) {
				fmt.Println("Saran: Anggaran sudah menipis (di atas 80%). Batasi belanja oleh-oleh non-esensial.")
			} else {
				fmt.Println("Saran: Keuangan Anda sangat sehat, pertahankan pola belanja ini!")
			}
			fmt.Println("======================================")

		} else if pilihan == 7 {
			fmt.Println("Terima kasih telah menggunakan aplikasi ini!")
		} else {
			fmt.Println("Pilihan menu tidak valid!")
		}
	}
}