package gui

import (
	"Tucil3_13524036/core"
	"Tucil3_13524036/core/algorithms"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
)

func Run() {
	a := app.NewWithID("id.ac.itb.if2211.tucil3")
	a.Settings().SetTheme(newDarkTheme())

	w := a.NewWindow("Ice Puzzle Solver – Tucil3 IF2211 Strategi Algoritma")
	w.Resize(fyne.NewSize(1040, 720))
	w.SetMaster()
	w.CenterOnScreen()

	bv := newBoardView()
	pb := newPlaybackBar(bv)
	ip := newInputPanel(w, func(board *core.Board, result *core.SolveResult) {
		bv.setBoard(board)
		pb.load(board, result)
	})

	_ = algorithms.Solve

	content := container.NewBorder(
		container.NewPadded(ip.widget()),
		container.NewPadded(pb.widget()),
		nil, nil,
		container.NewPadded(bv),
	)

	w.SetContent(content)
	w.ShowAndRun()
}
