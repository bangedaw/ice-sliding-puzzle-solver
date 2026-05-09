# Tucil3 IF2211 – Ice Puzzle Solver

## Cara Build

### Prasyarat
- Go 1.21+
- Untuk GUI (Linux): `sudo apt install libgl1-mesa-dev xorg-dev`
- Untuk GUI (macOS): tidak perlu install tambahan
- Untuk GUI (Windows): tidak perlu install tambahan

### Build & Run

```bash
cd src
go mod tidy          # download Fyne + semua dependensi (butuh internet)
go build -o ../bin/solver .
```

### Menjalankan

```bash
# Mode GUI (default)
../bin/solver

# Mode CLI (testing)
../bin/solver --cli
```

## Struktur Proyek

```
src/
├── go.mod / go.sum
├── main.go              – entry point (GUI default, --cli untuk terminal)
├── core/                – logika inti (immutable, tidak bergantung GUI)
│   ├── types.go         – Point, Direction, AlgorithmType, HeuristicType
│   ├── board.go         – Board + ParseBoard()
│   ├── state.go         – State + Key() + IsGoal()
│   ├── simulator.go     – Slide() – fisika ice-sliding
│   ├── pq.go            – Priority Queue (heap.Interface)
│   ├── heuristic.go     – H1/H2/H3
│   ├── result.go        – SolveResult, SolutionStep
│   └── algorithms/
│       ├── common.go    – expand(), buildSolution()
│       ├── solver.go    – Solve() dispatcher
│       ├── ucs.go       – Uniform-Cost Search
│       ├── gbfs.go      – Greedy Best-First Search
│       ├── astar.go     – A* (lazy-deletion bestG)
│       └── idastar.go   – IDA* (bonus)
└── gui/
    ├── app.go           – Run(), layout orchestration
    ├── board.go         – boardView custom widget
    ├── controls.go      – input panel (file, algo, heuristic, solve)
    └── playback.go      – playback bar + animation goroutine
test/
    sample1.txt … sample5.txt
```