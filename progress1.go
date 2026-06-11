package main

import "fmt"

const NMAX = 100

type Pengeluaran struct {
	kategori string
	jumlah   int
}

var data [NMAX]Pengeluaran
var n int

// INPUT DATA 
func tambahData() {
	var kategori string
	var jumlah int

	fmt.Print("Masukkan kategori : ")
	fmt.Scan(&kategori)

	fmt.Print("Masukkan jumlah pengeluaran : ")
	fmt.Scan(&jumlah)

	data[n].kategori = kategori
	data[n].jumlah = jumlah
	n++

	fmt.Println("Data berhasil ditambahkan")
}

// TAMPILKAN DATA
func tampilkanData() {
	var i int

	if n == 0 {
		fmt.Println("Belum ada data")
		return
	}

	fmt.Println("\n===== DATA PENGELUARAN =====")

	for i = 0; i < n; i++ {
		fmt.Println(i+1, ".", data[i].kategori, "-", data[i].jumlah)
	}
}

// TOTAL PENGELUARAN 
func hitungTotal() {
	var i, total int

	for i = 0; i < n; i++ {
		total = total + data[i].jumlah
	}

	fmt.Println("Total pengeluaran :", total)
}

// NILAI TERBESAR 
func pengeluaranTerbesar() {
	var i, idxMax int

	if n == 0 {
		fmt.Println("Data kosong")
		return
	}

	idxMax = 0

	for i = 1; i < n; i++ {
		if data[i].jumlah > data[idxMax].jumlah {
			idxMax = i
		}
	}

	fmt.Println("Pengeluaran terbesar :")
	fmt.Println("Kategori :", data[idxMax].kategori)
	fmt.Println("Jumlah   :", data[idxMax].jumlah)
}

// SEQUENTIAL SEARCH
func cariKategori() {
	var cari string
	var i int
	var ketemu bool

	fmt.Print("Masukkan kategori yang dicari : ")
	fmt.Scan(&cari)

	ketemu = false

	for i = 0; i < n; i++ {
		if data[i].kategori == cari {
			fmt.Println("Data ditemukan")
			fmt.Println("Kategori :", data[i].kategori)
			fmt.Println("Jumlah   :", data[i].jumlah)
			ketemu = true
		}
	}

	if !ketemu {
		fmt.Println("Data tidak ditemukan")
	}
}

// PROGRAM UTAMA
func main() {
	var pilihan int

	for pilihan != 6 {

		fmt.Println("\n===== PILIH FITUR =====")
		fmt.Println("1. Tambah Data")
		fmt.Println("2. Tampilkan Data")
		fmt.Println("3. Hitung Total")
		fmt.Println("4. Pengeluaran Terbesar")
		fmt.Println("5. Cari Kategori")
		fmt.Println("6. Keluar")
		fmt.Print("Pilih menu : ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {
			tambahData()
		} else if pilihan == 2 {
			tampilkanData()
		} else if pilihan == 3 {
			hitungTotal()
		} else if pilihan == 4 {
			pengeluaranTerbesar()
		} else if pilihan == 5 {
			cariKategori()
		} else if pilihan == 6 {
			fmt.Println("Program selesai")
		} else {
			fmt.Println("Menu tidak tersedia")
		}
	}
}