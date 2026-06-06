package main

import "fmt"

const NMAX = 4

type data struct {
	Judul           string
	Penulis         string
	Pembimbing      string
	topikPenelitian string
	statusKelulusan string
	tahunLulus      int
}
type tabData [NMAX]data

func nambahDokumen(A *tabData, n *int) {
	//FUNGSI UNTUK MENAMBAHAN DOKUMEN KE DALAM ARRAY
	if *n < NMAX {
		fmt.Println("--- Tambah Dokumen Skripsi ---")

		fmt.Print("Masukkan Judul: ")
		fmt.Scan(&A[*n].Judul)

		fmt.Print("Masukkan Penulis: ")
		fmt.Scan(&A[*n].Penulis)

		fmt.Print("Masukkan Pembimbing: ")
		fmt.Scan(&A[*n].Pembimbing)

		fmt.Print("Masukkan Topik Penelitian: ")
		fmt.Scan(&A[*n].topikPenelitian)

		fmt.Print("Masukkan Status Kelulusan: ")
		fmt.Scan(&A[*n].statusKelulusan)

		fmt.Print("Masukkan Tahun Lulus: ")
		fmt.Scan(&A[*n].tahunLulus)

		*n = *n + 1
		fmt.Println("Data berhasil disimpan!")
	} else {
		fmt.Println("Jumlah dokumen sudah mencapai batas maksimum.")
	}
}

func hapusDokumen(A *tabData, n *int) {
	//FUNGSI UNTUK MENGHAPUS DOKUMEN DARI ARRAY
	var index int
	fmt.Println("--- Hapus Dokumen Skripsi ---")
	fmt.Printf("Masukkan nomor dokumen yang ingin dihapus (1-%d): ", *n)
	fmt.Scan(&index)
	if index >= 1 && index <= *n {
		for i := index - 1; i < *n-1; i++ {
			A[i] = A[i+1]
		}
		*n = *n - 1
		fmt.Println("Dokumen berhasil dihapus!")
	} else {
		fmt.Println("Nomor dokumen tidak valid.")
	}
}

func lihatDokumen(A *tabData, n int) {
	//FUNGSI UNTUK MELIHAT DOKUMEN YANG ADA DI DALAM ARRAY
	fmt.Println("--- Daftar Dokumen Skripsi ---")
	for i := 0; i < n; i++ {
		fmt.Printf("Dokumen %d:\n", i+1)
		fmt.Printf("  Judul: %s\n", A[i].Judul)
		fmt.Printf("  Penulis: %s\n", A[i].Penulis)
		fmt.Printf("  Pembimbing: %s\n", A[i].Pembimbing)
		fmt.Printf("  Topik Penelitian: %s\n", A[i].topikPenelitian)
		fmt.Printf("  Status Kelulusan: %s\n", A[i].statusKelulusan)
		fmt.Printf("  Tahun Lulus: %d\n", A[i].tahunLulus)
	}
}

func sequentialSearch(A *tabData, n int, judul string) int {
	//FUNGSI UNTUK MELAKUKAN PENCARIAN DOKUMEN BERDASARKAN JUDUL DENGAN METODE SEQUENTIAL SEARCH
	for i := 0; i < n; i++ {
		if A[i].Judul == judul {
			return i
		}
	}
	return -1
}

func binarySearch(A *tabData, n int, judul string) int {
	//FUNGSI UNTUK MELAKUKAN PENCARIAN DOKUMEN BERDASARKAN JUDUL DENGAN METODE BINARY SEARCH
	low := 0
	high := n - 1
	for low <= high {
		mid := (low + high) / 2
		if A[mid].Judul == judul {
			return mid
		} else if A[mid].Judul < judul {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return -1
}

func main() {
	var A tabData
	var jumlah int = 0
	var menu int
	var kembaliMenu bool = true
	for kembaliMenu {
		fmt.Printf("-------------------MENU--------------------\n")
		fmt.Println("1. Tambah Dokumen")
		fmt.Println("2. Lihat Dokumen")
		fmt.Println("3. Hapus Dokumen")
		fmt.Println("4. Cari Dokumen")
		fmt.Println("5. Keluar")
		fmt.Scan(&menu)
		if menu == 1 {
			nambahDokumen(&A, &jumlah)
		} else if menu == 2 {
			lihatDokumen(&A, jumlah)
		} else if menu == 3 {
			hapusDokumen(&A, &jumlah)
		} else if menu == 4 {
			fmt.Print("Masukkan judul dokumen yang ingin dicari: ")
			var judul string
			fmt.Scan(&judul)
			index := sequentialSearch(&A, jumlah, judul)
			if index != -1 {
				fmt.Printf("Dokumen ditemukan pada posisi %d:\n", index+1)
				fmt.Printf("  Judul: %s\n", A[index].Judul)
				fmt.Printf("  Penulis: %s\n", A[index].Penulis)
				fmt.Printf("  Pembimbing: %s\n", A[index].Pembimbing)
				fmt.Printf("  Topik Penelitian: %s\n", A[index].topikPenelitian)
				fmt.Printf("  Status Kelulusan: %s\n", A[index].statusKelulusan)
				fmt.Printf("  Tahun Lulus: %d\n", A[index].tahunLulus)
			} else {
				fmt.Println("Dokumen tidak ditemukan.")
			}
		} else if menu == 5 {
			fmt.Println("Terima kasih telah menggunakan program ini!")
			kembaliMenu = false
		}
	}
}