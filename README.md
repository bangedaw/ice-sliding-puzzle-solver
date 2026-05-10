# Tucil3_13524036 — Ice Sliding Puzzle Solver

Tugas Kecil 3 IF2211 Strategi Algoritma  
Semester II 2025/2026 — Institut Teknologi Bandung

---

## Deskripsi

Program ini menyelesaikan permasalahan **Ice Sliding Puzzle**: sebuah
permainan logika di mana aktor bergerak di atas permukaan es yang licin
dan tidak dapat berhenti kecuali menabrak dinding. Aktor harus mencapai
titik tujuan sambil mengumpulkan seluruh _checkpoint_ dalam urutan yang
benar.

Program mengimplementasikan empat algoritma _pathfinding_ untuk menemukan
solusi berbiaya minimum:

| Algoritma | Keterangan |
|-----------|------------|
| UCS | Uniform Cost Search |
| GBFS | Greedy Best-First Search |
| A\* | A-Star Search |
| IDA\* | Iterative Deepening A\* _(bonus)_ |

Tersedia tiga fungsi heuristik untuk algoritma terinformasi:

| Heuristik | Keterangan |
|-----------|------------|
| H1 | Manhattan Distance ke target berikutnya |
| H2 | Checkpoint Chain (heuristik utama) |
| H3 | Euclidean Distance ke target berikutnya |

---

## Struktur Repository

```
Tucil3_13524036/
|-- bin/          <- executable hasil build
|-- doc/          <- laporan tugas (PDF)
|-- test/         <- file input dan file solusi hasil pengujian
`-- src/          <- source code program
    |-- go.mod
    |-- go.sum
    |-- main.go
    |-- core/
    |   |-- algorithms/
    |   |   |-- astar.go
    |   |   |-- common.go
    |   |   |-- gbfs.go
    |   |   |-- idastar.go
    |   |   |-- solver.go
    |   |   `-- ucs.go
    |   |-- board.go
    |   |-- heuristic.go
    |   |-- pq.go
    |   |-- result.go
    |   |-- simulator.go
    |   |-- state.go
    |   `-- types.go
    `-- gui/
        |-- app.go
        |-- board.go
        |-- controls.go
        |-- playback.go
        `-- theme.go
```

---

## Requirements

- **Go** versi 1.21 atau lebih baru
- Dependensi GUI (khusus Linux):

```bash
# Ubuntu / Debian
sudo apt install libgl1-mesa-dev xorg-dev

# Arch Linux
sudo pacman -S mesa libxcursor libxrandr libxinerama libxi
```

Untuk **Windows** dan **macOS** tidak diperlukan instalasi tambahan.

---

## Cara Build

```bash
cd src
go mod tidy
go build -o ../bin/solver .
```

---

## Cara Menjalankan

```bash
../bin/solver
```

Program akan terbuka dalam mode GUI.

---

## Cara Menggunakan

1. Klik tombol **📂 Buka** untuk memilih file puzzle berekstensi `.txt`
2. Pilih **algoritma** yang ingin digunakan (UCS / GBFS / A\* / IDA\*)
3. Pilih **heuristik** jika algoritma yang dipilih bukan UCS
4. Klik tombol **⚙ SOLVE** untuk menjalankan pencarian
5. Gunakan kontrol **playback** di bagian bawah untuk menelusuri solusi
   langkah demi langkah
6. Klik tombol **💾 Simpan Solusi** untuk menyimpan hasil ke file `.txt`

---

## Format File Input

```
N M
[N baris karakter papan]
[N baris nilai cost]
```

Keterangan karakter:

| Karakter | Keterangan |
|----------|------------|
| `*` | Sel lintasan biasa |
| `X` | Dinding — aktor berhenti sebelum sel ini |
| `L` | Lava — _game over_ jika dilewati |
| `Z` | Posisi awal aktor |
| `O` | Titik tujuan |
| `0`–`9` | _Checkpoint_ yang harus dilewati secara berurutan |

---

## Format File Output (Solusi)

```
Algoritma             : A* (A-Star Search)
Heuristik             : H2 - Checkpoint Chain
Solusi Yang Ditemukan : RULUDRUR
Cost dari Solusi      : 90

Initial
[papan awal]

Step 1 : R
[papan setelah langkah 1]
...

>> Waktu eksekusi: 0 ms
>> Banyak iterasi yang dilakukan: 12 iterasi
```

---

## Author

| Nama | NIM |
|------|-----|
| Edward David Rumahorbo | 13524036 |