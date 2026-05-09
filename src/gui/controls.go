package gui

import (
	"fmt"

	"Tucil3_13524036/core"
	"Tucil3_13524036/core/algorithms"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type inputPanel struct {
	win      fyne.Window
	onResult func(*core.Board, *core.SolveResult)

	pathEntry *widget.Entry
	algoSel   *widget.Select
	heurSel   *widget.Select
	solveBtn  *widget.Button
	statusLbl *widget.Label

	loadedBoard *core.Board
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

	browseBtn := widget.NewButtonWithIcon("Buka", theme.FolderOpenIcon(), func() {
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
		"H2 - Checkpoint Chain",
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
		widget.NewLabelWithStyle("Algo", fyne.TextAlignTrailing,
			fyne.TextStyle{}),
		ip.algoSel,
		widget.NewLabelWithStyle("Heuristic", fyne.TextAlignTrailing,
			fyne.TextStyle{}),
		ip.heurSel,
	)

	ip.statusLbl = widget.NewLabel("Belum ada puzzle yang dimuat.")
	ip.solveBtn = widget.NewButtonWithIcon("Solve", theme.ConfirmIcon(), ip.solve)
	ip.solveBtn.Importance = widget.HighImportance

	actionRow := container.NewBorder(nil, nil, ip.solveBtn, nil,
		ip.statusLbl)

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
	ip.statusLbl.SetText("Menyelesaikan…")

	go func() {
		result := algorithms.Solve(board, algorithms.SolveConfig{
			Algorithm: algo,
			Heuristic: heur,
		})

		fyne.Do(func() {
			ip.solveBtn.Enable()
			if !result.Found {
				ip.statusLbl.SetText(fmt.Sprintf(
					"Tidak ada solusi  |  iterasi: %d  |  waktu: %d ms",
					result.Iterations, result.ElapsedMs))
			} else {
				ip.statusLbl.SetText(fmt.Sprintf(
					"Solusi: %s  |  cost: %d  |  iterasi: %d  |  waktu: %d ms",
					result.MovesString(), result.TotalCost,
					result.Iterations, result.ElapsedMs))
			}
			ip.onResult(board, result)
		})
	}()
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
