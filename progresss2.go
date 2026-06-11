package main

import "fmt"

const NMAX = 100

type tabKategori [NMAX]string
type tabJumlah [NMAX]int

func tambahData(kat *tabKategori, jml *tabJumlah, n *int) {
	if *n < NMAX {
		fmt.Print("Kategori: ")
		fmt.Scan(&kat[*n])

		fmt.Print("Jumlah: ")
		fmt.Scan(&jml[*n])

		*n++
	}
}

func ubahData(kat *tabKategori, jml *tabJumlah, n int) {
	var idx int

	fmt.Print("Index data yang diubah: ")
	fmt.Scan(&idx)

	if idx >= 0 && idx < n {
		fmt.Print("Kategori baru: ")
		fmt.Scan(&kat[idx])

		fmt.Print("Jumlah baru: ")
		fmt.Scan(&jml[idx])
	}
}

func hapusData(kat *tabKategori, jml *tabJumlah, n *int) {
	var idx int

	fmt.Print("Index data yang dihapus: ")
	fmt.Scan(&idx)

	if idx >= 0 && idx < *n {
		for i := idx; i < *n-1; i++ {
			kat[i] = kat[i+1]
			jml[i] = jml[i+1]
		}
		*n--
	}
}

func tampilData(kat tabKategori, jml tabJumlah, n int) {
	fmt.Println("\nDaftar Pengeluaran")
	for i := 0; i < n; i++ {
		fmt.Println(i, kat[i], jml[i])
	}
}

func totalPengeluaran(jml tabJumlah, n int) int {
	total := 0

	for i := 0; i < n; i++ {
		total += jml[i]
	}

	return total
}

func seqSearch(kat tabKategori, n int, x string) int {
	idx := -1
	k := 0

	for idx == -1 && k < n {
		if kat[k] == x {
			idx = k
		}
		k++
	}

	return idx
}

func insertionSortKategori(kat *tabKategori, jml *tabJumlah, n int) {
	var pass, i int
	var tempKat string
	var tempJml int

	for pass = 1; pass < n; pass++ {
		tempKat = kat[pass]
		tempJml = jml[pass]

		i = pass

		for i > 0 && tempKat < kat[i-1] {
			kat[i] = kat[i-1]
			jml[i] = jml[i-1]
			i--
		}

		kat[i] = tempKat
		jml[i] = tempJml
	}
}

func binSearch(kat tabKategori, n int, x string) int {
	left := 0
	right := n - 1
	idx := -1

	for left <= right && idx == -1 {
		mid := (left + right) / 2

		if x < kat[mid] {
			right = mid - 1
		} else if x > kat[mid] {
			left = mid + 1
		} else {
			idx = mid
		}
	}

	return idx
}

func selectionSortJumlah(kat *tabKategori, jml *tabJumlah, n int) {
	var pass, idxMin int
	var tempJml int
	var tempKat string

	for pass = 0; pass < n-1; pass++ {

		idxMin = pass

		for i := pass + 1; i < n; i++ {
			if jml[i] < jml[idxMin] {
				idxMin = i
			}
		}

		tempJml = jml[pass]
		jml[pass] = jml[idxMin]
		jml[idxMin] = tempJml

		tempKat = kat[pass]
		kat[pass] = kat[idxMin]
		kat[idxMin] = tempKat
	}
}

func laporan(kat tabKategori, jml tabJumlah, n int, budget int) {
	total := totalPengeluaran(jml, n)

	fmt.Println("\n===== LAPORAN =====")

	for i := 0; i < n; i++ {
		fmt.Println(kat[i], "-", jml[i])
	}

	fmt.Println("Budget :", budget)
	fmt.Println("Total Pengeluaran :", total)
	fmt.Println("Sisa Budget :", budget-total)

	if total > budget {
		fmt.Println("Saran: Kurangi pengeluaran hiburan atau makanan.")
	} else {
		fmt.Println("Budget masih aman.")
	}
}

func main() {
	var kategori tabKategori
	var jumlah tabJumlah

	var n int
	var menu int
	var budget int
	var cari string
	var idx int

	fmt.Print("Masukkan Budget Perjalanan: ")
	fmt.Scan(&budget)

	for menu != 9 {

		fmt.Println("\n===== MENU =====")
		fmt.Println("1. Tambah Data")
		fmt.Println("2. Ubah Data")
		fmt.Println("3. Hapus Data")
		fmt.Println("4. Tampilkan Data")
		fmt.Println("5. Sequential Search")
		fmt.Println("6. Binary Search")
		fmt.Println("7. Selection Sort Jumlah")
		fmt.Println("8. Insertion Sort Kategori")
		fmt.Println("9. Laporan dan Keluar")

		fmt.Print("Pilih: ")
		fmt.Scan(&menu)

		switch menu {

		case 1:
			tambahData(&kategori, &jumlah, &n)

		case 2:
			ubahData(&kategori, &jumlah, n)

		case 3:
			hapusData(&kategori, &jumlah, &n)

		case 4:
			tampilData(kategori, jumlah, n)

		case 5:
			fmt.Print("Cari kategori: ")
			fmt.Scan(&cari)

			idx = seqSearch(kategori, n, cari)

			if idx != -1 {
				fmt.Println("Ditemukan pada indeks", idx)
			} else {
				fmt.Println("Tidak ditemukan")
			}

		case 6:
			insertionSortKategori(&kategori, &jumlah, n)

			fmt.Print("Cari kategori: ")
			fmt.Scan(&cari)

			idx = binSearch(kategori, n, cari)

			if idx != -1 {
				fmt.Println("Ditemukan pada indeks", idx)
			} else {
				fmt.Println("Tidak ditemukan")
			}

		case 7:
			selectionSortJumlah(&kategori, &jumlah, n)
			fmt.Println("Data berhasil diurutkan berdasarkan jumlah")

		case 8:
			insertionSortKategori(&kategori, &jumlah, n)
			fmt.Println("Data berhasil diurutkan berdasarkan kategori")

		case 9:
			laporan(kategori, jumlah, n, budget)
		}
	}
}