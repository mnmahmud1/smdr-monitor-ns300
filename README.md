# SMDR Monitor untuk Panasonic KX-NS300

![Tampilan SMDR Monitor](gambar/thumbnail.png)

Aplikasi Windows pengganti HyperTerminal untuk mengambil log panggilan (SMDR) dari PABX Panasonic KX-NS300. Aplikasi menyambung ulang sendiri saat koneksi putus, menyimpan setiap log ke file, dan menampilkannya di browser.

> Semua gambar di halaman ini memakai data simulasi, bukan log panggilan asli.

## Pengaturan bawaan

| Isian | Nilai | Keterangan |
|---|---|---|
| Alamat IP PABX | *kosong* | Tidak ada nilai bawaan. Isi dengan IP yang dipakai di HyperTerminal, contoh `192.168.1.10` |
| Port | `2300` | Sudah terisi di aplikasi |
| User SMDR | `SMDR` | Sudah terisi di aplikasi |
| Password SMDR | `PCCSMDR` | Bawaan pabrik Panasonic. **Tidak** terisi otomatis, ketik sendiri. Jika sudah pernah diganti, pakai password yang baru |
| Halaman aplikasi | `http://127.0.0.1:8730` | Hanya bisa dibuka dari PC ini, tanpa login |

Port dan password SMDR bisa dilihat di Web Maintenance Console PABX: menu **11. Maintenance > 1. Main**, tab **SMDR Options**. Sebaiknya password bawaan pabrik diganti.

## Cara penggunaan

### Pertama kali

1. Tutup HyperTerminal. PABX biasanya hanya menerima satu koneksi SMDR.
2. Klik dua kali `smdr-monitor.exe`. Jika muncul peringatan SmartScreen, itu karena aplikasi belum bertanda tangan digital. Klik **More info > Run anyway**.
3. Browser membuka halaman **Pengaturan**. Isi IP, port, user, dan password.
4. Klik **Simpan dan hubungkan**. Status di kiri atas berubah menjadi **Terhubung**.

Pengaturan cukup diisi sekali. Aplikasi ini dibuka lewat file exe, bukan lewat Apache/XAMPP.

### Sehari-hari

- Menutup tab browser **tidak** menghentikan perekaman. Klik `smdr-monitor.exe` lagi untuk membuka halamannya.
- Untuk benar-benar berhenti, buka **Pengaturan > Tutup aplikasi**.
- PC harus tetap menyala dan tidak sleep. Selama koneksi putus, data hanya bisa terkejar jika PABX masih menyimpannya.

### Jalan otomatis saat login Windows

1. Tekan `Win + R`, ketik `shell:startup`, lalu tekan Enter.
2. Buat shortcut `smdr-monitor.exe` di folder itu.
3. Buka **Properties** shortcut, lalu tambahkan ` -background` di akhir isian **Target** agar browser tidak ikut terbuka.

### Pindah dari folder aplikasi yang lama

1. Klik **Tutup aplikasi** di aplikasi lama.
2. Salin folder `data` lama ke samping `smdr-monitor.exe` yang baru.
3. Buka `smdr-monitor.exe` yang baru. Jika PC atau akun Windows-nya berbeda, isi ulang password SMDR.

## Fitur

Klik gambar untuk memperbesar.

| | |
|---|---|
| [<img src="gambar/01-dasbor.png" width="420" alt="Dasbor">](gambar/01-dasbor.png)<br>**Dasbor** | [<img src="gambar/02-log-terstruktur.png" width="420" alt="Log terstruktur">](gambar/02-log-terstruktur.png)<br>**Log Panggilan, terstruktur** |
| [<img src="gambar/03-log-teks-asli.png" width="420" alt="Log teks asli">](gambar/03-log-teks-asli.png)<br>**Log Panggilan, teks asli** | [<img src="gambar/04-kondisi-pabx.png" width="420" alt="Kondisi PABX">](gambar/04-kondisi-pabx.png)<br>**Kondisi PABX** |
| [<img src="gambar/05-riwayat-koneksi.png" width="420" alt="Riwayat koneksi">](gambar/05-riwayat-koneksi.png)<br>**Riwayat Koneksi** | [<img src="gambar/06-pengaturan.png" width="420" alt="Pengaturan">](gambar/06-pengaturan.png)<br>**Pengaturan** |
| [<img src="gambar/07-mode-gelap.png" width="420" alt="Mode gelap">](gambar/07-mode-gelap.png)<br>**Mode gelap, menu dikecilkan** | |

### Koneksi

- **Sambung ulang otomatis:** terus mencoba tanpa batas, dengan jeda 2 sampai 30 detik. Jika login ditolak, jedanya 60 detik.
- **Deteksi koneksi mati diam-diam:** jalur ke PABX diperiksa berkala, sehingga putusnya jaringan ketahuan dalam sekitar 30 detik.
- **Status koneksi:** terlihat di semua halaman.
- **Sambung ulang bila tidak ada data:** pilihan tambahan di Pengaturan, untuk kasus status terhubung tetapi data berhenti masuk.

### Dasbor

- Jumlah panggilan total, masuk, keluar, dan tak terjawab. Klik kartunya untuk melihat daftarnya.
- Grafik panggilan per jam, hari, atau bulan, yang bisa diganti menjadi tabel.
- Ekstensi tersibuk, panggilan terbaru, dan rekap per ekstensi.
- Rentang tanggal: hari ini, kemarin, 7 hari, 30 hari, 1 tahun, atau pilih sendiri.

### Log Panggilan

- **Terstruktur:** waktu, arah, ekstensi, CO, nomor, dering, durasi, dan status dalam kolom.
- **Teks asli:** baris seperti di HyperTerminal.
- **Menunggu log baru:** animasi titik di tempat baris baru akan muncul.
- **Pencarian, filter, pengurutan, dan halaman.** Filter mencakup arah, status, kategori nomor keluar, dan ekstensi.
- **Klik baris** untuk melihat detail dan panggilan lain dengan nomor yang sama.
- **Salin teks asli:** menyalin semua hasil filter, atau hanya baris yang dicentang.
- **Ekspor:** CSV dengan kolom seperti smdr-pabx, teks asli, atau salin untuk Excel.

Pintasan: tekan `/` untuk langsung ke kolom pencarian.

### Kondisi PABX

- Membaca alarm yang dikirim PABX lewat SMDR, misalnya `MN ALM #510 00 10000 SMDR disconnect`.
- Menampilkan kemungkinan penyebab dan solusi dalam bahasa Indonesia, dari 200 kode di *List of Errors and Solutions* Panasonic.
- Alarm dianggap pulih jika PABX mengirim kode pulihnya, misalnya 307 lalu 393. Alarm lain berstatus **Perlu dicek** sampai ditandai ditangani.
- Notifikasi Windows bisa diaktifkan, dan muncul selama halaman aplikasi terbuka di browser.

Batasannya: aplikasi hanya tahu alarm yang dikirim PABX. **Tidak ada alarm** bukan jaminan semua perangkat sehat. Menandai ditangani juga tidak mematikan lampu ALARM di PABX.

### Riwayat Koneksi

Kapan PABX tersambung, terputus, gagal menyambung, atau menolak login, beserta penyebabnya.

### Tampilan

- Menu kiri bisa dikecilkan.
- Mode terang, gelap, atau mengikuti Windows.
- Menyesuaikan ukuran layar desktop, tablet, dan HP. Saat ini halaman tetap hanya bisa dibuka dari PC tempat aplikasi berjalan.

## Isi folder

```
smdr-monitor-ns300/
├── smdr-monitor.exe        Aplikasi
├── README.md               Panduan ini
├── LICENSE                 Lisensi MIT
├── .htaccess               Memblokir akses folder lewat Apache
├── gambar/                 Gambar untuk README
├── data/                   Dibuat otomatis saat aplikasi pertama dibuka
│   ├── log/                Log, satu file per tanggal: SMDR-2026-12-30.txt
│   ├── log-darurat/        Log sementara jika folder log tidak bisa diakses
│   ├── riwayat-koneksi.txt
│   ├── alarm-ditangani.json
│   └── config.json         Pengaturan (password terenkripsi)
└── source/                 Kode sumber
    ├── main.go             Halaman lokal dan API
    ├── client.go           Koneksi, login, dan sambung ulang ke PABX
    ├── parse.go            Memecah baris SMDR menjadi kolom
    ├── store.go            Penyimpanan log dan pengaturan
    ├── alarm.go            Status alarm PABX
    ├── os_windows.go       Enkripsi password dan fungsi khusus Windows
    ├── os_other.go         Pengganti untuk pengujian di luar Windows
    ├── smdr_test.go        Pengujian otomatis
    ├── build.bat           Membuat ulang exe
    └── web/                Tampilan (HTML, CSS, JavaScript, kamus alarm)
```

Folder log bisa dipindah lewat **Pengaturan > Pindah folder**.

## Mengubah kode dan membuat ulang exe

1. Pasang [Go](https://go.dev/dl/) versi 1.24 atau lebih baru.
2. Ubah file di folder `source`. Tampilan ada di `source/web`.
3. Klik **Tutup aplikasi** jika sedang berjalan.
4. Jalankan `source/build.bat`. File `smdr-monitor.exe` di folder utama akan diperbarui.

Tidak ada pustaka tambahan yang perlu diunduh.

## Keamanan

- Folder ini berada di `htdocs`, jadi tanpa `.htaccess` isinya bisa dibuka orang lain lewat Apache. Jangan hapus file itu. Untuk memastikan, buka `http://localhost/smdr-monitor-ns300/`. Hasilnya harus **403 Forbidden** atau **Access forbidden**.
- Log bisa memuat tombol yang ditekan setelah tersambung ke call center, termasuk PIN atau nomor kartu. Batasi siapa yang bisa membuka folder log.
- Password SMDR dienkripsi dengan DPAPI dan hanya bisa dibuka oleh akun Windows yang menyimpannya.

## Jika ada masalah

| Gejala | Yang dicek |
|---|---|
| Login ditolak | User dan password SMDR. Cocokkan dengan Web Maintenance Console |
| Port ditolak | Nomor port, dan pastikan HyperTerminal atau program SMDR lain sudah ditutup |
| PABX tidak menjawab | Alamat IP, kabel jaringan, dan apakah PABX bisa di-ping |
| Terhubung tetapi tidak ada data | Coba lakukan satu panggilan. Jika tetap kosong, periksa setelan SMDR di PABX |
| Kolom tanggal salah | Format tanggal SMDR di PABX harus hari/bulan/tahun, contoh `30/12/26` |
| Folder log tidak bisa ditulisi | Drive atau server folder log. Log baru ditahan di `data/log-darurat` dan digabungkan otomatis |

## Lisensi

Kode aplikasi ini memakai lisensi [MIT](LICENSE). Font Inter memakai lisensi tersendiri, lihat [LISENSI-Inter.txt](source/web/LISENSI-Inter.txt).
