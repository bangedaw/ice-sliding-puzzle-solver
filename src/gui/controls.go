package gui

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"Tucil3_13524036/core"
	"Tucil3_13524036/core/algorithms"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

type inputPanel struct {
	win      fyne.Window
	onResult func(*core.Board, *core.SolveResult)

	pathEntry *widget.Entry
	algoSel   *widget.Select
	heurSel   *widget.Select
	solveBtn  *widget.Button
	saveBtn   *widget.Button
	statusLbl *widget.Label

	loadedBoard *core.Board
	lastResult  *core.SolveResult
	content     *fyne.Container
}

func newInputPanel(win fyne.Window, onResult func(*core.Board, *core.SolveResult)) *inputPanel {
	ip := &inputPanel{win: win, onResult: onResult}
	ip.build()
	return ip
}

func (ip *inputPanel) widget() fyne.CanvasObject { return ip.content }

func (ip *inputPanel) build() {
	ip.pathEntry = widget.NewEntry()
	ip.pathEntry.SetPlaceHolder("Path ke file puzzle .txt …")
	ip.pathEntry.OnChanged = func(_ string) { ip.loadedBoard = nil }

	browseBtn := widget.NewButton("📂 Buka", func() {
		fd := dialog.NewFileOpen(func(rc fyne.URIReadCloser, err error) {
			if err != nil || rc == nil {
				return
			}
			path := rc.URI().Path()
			rc.Close()
			ip.pathEntry.SetText(path)
			ip.tryLoadBoard(path)
		}, ip.win)
		fd.SetFilter(storage.NewExtensionFileFilter([]string{".txt"}))
		fd.Show()
	})

	fileRow := container.NewBorder(nil, nil, nil, browseBtn, ip.pathEntry)

	heurOpts := []string{
		"H1 - Manhattan",
		"H2 - Checkpoint Chain  ★",
		"H3 - Euclidean",
	}
	ip.heurSel = widget.NewSelect(heurOpts, nil)
	ip.heurSel.SetSelected(heurOpts[1])

	algoOpts := []string{"UCS", "GBFS", "A*", "IDA*"}
	ip.algoSel = widget.NewSelect(algoOpts, func(sel string) {
		if sel == "UCS" {
			ip.heurSel.Disable()
		} else {
			ip.heurSel.Enable()
		}
	})
	ip.algoSel.SetSelected("A*")

	algoRow := container.NewGridWithColumns(4,
		widget.NewLabelWithStyle("Algoritma:", fyne.TextAlignTrailing,
			fyne.TextStyle{Bold: true}),
		ip.algoSel,
		widget.NewLabelWithStyle("Heuristik:", fyne.TextAlignTrailing,
			fyne.TextStyle{Bold: true}),
		ip.heurSel,
	)

	ip.statusLbl = widget.NewLabel("Belum ada puzzle yang dimuat.")
	ip.solveBtn = widget.NewButton("⚙  SOLVE", ip.solve)
	ip.solveBtn.Importance = widget.HighImportance

	ip.saveBtn = widget.NewButton("💾 Simpan Solusi", ip.openSaveDialog)
	ip.saveBtn.Disable()

	btnRow := container.NewGridWithColumns(2, ip.solveBtn, ip.saveBtn)
	actionRow := container.NewBorder(nil, nil, btnRow, nil, ip.statusLbl)

	ip.content = container.NewVBox(fileRow, algoRow, actionRow)
}

func (ip *inputPanel) tryLoadBoard(path string) {
	b, err := core.ParseBoard(path)
	if err != nil {
		dialog.ShowError(fmt.Errorf("gagal membaca file:\n%w", err), ip.win)
		ip.loadedBoard = nil
		ip.statusLbl.SetText("Gagal membaca file.")
		return
	}
	ip.loadedBoard = b
	ip.lastResult = nil
	ip.saveBtn.Disable()
	ip.statusLbl.SetText(fmt.Sprintf(
		"Board %dx%d dimuat  |  %d checkpoint(s)",
		b.Rows, b.Cols, b.NumberCount))
}

func (ip *inputPanel) solve() {
	if ip.loadedBoard == nil {
		path := ip.pathEntry.Text
		if path == "" {
			dialog.ShowInformation("Info",
				"Pilih file puzzle terlebih dahulu.", ip.win)
			return
		}
		ip.tryLoadBoard(path)
		if ip.loadedBoard == nil {
			return
		}
	}

	algo, heur := ip.parseConfig()
	board := ip.loadedBoard

	ip.solveBtn.Disable()
	ip.saveBtn.Disable()
	ip.statusLbl.SetText("Menyelesaikan…")

	go func() {
		result := algorithms.Solve(board, algorithms.SolveConfig{
			Algorithm: algo,
			Heuristic: heur,
		})

		ip.lastResult = result

		fyne.Do(func() {
			ip.solveBtn.Enable()

			if !result.Found {
				ip.statusLbl.SetText(fmt.Sprintf(
					"Tidak ada solusi  |  iterasi: %d  |  waktu: %d ms",
					result.Iterations, result.ElapsedMs))
				ip.saveBtn.Disable()
			} else {
				ip.statusLbl.SetText(fmt.Sprintf(
					"Solusi: %s  |  cost: %d  |  iterasi: %d  |  waktu: %d ms",
					result.MovesString(), result.TotalCost,
					result.Iterations, result.ElapsedMs))
				ip.saveBtn.Enable()
			}
			ip.onResult(board, result)
		})
	}()
}

func (ip *inputPanel) openSaveDialog() {
	if ip.lastResult == nil || !ip.lastResult.Found || ip.loadedBoard == nil {
		return
	}
	fd := dialog.NewFileSave(func(wc fyne.URIWriteCloser, err error) {
		if err != nil || wc == nil {
			return
		}
		path := wc.URI().Path()
		wc.Close()

		if !strings.HasSuffix(path, ".txt") {
			path += ".txt"
		}

		if saveErr := ip.saveSolution(path); saveErr != nil {
			dialog.ShowError(fmt.Errorf("gagal menyimpan:\n%w", saveErr), ip.win)
			return
		}
		dialog.ShowInformation("Berhasil",
			fmt.Sprintf("Solusi disimpan pada:\n%s", path), ip.win)
	}, ip.win)
	fd.SetFilter(storage.NewExtensionFileFilter([]string{".txt"}))
	fd.SetFileName("solusi.txt")
	fd.Show()
}

func (ip *inputPanel) algoLabel() string {
	switch ip.algoSel.Selected {
	case "UCS":
		return "UCS (Uniform Cost Search)"
	case "GBFS":
		return "GBFS (Greedy Best-First Search)"
	case "IDA*":
		return "IDA* (Iterative Deepening A*)"
	default:
		return "A* (A-Star Search)"
	}
}

func (ip *inputPanel) heurLabel() string {
	if ip.algoSel.Selected == "UCS" {
		return "-"
	}
	switch ip.heurSel.Selected {
	case heurOpts1():
		return "H1 - Manhattan Distance"
	case heurOpts3():
		return "H3 - Euclidean Distance"
	default:
		return "H2 - Checkpoint Chain"
	}
}

func (ip *inputPanel) saveSolution(path string) error {
	board  := ip.loadedBoard
	result := ip.lastResult

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := bufio.NewWriter(f)

	fmt.Fprintf(w, "Algoritma             : %s\n", ip.algoLabel())
	fmt.Fprintf(w, "Heuristik             : %s\n", ip.heurLabel())
	fmt.Fprintf(w, "Solusi Yang Ditemukan : %s\n", result.MovesString())
	fmt.Fprintf(w, "Cost dari Solusi      : %d\n\n", result.TotalCost)

	fmt.Fprintln(w, "Initial")
	writeBoardState(w, board, core.InitialState(board))

	for i, step := range result.Steps {
		fmt.Fprintf(w, "\nStep %d : %c\n", i+1, rune(step.Move))
		writeBoardState(w, board, step.StateAfter)
	}

	// Footer
	fmt.Fprintf(w, "\n>> Waktu eksekusi: %d ms\n", result.ElapsedMs)
	fmt.Fprintf(w, ">> Banyak iterasi yang dilakukan: %d iterasi\n", result.Iterations)

	return w.Flush()
}

func writeBoardState(w *bufio.Writer, board *core.Board, state core.State) {
	for r := 0; r < board.Rows; r++ {
		for c := 0; c < board.Cols; c++ {
			p := core.Point{Row: r, Col: c}
			if p == state.Pos {
				fmt.Fprint(w, "Z")
				continue
			}
			cell := board.Cells[r][c]
			switch cell.Type {
			case core.CellPath, core.CellStart:
				fmt.Fprint(w, "*")
			case core.CellWall:
				fmt.Fprint(w, "X")
			case core.CellLava:
				fmt.Fprint(w, "L")
			case core.CellGoal:
				fmt.Fprint(w, "O")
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

func (ip *inputPanel) parseConfig() (core.AlgorithmType, core.HeuristicType) {
	var algo core.AlgorithmType
	switch ip.algoSel.Selected {
	case "UCS":
		algo = core.AlgoUCS
	case "GBFS":
		algo = core.AlgoGBFS
	case "IDA*":
		algo = core.AlgoIDAStar
	default:
		algo = core.AlgoAStar
	}

	var h core.HeuristicType
	switch ip.heurSel.Selected {
	case heurOpts1():
		h = core.HeuristicH1
	case heurOpts3():
		h = core.HeuristicH3
	default:
		h = core.HeuristicH2
	}
	return algo, h
}

func heurOpts1() string { return "H1 - Manhattan" }
func heurOpts3() string { return "H3 - Euclidean" }