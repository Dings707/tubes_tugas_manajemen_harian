package main

import "fmt"

// TIPE BENTUKAN
// Tugas menyimpan satu data tugas harian
type Tugas struct {
	ID       int
	Judul    string
	Kategori string
	Deadline string // Format: YYYY-MM-DD
	Status   string // "Selesai" atau "Belum"
}

// VARIABEL GLOBAL (hanya array utama dan pendukung langsungnya)

const MAKS = 100

var data [MAKS]Tugas
var n int = 0
var idBerikutnya int = 1

// SUBPROGRAM UTILITAS
// garisLurus mencetak garis pemisah
func garisLurus() {
	fmt.Println("-------------------------------------------------------")
}

// header menampilkan judul aplikasi
func header() {
	fmt.Println("=======================================================")
	fmt.Println("        APLIKASI MANAJEMEN TUGAS HARIAN")
	fmt.Println("=======================================================")
}

// inputStr membaca satu kata dari pengguna
// prompt : teks yang ditampilkan ke pengguna
// return : string hasil input
func inputStr(prompt string) string {
	fmt.Print(prompt)
	var s string
	fmt.Scan(&s)
	return s
}

// inputAngka membaca angka integer dari pengguna
// prompt : teks yang ditampilkan ke pengguna
// return : integer hasil input
func inputAngka(prompt string) int {
	fmt.Print(prompt)
	var x int
	fmt.Scan(&x)
	return x
}

// formatDeadlineValid memeriksa apakah format YYYY-MM-DD benar
// d      : string tanggal yang diperiksa
// return : true jika valid, false jika tidak
func formatDeadlineValid(d string) bool {
	if len(d) != 10 {
		return false
	}
	return d[4] == '-' && d[7] == '-'
}

// func tampilTugas(t Tugas) {
//     judul := t.Judul          // ← tambahkan ini di baris pertama fungsi
//     if len(judul) > 15 {
//         judul = judul[:12] + "..."
//     }
//     fmt.Printf("%-4d %-16s %-10s %-12s %s\n",
//         t.ID, judul, t.Kategori, t.Deadline, t.Status)
// }
// tampilTugas menampilkan satu baris data tugas dalam format tabel
// t : struct Tugas yang ditampilkan
//	judul := t.Judul
func tampilTugas(t Tugas) {
	judul := t.Judul
	if len(judul) > 15 {
		judul = judul[:12] + "..."
	}
	fmt.Printf("%-4d %-16s %-10s %-12s %s\n",
		t.ID, judul, t.Kategori, t.Deadline, t.Status)
}

// tampilHeader menampilkan baris header tabel
func tampilHeader() {
	garisLurus()
	fmt.Printf("%-4s %-16s %-10s %-12s %s\n",
		"ID", "Judul", "Kategori", "Deadline", "Status")
	garisLurus()
}

// tampilSemua menampilkan seluruh isi array data
func tampilSemua() {
	if n == 0 {
		fmt.Println("  Belum ada data tugas.")
		return
	}
	tampilHeader()
	for i := 0; i < n; i++ {
		tampilTugas(data[i])
	}
	garisLurus()
	fmt.Printf("  Total: %d tugas\n", n)
}

// salin membuat salinan array global ke array sementara
// temp : pointer ke array tujuan
func salin(temp *[MAKS]Tugas) {
	for i := 0; i < n; i++ {
		temp[i] = data[i]
	}
}

// SUBPROGRAM PENCARIAN

// cariSequentialByID mencari indeks tugas berdasarkan ID (Sequential Search)
// Digunakan untuk operasi umum saat array belum tentu terurut
// id     : ID yang dicari
// return : indeks jika ditemukan, -1 jika tidak
func cariSequentialByID(id int) int {
	hasil := -1
	i := 0
	for hasil == -1 && i < n {
		if data[i].ID == id {
			hasil = i
		}
		i++
	}
	return hasil
}

// cariBinaryByID mencari indeks tugas berdasarkan ID (Binary Search)
// Digunakan untuk edit & hapus — array diasumsikan terurut by ID (ID selalu naik)
// id     : ID yang dicari
// return : indeks jika ditemukan, -1 jika tidak
func cariBinaryByID(id int) int {
	kiri := 0
	kanan := n - 1
	hasil := -1
	for kiri <= kanan && hasil == -1 {
		tengah := (kiri + kanan) / 2
		if data[tengah].ID == id {
			hasil = tengah
		} else if data[tengah].ID < id {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return hasil
}

// cariByKategori menampilkan semua tugas dengan kategori tertentu (Sequential Search)
// kategori : string kategori yang dicari
func cariByKategori(kategori string) {
	ketemu := false
	tampilHeader()
	for i := 0; i < n; i++ {
		if data[i].Kategori == kategori {
			tampilTugas(data[i])
			ketemu = true
		}
	}
	garisLurus()
	if !ketemu {
		fmt.Println("  Tidak ada tugas dengan kategori tersebut.")
	}
}

// cariByDeadline menampilkan semua tugas dengan deadline tertentu (Binary Search)
// Array harus sudah terurut by deadline sebelum dipanggil
// tempArr  : salinan array yang sudah terurut
// jml      : jumlah elemen valid
// deadline : tanggal yang dicari
func cariByDeadline(tempArr [MAKS]Tugas, jml int, deadline string) {
	kiri, kanan := 0, jml-1
	idx := -1
	for kiri <= kanan && idx == -1 {
		tengah := (kiri + kanan) / 2
		if tempArr[tengah].Deadline == deadline {
			idx = tengah
		} else if tempArr[tengah].Deadline < deadline {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}

	if idx == -1 {
		fmt.Println("  Tidak ada tugas dengan deadline tersebut.")
		return
	}

	// Geser ke batas kiri agar semua deadline sama tertampil
	for idx > 0 && tempArr[idx-1].Deadline == deadline {
		idx--
	}

	tampilHeader()
	for idx < jml && tempArr[idx].Deadline == deadline {
		tampilTugas(tempArr[idx])
		idx++
	}
	garisLurus()
}

// SUBPROGRAM PENGURUTAN
// selectionSortDeadline mengurutkan array berdasarkan deadline (Selection Sort)
// arr       : pointer ke array yang diurutkan
// jml       : jumlah elemen valid
// ascending : true = deadline terkecil duluan, false = terbesar duluan
func selectionSortDeadline(arr *[MAKS]Tugas, jml int, ascending bool) {
	for i := 0; i < jml-1; i++ {
		idx := i
		for j := i + 1; j < jml; j++ {
			lebihKecil := arr[j].Deadline < arr[idx].Deadline
			if (ascending && lebihKecil) || (!ascending && !lebihKecil) {
				idx = j
			}
		}
		arr[i], arr[idx] = arr[idx], arr[i]
	}
}

// insertionSortStatus mengurutkan array berdasarkan status (Insertion Sort)
// arr       : pointer ke array yang diurutkan
// jml       : jumlah elemen valid
// ascending : true = Belum→Selesai, false = Selesai→Belum
func insertionSortStatus(arr *[MAKS]Tugas, jml int, ascending bool) {
	for i := 1; i < jml; i++ {
		kunci := arr[i]
		j := i - 1
		lanjut := true
		for j >= 0 && lanjut {
			perlu := false
			if ascending {
				perlu = arr[j].Status > kunci.Status
			} else {
				perlu = arr[j].Status < kunci.Status
			}
			if perlu {
				arr[j+1] = arr[j]
				j--
			} else {
				lanjut = false
			}
		}
		arr[j+1] = kunci
	}
}

// SUBPROGRAM REKURSIF (nilai tambahan - poin f)

// hitungSelesai menghitung jumlah tugas berstatus "Selesai" secara rekursif
// i      : indeks saat ini
// return : jumlah tugas Selesai dari indeks i sampai akhir
func hitungSelesai(i int) int {
	if i >= n {
		return 0
	}
	tambah := 0
	if data[i].Status == "Selesai" {
		tambah = 1
	}
	return tambah + hitungSelesai(i+1)
}

// SUBPROGRAM CRUD
// tambah menambahkan tugas baru ke array global
// Tidak ada parameter, membaca input langsung dari pengguna
func tambah() {
	if n >= MAKS {
		fmt.Println("  Data penuh!")
		return
	}

	var t Tugas
	t.ID = idBerikutnya
	t.Judul = inputStr("  Judul    : ")
	t.Kategori = inputStr("  Kategori : ")

	valid := false
	for !valid {
		t.Deadline = inputStr("  Deadline (YYYY-MM-DD): ")
		valid = formatDeadlineValid(t.Deadline)
		if !valid {
			fmt.Println("  Format salah, Gunakan YYYY-MM-DD")
		}
	}

	valid = false
	for !valid {
		t.Status = inputStr("  Status (Selesai/Belum): ")
		valid = t.Status == "Selesai" || t.Status == "Belum"
		if !valid {
			fmt.Println("  Status harus 'Selesai' atau 'Belum'")
		}
	}

	data[n] = t
	n++
	idBerikutnya++
	fmt.Println("  [OK] Tugas berhasil ditambahkan.")
}

// ubah mengubah data tugas berdasarkan ID menggunakan Binary Search
// Binary Search digunakan karena ID selalu bertambah (array terurut by ID)
func ubah() {
	tampilSemua()
	id := inputAngka("\n  ID tugas yang diubah: ")

	// Gunakan Binary Search untuk menemukan ID (poin d spesifikasi umum)
	idx := cariBinaryByID(id)
	if idx == -1 {
		fmt.Println("  ID tidak ditemukan.")
		return
	}

	fmt.Printf("\n  Data sekarang: %s | %s | %s | %s\n",
		data[idx].Judul, data[idx].Kategori, data[idx].Deadline, data[idx].Status)
	fmt.Println("  (Ketik ok untuk melewati field)")

	input := inputStr("  Judul baru    : ")
	if input != "skip" {
		data[idx].Judul = input
	}

	input = inputStr("  Kategori baru : ")
	if input != "skip" {
		data[idx].Kategori = input
	}

	valid := false
	for !valid {
		input = inputStr("  Deadline baru (YYYY-MM-DD / skip): ")
		if input == "skip" {
			valid = true
		} else if formatDeadlineValid(input) {
			data[idx].Deadline = input
			valid = true
		} else {
			fmt.Println("  Format salah!")
		}
	}

	valid = false
	for !valid {
		input = inputStr("  Status baru (Selesai/Belum / skip): ")
		if input == "skip" {
			valid = true
		} else if input == "Selesai" || input == "Belum" {
			data[idx].Status = input
			valid = true
		} else {
			fmt.Println("  Status harus 'Selesai' atau 'Belum'")
		}
	}

	fmt.Println("  [OK] Tugas berhasil diubah!")
}

// hapus menghapus tugas berdasarkan ID menggunakan Binary Search
// Binary Search digunakan karena ID selalu bertambah (array terurut by ID)
// Setelah ditemukan, elemen array digeser untuk menutup celah
func hapus() {
	tampilSemua()
	id := inputAngka("\n  ID tugas yang dihapus: ")

	// Gunakan Binary Search untuk menemukan ID (poin d spesifikasi umum)
	idx := cariBinaryByID(id)
	if idx == -1 {
		fmt.Println("  ID tidak ditemukan.")
		return
	}

	fmt.Printf("  Akan dihapus: %s | %s | %s | %s\n",
		data[idx].Judul, data[idx].Kategori, data[idx].Deadline, data[idx].Status)
	konfirm := inputStr("  Yakin hapus? (yes/not): ")
	if konfirm == "yes" || konfirm == "yes" {
		for i := idx; i < n-1; i++ {
			data[i] = data[i+1]
		}
		n--
		fmt.Println("  [OK] Tugas berhasil dihapus!")
	} else {
		fmt.Println("  Dibatalkan.")
	}
}

// tampilStatistik menampilkan ringkasan statistik menggunakan fungsi rekursif
func tampilStatistik() {
	if n == 0 {
		fmt.Println("  Belum ada data tugas.")
		return
	}
	selesai := hitungSelesai(0) // Rekursif
	belum := n - selesai
	fmt.Println()
	garisLurus()
	fmt.Println("  STATISTIK TUGAS ")
	garisLurus()
	fmt.Printf("  Total Tugas   : %d\n", n)
	fmt.Printf("  Selesai       : %d\n", selesai)
	fmt.Printf("  Belum Selesai : %d\n", belum)
	persen := (selesai * 100) / n
	fmt.Printf("  Progress      : %d%%\n", persen)
	garisLurus()
}

// ============================================================
// SUB-MENU
// ============================================================

// menuCari menampilkan sub-menu pencarian tugas
func menuCari() {
	lanjut := true
	for lanjut {
		fmt.Println("\n  [CARI TUGAS]")
		fmt.Println("  1. Cari berdasarkan Kategori (Sequential Search)")
		fmt.Println("  2. Cari berdasarkan Deadline  (Binary Search)")
		fmt.Println("  0. Kembali")
		pilih := inputAngka("  Pilih: ")

		if pilih == 1 {
			kat := inputStr("  Kategori: ")
			cariByKategori(kat)
		} else if pilih == 2 {
			var temp [MAKS]Tugas
			salin(&temp)
			selectionSortDeadline(&temp, n, true)
			dl := inputStr("  Deadline (YYYY-MM-DD): ")
			cariByDeadline(temp, n, dl)
		} else if pilih == 0 {
			lanjut = false
		} else {
			fmt.Println("  Pilihan tidak valid.")
		}
	}
}

// menuUrut menampilkan sub-menu tampil dan pengurutan data
func menuUrut() {
	lanjut := true
	for lanjut {
		fmt.Println("\n  [TAMPIL & URUT]")
		fmt.Println("  1. Tampil semua (tanpa urutan)")
		fmt.Println("  2. Urut Deadline  - Selection Sort (asc/desc)")
		fmt.Println("  3. Urut Status    - Insertion Sort (asc/desc)")
		fmt.Println("  0. Kembali")
		pilih := inputAngka("  Pilih: ")

		if pilih == 1 {
			tampilSemua()
		} else if pilih == 2 {
			arah := inputStr("  Urutan? (asc/desc): ")
			var temp [MAKS]Tugas
			salin(&temp)
			selectionSortDeadline(&temp, n, arah == "asc")
			tampilHeader()
			for i := 0; i < n; i++ {
				tampilTugas(temp[i])
			}
			garisLurus()
		} else if pilih == 3 {
			arah := inputStr("  Urutan? (asc/desc): ")
			var temp [MAKS]Tugas
			salin(&temp)
			insertionSortStatus(&temp, n, arah == "asc")
			tampilHeader()
			for i := 0; i < n; i++ {
				tampilTugas(temp[i])
			}
			garisLurus()
		} else if pilih == 0 {
			lanjut = false
		} else {
			fmt.Println("  Pilihan tidak valid.")
		}
	}
}

// MAIN

func main() {
	// Data awal untuk demo
	data[0] = Tugas{1, "BelajarGo", "Akademik", "2026-06-05", "Belum"}
	data[1] = Tugas{2, "TugasAlpro", "Akademik", "2026-06-06", "Belum"}
	data[2] = Tugas{3, "BeliSembako", "Pribadi", "2026-06-03", "Selesai"}
	data[3] = Tugas{4, "OlahragaPagi", "Kesehatan", "2026-06-02", "Selesai"}
	data[4] = Tugas{5, "ReviewMakalah", "Akademik", "2026-06-10", "Belum"}
	n = 5
	idBerikutnya = 6

	//Binary Search dan Rekrusif
	lanjut := true
	for lanjut {
		fmt.Println()
		header()
		fmt.Println("  1. Tambah Tugas")
		fmt.Println("  2. Ubah Tugas")
		fmt.Println("  3. Hapus Tugas")
		fmt.Println("  4. Cari Tugas")
		fmt.Println("  5. Tampil & Urut")
		fmt.Println("  6. Statistik")
		fmt.Println("  0. Keluar")
		garisLurus()
		pilih := inputAngka("  Pilih: ")
		fmt.Println()

		if pilih == 1 {
			tambah()
		} else if pilih == 2 {
			ubah()
		} else if pilih == 3 {
			hapus()
		} else if pilih == 4 {
			menuCari()
		} else if pilih == 5 {
			menuUrut()
		} else if pilih == 6 {
			tampilStatistik()
		} else if pilih == 0 {
			lanjut = false
		} else {
			fmt.Println("  Pilihan tidak valid.")
		}
	}

	fmt.Println("\n  Sampai jumpa dan teruslah bersemangat, salam IT")
}

// MAKASI PAK SEKIAN DAN TERIMAKASI
