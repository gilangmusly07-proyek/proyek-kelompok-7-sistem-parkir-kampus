SISTEM MANAJEMEN PARKIR KAMPUS
1. Deskripsi Proyek
Sistem Manajemen Parkir Kampus merupakan program berbasis Command Line Interface (CLI) yang dikembangkan menggunakan bahasa pemrograman Go (Golang). Program ini dirancang untuk membantu proses pengelolaan kendaraan di lingkungan kampus, mulai dari pencatatan kendaraan masuk, kendaraan keluar, pencarian kendaraan, hingga pembuatan laporan harian.
Sistem ini menggunakan file JSON sebagai media penyimpanan data sehingga informasi kendaraan tetap tersimpan dan dapat digunakan kembali ketika program dijalankan.
Proyek ini dikembangkan sebagai bentuk penerapan ilmu pemrograman dalam membangun sistem pengelolaan parkir kampus yang lebih terstruktur dan terorganisasi.
2. Tujuan Proyek
1. Mempermudah proses pencatatan kendaraan yang masuk dan keluar dari area parkir kampus.
2. Membantu pengelolaan data kendaraan yang sedang parkir.
3. Mempermudah pencarian kendaraan berdasarkan nomor plat.
4. Menghitung durasi dan biaya parkir kendaraan secara otomatis.
5. Menyediakan laporan harian mengenai aktivitas parkir dan pendapatan.
3. Fitur Utama
Sistem ini memiliki enam pilihan menu utama:
* Kendaraan Masuk: Mencatat nomor plat, jenis kendaraan, tanggal, dan waktu masuk.
* Kendaraan Keluar: Mencatat waktu keluar, menghitung durasi parkir, menghitung biaya, dan menampilkan struk parkir.
* Cari Kendaraan Berdasarkan Plat: Mencari riwayat kendaraan berdasarkan nomor plat, termasuk status parkir dan informasi transaksi.
* Lihat Kendaraan Parkir: Menampilkan daftar kendaraan yang masih berada di area parkir.
* Laporan Harian: Menampilkan jumlah kendaraan masuk, kendaraan keluar, kendaraan yang masih parkir, total pendapatan, dan rata-rata biaya transaksi.
* Keluar: Mengakhiri program.
4. Ketentuan Tarif Parkir
Sistem menerapkan tarif parkir berdasarkan jenis kendaraan:
Jenis Kendaraan	Tarif per Jam
Motor	Rp2.000
Mobil	Rp5.000
Ketentuan perhitungan biaya:
* Durasi parkir dihitung berdasarkan selisih waktu masuk dan keluar.
* Perhitungan durasi dibulatkan ke atas setiap jam.
* Durasi parkir minimum dihitung satu jam.
* Sistem menangani kendaraan yang keluar setelah melewati tengah malam dengan perhitungan pergantian tanggal.
5. Teknologi yang Digunakan
* Bahasa Pemrograman: Go (Golang).
* Penyimpanan Data: JSON.
* Antarmuka: Command Line Interface (CLI).
* Version Control: Git dan GitHub.
6. Struktur File Proyek
Sistem Management Parkir Kampus/
│
├── index.go
├── data_parkir.json
│
├── Program Utama.txt
├── Kendaraan Masuk.txt
├── Kendaraan Keluar.txt
├── Cari Kendaraan Berdasarkan Plat.txt
├── Lihat Kendaraan Parkir.txt
└── Laporan Harian.txt
Keterangan:
* index.go: Implementasi program utama sistem parkir menggunakan Go.
* data_parkir.json: File penyimpanan data kendaraan dan transaksi parkir.
* File .txt: Dokumentasi algoritma atau pseudocode dari setiap bagian program.
7. Persyaratan Sistem
Untuk menjalankan program, diperlukan:
1. Komputer atau laptop.
2. Go (Golang) yang sudah terinstal.
3. File proyek sistem parkir kampus.
8. Cara Menjalankan Program
Langkah 1. Pastikan Go sudah terinstal pada komputer.
Langkah 2. Buka terminal atau Command Prompt pada folder proyek.
Langkah 3. Jalankan perintah berikut:
go run index.go
Langkah 4. Setelah program berjalan, menu utama sistem parkir akan ditampilkan pada terminal.
Langkah 5. Pilih menu sesuai kebutuhan dengan memasukkan angka 1 sampai 6.
Catatan: Pastikan file data_parkir.json berada dalam folder kerja yang sama dengan program. Jika belum tersedia, sistem akan memulai dengan data kosong.
9. Batasan Sistem
* Sistem dijalankan melalui terminal atau Command Line Interface (CLI).
* Jenis kendaraan yang didukung adalah motor dan mobil.
* Kapasitas penyimpanan dibatasi hingga 1.000 catatan kendaraan.
* Input waktu kendaraan masuk dan keluar dilakukan secara manual.
* Laporan harian menggunakan tanggal berdasarkan sistem komputer.
10. Pengembangan Proyek
Proyek Sistem Manajemen Parkir Kampus dikembangkan secara berkelompok sebagai bentuk penerapan ilmu pemrograman dalam membangun solusi pengelolaan parkir di lingkungan kampus.
11. Repository GitHub
Repository proyek dapat diakses melalui tautan berikut:
https://github.com/gilangmusy07/proyek-kelompok-7-sistem-parkir-kampus
 
⸻
 
Proyek Kelompok 7 – Sistem Manajemen Parkir Kampus
