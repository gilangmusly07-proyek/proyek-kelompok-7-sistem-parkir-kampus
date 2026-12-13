package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	MAX        = 1000
	fileData   = "data_parkir.json"
	tarifMotor = 2000
	tarifMobil = 5000
)

type Waktu struct {
	Jam   int `json:"jam"`
	Menit int `json:"menit"`
}

type Kendaraan struct {
	Plat          string `json:"plat"`
	Jenis         string `json:"jenis"`
	TanggalMasuk  string `json:"tanggal_masuk"`
	Masuk         Waktu  `json:"masuk"`
	TanggalKeluar string `json:"tanggal_keluar,omitempty"`
	Keluar        Waktu  `json:"keluar,omitempty"`
	DurasiJam     int    `json:"durasi_jam,omitempty"`
	Biaya         int    `json:"biaya,omitempty"`
	SudahKeluar   bool   `json:"sudah_keluar"`
}

type TabKendaraan []Kendaraan

var scanner = bufio.NewScanner(os.Stdin)

func main() {
	data, err := muatData()
	if err != nil {
		fmt.Printf("Data parkir tidak dapat dibaca: %v\n", err)
		fmt.Println("Program berhenti agar data lama tidak tertimpa.")
		return
	}

	for {
		tampilkanMenu()
		pilihan, ok := bacaAngka("Pilih menu (1-6): ")
		if !ok {
			continue
		}

		switch pilihan {
		case 1:
			kendaraanMasuk(&data)
			jedaMenu()
		case 2:
			kendaraanKeluar(&data)
			jedaMenu()
		case 3:
			cariBerdasarkanPlat(data)
			jedaMenu()
		case 4:
			lihatKendaraanParkir(data)
			jedaMenu()
		case 5:
			laporanHarian(data)
			jedaMenu()
		case 6:
			fmt.Println("Program selesai. Data tersimpan di", fileData)
			return
		default:
			fmt.Println("Pilihan tidak valid. Silakan pilih angka 1 sampai 6.")
		}
		fmt.Println()
	}
}

func jedaMenu() {
	bacaTeks("\nTekan Enter untuk kembali ke menu...")
}

func tampilkanMenu() {
	fmt.Println("=========================================")
	fmt.Println("        SISTEM PARKIR KAMPUS (CLI)       ")
	fmt.Println("=========================================")
	fmt.Println("1. Kendaraan Masuk")
	fmt.Println("2. Kendaraan Keluar")
	fmt.Println("3. Cari Kendaraan Berdasarkan Plat")
	fmt.Println("4. Lihat Kendaraan Parkir")
	fmt.Println("5. Laporan Harian")
	fmt.Println("6. Keluar")
	fmt.Println("=========================================")
}

func bacaTeks(prompt string) string {
	fmt.Print(prompt)
	if !scanner.Scan() {
		return ""
	}
	return strings.TrimSpace(scanner.Text())
}

func bacaAngka(prompt string) (int, bool) {
	teks := bacaTeks(prompt)
	angka, err := strconv.Atoi(teks)
	if err != nil {
		fmt.Println("Input harus berupa angka.")
		return 0, false
	}
	return angka, true
}

func bacaWaktu(prompt string) (Waktu, bool) {
	fmt.Println(prompt)
	jam, ok1 := bacaAngka("  Jam (0-23): ")
	menit, ok2 := bacaAngka("  Menit (0-59): ")
	w := Waktu{Jam: jam, Menit: menit}
	if !ok1 || !ok2 || !validasiWaktu(w) {
		fmt.Println("Waktu tidak valid. Jam harus 0-23 dan menit harus 0-59.")
		return Waktu{}, false
	}
	return w, true
}

func validasiWaktu(w Waktu) bool {
	return w.Jam >= 0 && w.Jam <= 23 && w.Menit >= 0 && w.Menit <= 59
}

func keMenit(w Waktu) int { return w.Jam*60 + w.Menit }

func cariParkirAktif(data TabKendaraan, plat string) int {
	for i := range data {
		if data[i].Plat == plat && !data[i].SudahKeluar {
			return i
		}
	}
	return -1
}

// Selisih waktu negatif berarti kendaraan keluar pada hari berikutnya.
func hitungBiaya(jenis string, masuk, keluar Waktu) (int, int) {
	selisihMenit := keMenit(keluar) - keMenit(masuk)
	if selisihMenit < 0 {
		selisihMenit += 24 * 60
	}
	durasiJam := (selisihMenit + 59) / 60
	if durasiJam < 1 {
		durasiJam = 1
	}
	tarif := tarifMobil
	if jenis == "motor" {
		tarif = tarifMotor
	}
	return durasiJam, durasiJam * tarif
}

func kendaraanMasuk(data *TabKendaraan) {
	if len(*data) >= MAX {
		fmt.Printf("Kapasitas data (%d kendaraan) sudah penuh.\n", MAX)
		return
	}
	plat := strings.ToUpper(strings.ReplaceAll(bacaTeks("Masukkan plat nomor (tanpa spasi): "), " ", ""))
	if plat == "" {
		fmt.Println("Plat nomor tidak boleh kosong.")
		return
	}
	if cariParkirAktif(*data, plat) != -1 {
		fmt.Printf("Kendaraan %s masih tercatat sedang parkir.\n", plat)
		return
	}
	jenis := strings.ToLower(bacaTeks("Masukkan jenis kendaraan (motor/mobil): "))
	if jenis != "motor" && jenis != "mobil" {
		fmt.Println("Jenis tidak valid. Masukkan motor atau mobil.")
		return
	}
	masuk, ok := bacaWaktu("Masukkan waktu masuk")
	if !ok {
		return
	}
	sekarang := time.Now().Format("2006-01-02")
	*data = append(*data, Kendaraan{Plat: plat, Jenis: jenis, TanggalMasuk: sekarang, Masuk: masuk})
	if err := simpanData(*data); err != nil {
		*data = (*data)[:len(*data)-1]
		fmt.Printf("Gagal menyimpan data: %v\n", err)
		return
	}
	fmt.Printf("Kendaraan %s (%s) tercatat masuk %s pukul %02d:%02d.\n", plat, jenis, sekarang, masuk.Jam, masuk.Menit)
}

func kendaraanKeluar(data *TabKendaraan) {
	plat := strings.ToUpper(strings.ReplaceAll(bacaTeks("Masukkan plat nomor kendaraan keluar: "), " ", ""))
	idx := cariParkirAktif(*data, plat)
	if idx == -1 {
		fmt.Printf("Kendaraan %s tidak ditemukan di area parkir aktif.\n", plat)
		return
	}
	keluar, ok := bacaWaktu("Masukkan waktu keluar")
	if !ok {
		return
	}
	// Untuk input jam saja, waktu yang lebih kecil berarti keluar setelah tengah malam.
	durasi, biaya := hitungBiaya((*data)[idx].Jenis, (*data)[idx].Masuk, keluar)
	tanggalKeluar := (*data)[idx].TanggalMasuk
	if keMenit(keluar) < keMenit((*data)[idx].Masuk) {
		tgl, err := time.Parse("2006-01-02", tanggalKeluar)
		if err == nil {
			tanggalKeluar = tgl.AddDate(0, 0, 1).Format("2006-01-02")
		}
	}
	sebelum := (*data)[idx]
	(*data)[idx].Keluar = keluar
	(*data)[idx].TanggalKeluar = tanggalKeluar
	(*data)[idx].DurasiJam = durasi
	(*data)[idx].Biaya = biaya
	(*data)[idx].SudahKeluar = true
	if err := simpanData(*data); err != nil {
		(*data)[idx] = sebelum
		fmt.Printf("Gagal menyimpan transaksi keluar: %v\n", err)
		return
	}
	fmt.Println("----------- STRUK PARKIR -----------")
	fmt.Printf("Plat Nomor  : %s\nJenis       : %s\n", (*data)[idx].Plat, (*data)[idx].Jenis)
	fmt.Printf("Masuk       : %s %02d:%02d\n", (*data)[idx].TanggalMasuk, (*data)[idx].Masuk.Jam, (*data)[idx].Masuk.Menit)
	fmt.Printf("Keluar      : %s %02d:%02d\n", tanggalKeluar, keluar.Jam, keluar.Menit)
	fmt.Printf("Durasi      : %d jam\nTotal Biaya : Rp%d\n", durasi, biaya)
	fmt.Println("------------------------------------")
}

func cariBerdasarkanPlat(data TabKendaraan) {
	plat := strings.ToUpper(strings.ReplaceAll(bacaTeks("Masukkan plat nomor yang dicari: "), " ", ""))
	ditemukan := false
	for _, k := range data {
		if k.Plat != plat {
			continue
		}
		ditemukan = true
		fmt.Printf("Plat: %s | Jenis: %s | Masuk: %s %02d:%02d", k.Plat, k.Jenis, k.TanggalMasuk, k.Masuk.Jam, k.Masuk.Menit)
		if k.SudahKeluar {
			fmt.Printf(" | Keluar: %s %02d:%02d | Durasi: %d jam | Biaya: Rp%d | Status: Sudah Keluar\n", k.TanggalKeluar, k.Keluar.Jam, k.Keluar.Menit, k.DurasiJam, k.Biaya)
		} else {
			fmt.Println(" | Status: Sedang Parkir")
		}
	}
	if !ditemukan {
		fmt.Printf("Data kendaraan dengan plat %s tidak ditemukan.\n", plat)
	}
}

func lihatKendaraanParkir(data TabKendaraan) {
	fmt.Println("\nDaftar Kendaraan yang Sedang Parkir:")
	fmt.Printf("%-4s %-12s %-8s %-12s %-10s\n", "No", "Plat", "Jenis", "Tgl Masuk", "Jam Masuk")
	fmt.Println("----------------------------------------------------")
	count := 0
	for _, k := range data {
		if !k.SudahKeluar {
			count++
			fmt.Printf("%-4d %-12s %-8s %-12s %02d:%02d\n", count, k.Plat, k.Jenis, k.TanggalMasuk, k.Masuk.Jam, k.Masuk.Menit)
		}
	}
	if count == 0 {
		fmt.Println("Tidak ada kendaraan yang sedang parkir saat ini.")
	}
}

func laporanHarian(data TabKendaraan) {
	hariIni := time.Now().Format("2006-01-02")
	var masukHariIni, keluarHariIni, sedangParkir, totalPendapatan int
	for _, k := range data {
		if k.TanggalMasuk == hariIni {
			masukHariIni++
		}
		if k.SudahKeluar && k.TanggalKeluar == hariIni {
			keluarHariIni++
			totalPendapatan += k.Biaya
		}
		if !k.SudahKeluar {
			sedangParkir++
		}
	}
	rataRata := 0.0
	if keluarHariIni > 0 {
		rataRata = float64(totalPendapatan) / float64(keluarHariIni)
	}
	fmt.Printf("\n========== LAPORAN HARIAN %s ==========\n", hariIni)
	fmt.Printf("Kendaraan masuk hari ini : %d\n", masukHariIni)
	fmt.Printf("Kendaraan keluar hari ini: %d\n", keluarHariIni)
	fmt.Printf("Sedang parkir            : %d\n", sedangParkir)
	fmt.Printf("Total pendapatan hari ini: Rp%d\n", totalPendapatan)
	fmt.Printf("Rata-rata per transaksi  : Rp%.2f\n", rataRata)
	fmt.Println("========================================")
}

func muatData() (TabKendaraan, error) {
	isi, err := os.ReadFile(fileData)
	if os.IsNotExist(err) {
		return TabKendaraan{}, nil
	}
	if err != nil {
		return nil, err
	}
	var data TabKendaraan
	if err := json.Unmarshal(isi, &data); err != nil {
		return nil, err
	}
	if data == nil {
		data = TabKendaraan{}
	}
	return data, nil
}

func simpanData(data TabKendaraan) error {
	isi, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(fileData, isi, 0600)
}