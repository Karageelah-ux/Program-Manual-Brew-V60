# Program-Manual-Brew-V60
# Aplikasi Asisten Seduh Kopi Manual (Metode V60)

Program berbasis konsol (*Command Line Interface* / CLI) yang dibuat menggunakan bahasa pemrograman **Go** (murni menggunakan paket standar `fmt` tanpa *library* eksternal) untuk memenuhi **Tugas Proyek Mata Kuliah Berpikir Komputasional dan Pengenalan Pemrograman (BKPP)**.

Program ini membantu pengguna menghitung takaran air seduh berdasarkan rasio kopi serta mengecek kesesuaian suhu air dengan tingkat sangrai (*roast level*) biji kopi.

---

## Anggota Kelompok
**Program Studi S1 Teknologi Informasi — TA 2026/2027 Semester Ganjil**

| No. | Nama Lengkap | NIM |
| :--- | :--- | :--- |
| 1 | Arkan Adhari Aliyyuddin | 103032600059 |
| 2 | Arya Mandalika | 103032600065 |

---

## Fitur Utama
1. **Kalkulator Rasio Seduh (Menu 1):** Menghitung kebutuhan volume air (ml/gram) dari input berat bubuk kopi dengan pilihan rasio:
   - `1 : 14` (*Strong* / Kuat)
   - `1 : 15` (*Balanced* / Seimbang)
   - `1 : 18` (*Light* / Ringan)
2. **Cek Suhu Air & Profil Roasting (Menu 2):** Mengevaluasi kesesuaian suhu air seduh dengan profil sangrai (*Light Roast*, *Medium Roast*, atau *Dark Roast*) serta memberikan rekomendasi suhu ideal.
3. **Validasi Input (*Error Handling*):** Menolak masukan menu di luar `1–3`, berat kopi `<= 0` gram, serta suhu air di luar rentang wajar seduh (`80.0°C – 98.0°C`) dan meminta pengguna mengisi ulang tanpa membuat program berhenti paksa.

---

## Cara Menjalankan Program
1. Pastikan **Go** sudah terinstal di komputer Anda (`go version`).
2. Unduh atau *clone* repositori ini, lalu buka terminal/CMD di dalam folder proyek.
3. Jalankan perintah berikut *(sesuaikan `main.go` dengan nama file kode Anda)*:
   ```bash
   go run main.go
