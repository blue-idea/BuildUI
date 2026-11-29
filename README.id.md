# LiorUI

> **Kode membangun segalanya.** LiorUI adalah ruang kerja desktop lokal-pertama untuk mengubah ide, referensi, dan percakapan interaktif menjadi prototipe proyek yang berfungsi.

[English](README.md) · [中文](README.zh-CN.md) · [Español](README.es.md) · [Português](README.pt-BR.md) · [Français](README.fr.md) · [日本語](README.ja.md) · [Deutsch](README.de.md) · [한국어](README.ko.md) · [العربية](README.ar.md) · [Bahasa Indonesia](README.id.md)

## Instalasi

### macOS — Homebrew (direkomendasikan)

LiorUI didistribusikan sebagai Homebrew Cask. Instal atau perbarui melalui Terminal:

```bash
brew update
brew install --cask blue-idea/tap/liorui
```

Memperbarui instalasi yang sudah ada:

```bash
brew update
brew upgrade --cask liorui
```

Menghapus instalasi:

```bash
brew uninstall --cask liorui
```

Jika Homebrew belum terinstal, ikuti [panduan resmi instalasi Homebrew](https://brew.sh/), lalu jalankan perintah di atas.

### macOS — Unduhan Rilis

Unduh [`LiorUI.dmg`](https://github.com/blue-idea/lior-ui/releases) terbaru dan seret `LiorUI.app` ke dalam folder `/Applications`. Jika macOS memblokir pembukaan pertama kali karena karantina unduhan, jalankan:

```bash
xattr -dr com.apple.quarantine /Applications/LiorUI.app
```

Atau gunakan skrip instalasi yang disediakan repositori:

```bash
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/blue-idea/lior-ui/main/scripts/install-mac.sh)"
```

### Platform Lain & Kompilasi Sumber

Gunakan paket rilis platform jika tersedia, atau kompilasi secara lokal dengan mengikuti panduan [Membangun dari Sumber](#membangun-dari-sumber).

## Mengapa LiorUI

LiorUI dirancang untuk bagian pembuatan perangkat lunak yang paling membutuhkan umpan balik visual secara cepat: mendeskripsikan ide, menentukan arah produk, membuat prototipe yang berfungsi, dan terus menyempurnakannya melalui kode serta pratinjau langsung. LiorUI berada di ranah yang sama dengan Google Stitch, Bolt.new, dan v0, tetapi tetap menjaga ruang kerja dan data proyek sepenuhnya di mesin lokal Anda.

LiorUI **bukan pengganti Claude Code, Cursor, atau agen pengodean lainnya**. Ini adalah lapisan pembuatan prototipe pelengkap bagi tim dan individu yang menginginkan proyek lokal, pratinjau langsung, dan jalur singkat dari niat visual ke kode yang dapat diedit.

![Halaman Beranda LiorUI: Pemilihan Platform, Preset Gaya, dan Model](assets/readme/main.png)

*Mulai prototipe Web, Desktop, atau App dari satu ruang kerja terfokus dengan masukan prompt, preset gaya, dan pilihan model.*

## Tangkapan Layar & Tur Fitur

### 1. Cetak Biru Sebelum Kode & Pratinjau Interaktif (Blueprint before Code)

Sebelum menulis kode apa pun, LiorUI memperjelas fitur inti, tata letak, dan arah visual melalui serangkaian pertanyaan terstruktur, lalu menghasilkan cetak biru desain yang komprehensif. Setelah Anda menyetujui cetak biru, implementasi dimulai di lingkungan sandbox lokal dengan pratinjau Web dan inspeksi kode secara berdampingan.

![Ruang Kerja Interaktif LiorUI](assets/readme/build.png)

*Klarifikasi persyaratan dan persetujuan cetak biru di panel kiri, dengan pratinjau Web dan kode yang sinkron di panel kanan.*

### 2. Mode Pengeditan Lokal & Inspektor Elemen (Local Edit Mode)

Tidak perlu membuat ulang seluruh halaman untuk perubahan kecil. Aktifkan **Local Edit** pada pratinjau langsung dan klik elemen mana pun untuk masuk ke mode inspektor. LiorUI secara akurat menentukan jalur file komponen dan rentang baris kode (misal `src/app/page.tsx Lines 86-121`), menyediakan tombol gaya cepat dan instruksi AI terarah.

![Mode Pengeditan Lokal dan Inspektor LiorUI](assets/readme/edit.png)

*Menentukan rentang baris kode sumber elemen secara presisi untuk menyesuaikan warna, spasi, teks, atau meminta perubahan terarah dengan bahasa alami.*

### 3. Pusat Desain & Ekstraksi Gaya (Design & Style Center)

#### Templat Sistem Desain Tingkat Industri
Pilih dari berbagai preset sistem desain yang telah teruji (seperti Midnight Slate, Linear, Stripe, Supabase, Vercel, Airbnb, Notion, dll.), dikelompokkan berdasarkan Web, Mobile App, dan Desktop dengan penerapan sekali klik.

![Templat Gaya Desain LiorUI](assets/readme/style.png)

*Jelajahi dan terapkan templat sistem desain terkurasi untuk platform Web, Seluler, dan Desktop.*

#### Ekstraktor Referensi Gaya (Reference Extractor)
Masukkan kata kunci merek populer (seperti Linear, Stripe, Apple, Raycast) atau unggah tangkapan layar referensi desain untuk mengekstrak palet warna, tipografi, radius, dan prompt gaya yang dapat digunakan kembali secara otomatis.

![Ekstraktor Referensi Gaya LiorUI](assets/readme/style2.png)

*Ekstrak token desain dan prompt gaya secara otomatis dari kata kunci merek atau gambar referensi.*

### 4. Katalog Komponen & Ekosistem MCP

Hubungkan alat yang dapat digunakan kembali dan registri komponen eksternal melalui Pusat Komponen (didukung oleh protokol MCP), termasuk Google Stitch, Mobbin, Awwwards, Expo, shadcn/ui, Playwright, Magic UI, Remotion, Figma, dan Lucide Icons.

![Katalog Komponen dan Alat LiorUI](assets/readme/plugin.png)

*Hubungkan alat MCP, sistem desain, dan katalog komponen eksternal langsung dari pusat komponen.*

### 5. Mesin Waktu Versi & Snapshot Aman (Version Time Machine)

Setiap pembaruan AI secara otomatis membuat titik pemeriksaan Git lokal. Gunakan panel Mesin Waktu untuk meninjau riwayat perubahan, membandingkan perbedaan kode (Diff), dan kembali ke snapshot sebelumnya secara aman kapan saja.

![Mesin Waktu Versi LiorUI](assets/readme/version.png)

*Titik pemeriksaan versi otomatis dengan inspeksi perbedaan visual dan pemulihan instan.*

### 6. Pengaturan Model & Preferensi Bahasa (Models & Preferences)

#### Konfigurasi Penyedia LLM Fleksibel
Mendukung OpenAI, DeepSeek, Ollama lokal, serta gateway apa pun yang kompatibel dengan OpenAI. Setiap penyedia mendukung Base URL, API Key, dan nama model mandiri dengan uji koneksi sebelum disimpan.

![Pengaturan Penyedia Model LiorUI](assets/readme/llm.png)

*Konfigurasikan titik akhir yang kompatibel dengan OpenAI, Ollama lokal, dan lakukan uji koneksi.*

#### Preferensi Antarmuka Multibahasa
Beralih antarmuka pengguna antara Bahasa Indonesia, Inggris, Mandarin, Spanyol, Prancis, dan bahasa lainnya secara mulus.

![Pengaturan Bahasa LiorUI](assets/readme/language.png)

*Pengaturan lokalisasi antarmuka untuk alur kerja global.*

### 7. Contoh Prototipe Nyata (Prototype Showcase)

Prototipe interaktif fidelitas tinggi yang dihasilkan dari prompt bahasa alami, menampilkan tata letak responsif, tipografi rapi, dan komponen dinamis:

![Prototipe yang Dihasilkan LiorUI](assets/readme/project1.png)

*Contoh prototipe fidelitas tinggi: platform perawatan dan adopsi hewan peliharaan PawHeart.*

<details>
<summary><b>Buka untuk melihat tangkapan layar halaman lengkap</b></summary>

![Prototipe Halaman Penuh](assets/readme/project.png)

</details>

## Kemampuan Inti

| Kemampuan | Fungsi |
| --- | --- |
| **Alur Kerja Lokal-Pertama** | Menyimpan file proyek, data SQLite, riwayat percakapan, pratinjau, dan snapshot secara lokal. Lalu lintas model jarak jauh hanya dikirim ke penyedia yang Anda pilih. |
| **Lokalisasi** | Menyediakan antarmuka dan instruksi multibahasa; dokumentasi tersedia dalam 10 bahasa. |
| **Model & Penyedia Kustom** | Menghubungkan OpenAI, DeepSeek, Ollama lokal, atau endpoint apa pun yang kompatibel dengan protokol OpenAI. |
| **Cetak Biru Sebelum Kode** | Menjelaskan fitur, tata letak, dan arah visual sebelum pembuatan kode, lalu menunggu persetujuan cetak biru Anda. |
| **Sandbox & Isolasi Lokal** | Menjalankan proyek di lingkungan sandbox lokal dan memvalidasi build produksi di dalam Git Worktree sementara yang terisolasi. |
| **Perbaikan Kode Otomatis** | Menjalankan diagnostik TypeScript serta pemeriksaan build, lalu memasukkan masalah kembali ke loop perbaikan mandiri. |
| **Pengeditan Parsial Lokal** | Memungkinkan pemilihan elemen pada pratinjau langsung untuk memeriksa kode komponen dan melakukan perubahan terarah. |
| **Percakapan Multi-Putaran** | Melanjutkan pengembangan melalui instruksi inkremental dan jawaban klarifikasi sambil menjaga konteks proyek tetap utuh. |
| **Ekstraksi Gaya & Preset** | Mengekstrak token desain dari merek atau tangkapan layar untuk disimpan sebagai preset gaya yang dapat digunakan kembali. |
| **Proyek Berbasis Komponen** | Dibangun di atas komponen UI modern dan dapat diperluas dengan mudah melalui pusat komponen dan alat MCP. |
| **Pratinjau Langsung & Snapshot** | Pratinjau langsung untuk Web, Desktop, dan App dengan tangkapan sampul, peninjauan kode, ekspor ZIP, dan rollback snapshot. |

## Alur Kerja

1. **Deskripsikan Produk.** Pilih Web, Desktop, atau App dan deskripsikan ide Anda dalam bahasa alami.
2. **Perjelas Maksud.** Jawab pertanyaan opsional seputar fitur, tata letak, dan suasana visual.
3. **Setujui Cetak Biru.** Tinjau arah desain yang dihasilkan sebelum implementasi dimulai.
4. **Bangun di Sandbox Lokal.** LiorUI menulis proyek, memasang dependensi yang diperlukan, memulai pratinjau, dan memverifikasi kode.
5. **Sempurnakan Lewat Percakapan.** Minta halaman baru, interaksi berbeda, atau modifikasi elemen tertentu.
6. **Ekstrak & Gunakan Kembali Gaya.** Simpan bahasa desain sebagai preset dan terapkan pada proyek berikutnya.
7. **Tinjau & Ekspor.** Periksa pratinjau dan kode sumber, tangkap sampul, kelola snapshot, atau ekspor proyek sebagai ZIP.

## Membangun dari Sumber

### Prasyarat

- Go `1.26+`
- Node.js `20+`
- pnpm `9+`
- Wails CLI `2.13+`
- Git `2.30+`

Instal Wails CLI dan periksa lingkungan:

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.13.0
wails doctor
```

Klon repositori dan pasang dependensi frontend:

```bash
git clone https://github.com/blue-idea/lior-ui.git
cd lior-ui/frontend
pnpm install
cd ..
```

Jalankan aplikasi pengembangan desktop dengan live reload:

```bash
wails dev
```

Bangun paket produksi:

```bash
wails build
```

## Pemeriksaan Kualitas

Jalankan pemeriksaan yang sesuai dengan cakupan perubahan Anda:

```bash
# Pengujian backend Go
go test -v -race -cover ./...

# Pengujian kontrak README dan skrip rilis
pnpm test:readme
pnpm test:scripts

# Pengujian frontend, lint, typecheck, dan build
pnpm --prefix frontend test
pnpm --prefix frontend run lint
pnpm --prefix frontend exec tsc -p tsconfig.json --noEmit
pnpm --prefix frontend run build
```

## Bahasa Dokumentasi

Dokumentasi default tersedia dalam bahasa Inggris. Gunakan tautan bahasa di bagian atas untuk beralih:

- [English](README.md)
- [中文](README.zh-CN.md)
- [Español](README.es.md)
- [Português](README.pt-BR.md)
- [Français](README.fr.md)
- [日本語](README.ja.md)
- [Deutsch](README.de.md)
- [한국어](README.ko.md)
- [العربية](README.ar.md)
- [Bahasa Indonesia](README.id.md)

## Lisensi

Lihat repositori untuk lisensi terkini dan ketentuan kontribusi.
