package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"Tucil3_13524036/core"
	"Tucil3_13524036/gui"
	"Tucil3_13524036/core/algorithms"
)

func main() {
	cliMode := flag.Bool("cli", false, "Jalankan dalam mode CLI (terminal) tanpa GUI")
	flag.Parse()
	if *cliMode {
		runCLI()
	} else {
		gui.Run()
	}
}

func runCLI() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print(">> Masukan file input :\n   ")
	filePath, _ := reader.ReadString('\n')
	filePath = strings.TrimSpace(filePath)
	board, err := core.ParseBoard(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(">> Algoritma apa yang anda pilih? (UCS/GBFS/A*/IDA*)\n   ")
	algoStr, _ := reader.ReadString('\n')
	algoStr = strings.TrimSpace(strings.ToUpper(algoStr))
	var algo core.AlgorithmType
	needHeuristic := true
	switch algoStr {
	case "UCS":
		algo = core.AlgoUCS
		needHeuristic = false
	case "GBFS":
		algo = core.AlgoGBFS
	case "IDA*":
		algo = core.AlgoIDAStar
	default:
		algo = core.AlgoAStar
	}
	heuristic := core.HeuristicH2
	if needHeuristic {
		fmt.Print(">> Heuristic apa yang anda pilih? (H1/H2/H3)\n   ")
		hStr, _ := reader.ReadString('\n')
		switch strings.TrimSpace(strings.ToUpper(hStr)) {
		case "H1":
			heuristic = core.HeuristicH1
		case "H3":
			heuristic = core.HeuristicH3
		}
	}
	cfg := algorithms.SolveConfig{Algorithm: algo, Heuristic: heuristic}
	result := algorithms.Solve(board, cfg)
	if !result.Found {
		fmt.Println("\nTidak ada solusi yang ditemukan.")
	} else {
		fmt.Printf("\nSolusi Yang Ditemukan : %s\n", result.MovesString())
		fmt.Printf("Cost dari Solusi : %d\n\n", result.TotalCost)
		printBoard(board, core.InitialState(board), "Initial")
		for i, step := range result.Steps {
			fmt.Println()
			printBoard(board, step.StateAfter, fmt.Sprintf("Step %d : %c", i+1, rune(step.Move)))
		}
	}
	fmt.Printf("\n>> Waktu eksekusi: %d ms\n", result.ElapsedMs)
	fmt.Printf(">> Banyak iterasi yang dilakukan: %d iterasi\n", result.Iterations)
	if !result.Found {
		return
	}
	fmt.Print("\n>> Apakah Anda ingin melakukan playback? (Ya/Tidak)\n   : ")
	if askYes(reader) {
		fmt.Printf(">> Pada step berapa anda ingin melakukan playback\n   : ")
		numStr, _ := reader.ReadString('\n')
		startStep, _ := strconv.Atoi(strings.TrimSpace(numStr))
		runPlayback(reader, board, result, startStep)
	}
	fmt.Print("\n>> Apakah Anda ingin menyimpan solusi? (Ya/Tidak)\n   : ")
	if askYes(reader) {
		outPath := strings.TrimSuffix(filePath, ".txt") + "_solution.txt"
		if err := saveSolution(outPath, board, result); err != nil {
			fmt.Fprintf(os.Stderr, "Gagal menyimpan: %v\n", err)
		} else {
			fmt.Printf(">> Solusi disimpan pada %s\n", outPath)
		}
	}
}

func printBoard(board *core.Board, state core.State, label string) {
	fmt.Println(label)
	for r := 0; r < board.Rows; r++ {
		for c := 0; c < board.Cols; c++ {
			p := core.Point{Row: r, Col: c}
			if p == state.Pos {
				fmt.Print("Z")
				continue
			}
			cell := board.Cells[r][c]
			switch cell.Type {
			case core.CellPath:
				fmt.Print("*")
			case core.CellWall:
				fmt.Print("X")
			case core.CellLava:
				fmt.Print("L")
			case core.CellGoal:
				fmt.Print("O")
			case core.CellStart:
				fmt.Print("*")
			case core.CellNumber:
				if int(cell.Number) < int(state.NextCheckpoint) {
					fmt.Print("*")
				} else {
					fmt.Printf("%d", cell.Number)
				}
			}
		}
		fmt.Println()
	}
}

func writeBoard(w *bufio.Writer, board *core.Board, state core.State) {
	for r := 0; r < board.Rows; r++ {
		for c := 0; c < board.Cols; c++ {
			p := core.Point{Row: r, Col: c}
			if p == state.Pos {
				fmt.Fprint(w, "Z")
				continue
			}
			cell := board.Cells[r][c]
			switch cell.Type {
			case core.CellPath:
				fmt.Fprint(w, "*")
			case core.CellWall:
				fmt.Fprint(w, "X")
			case core.CellLava:
				fmt.Fprint(w, "L")
			case core.CellGoal:
				fmt.Fprint(w, "O")
			case core.CellStart:
				fmt.Fprint(w, "*")
			case core.CellNumber:
				if int(cell.Number) < int(state.NextCheckpoint) {
					fmt.Fprint(w, "*")
				} else {
					fmt.Fprintf(w, "%d", cell.Number)
				}
			}
		}
		fmt.Fprintln(w)
	}
}

func runPlayback(reader *bufio.Reader, board *core.Board, result *core.SolveResult, startStep int) {
	total := len(result.Steps)
	cur := clamp(startStep, 0, total)
	fmt.Println("(n=maju, p=mundur, g=lompat, q=keluar)")
	for {
		if cur == 0 {
			printBoard(board, core.InitialState(board), "Initial")
		} else {
			step := result.Steps[cur-1]
			printBoard(board, step.StateAfter, fmt.Sprintf("Step %d : %c", cur, rune(step.Move)))
		}
		fmt.Printf("[%d/%d] >> ", cur, total)
		input, _ := reader.ReadString('\n')
		switch strings.TrimSpace(input) {
		case "n":
			if cur < total {
				cur++
			}
		case "p":
			if cur > 0 {
				cur--
			}
		case "g":
			fmt.Print("Lompat ke step: ")
			s, _ := reader.ReadString('\n')
			if n, e := strconv.Atoi(strings.TrimSpace(s)); e == nil {
				cur = clamp(n, 0, total)
			}
		case "q":
			return
		}
	}
}

func saveSolution(path string, board *core.Board, result *core.SolveResult) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	fmt.Fprintf(w, "Solusi      : %s\n", result.MovesString())
	fmt.Fprintf(w, "Cost        : %d\n", result.TotalCost)
	fmt.Fprintf(w, "Iterasi     : %d\n", result.Iterations)
	fmt.Fprintf(w, "Waktu       : %d ms\n\n", result.ElapsedMs)
	fmt.Fprintln(w, "Initial")
	writeBoard(w, board, core.InitialState(board))
	for i, step := range result.Steps {
		fmt.Fprintf(w, "\nStep %d : %c\n", i+1, rune(step.Move))
		writeBoard(w, board, step.StateAfter)
	}
	return w.Flush()
}

func askYes(reader *bufio.Reader) bool {
	s, _ := reader.ReadString('\n')
	return strings.EqualFold(strings.TrimSpace(s), "ya")
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}