package gui

import (
	"fmt"
	"image/color"
	"sync"

	"Tucil3_13524036/core"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

var (
	colWall      = color.NRGBA{R: 36, G: 42, B: 54, A: 255}
	colPath      = color.NRGBA{R: 18, G: 22, B: 31, A: 255}
	colLava      = color.NRGBA{R: 217, G: 83, B: 93, A: 255}
	colGoal      = color.NRGBA{R: 72, G: 183, B: 129, A: 255}
	colCPAvail   = color.NRGBA{R: 227, G: 180, B: 84, A: 255}
	colCPDone    = color.NRGBA{R: 79, G: 89, B: 107, A: 255}
	colActor     = color.NRGBA{R: 92, G: 142, B: 255, A: 255}
	colHighlight = color.NRGBA{R: 82, G: 204, B: 207, A: 215}
	colBorder    = color.NRGBA{R: 62, G: 71, B: 90, A: 210}
	colTextLight = color.NRGBA{R: 246, G: 249, B: 255, A: 255}
	colTextDark  = color.NRGBA{R: 18, G: 22, B: 31, A: 255}
)

const (
	bvMaxRows  = 20
	bvMaxCols  = 20
	bvMaxCells = bvMaxRows * bvMaxCols
)

type boardView struct {
	widget.BaseWidget

	mu    sync.RWMutex
	board *core.Board
	state core.State
	hlSet map[core.Point]bool

	rects   [bvMaxCells]*canvas.Rectangle
	labels  [bvMaxCells]*canvas.Text
	objects []fyne.CanvasObject
}

func newBoardView() *boardView {
	bv := &boardView{hlSet: make(map[core.Point]bool)}

	bv.objects = make([]fyne.CanvasObject, 0, bvMaxCells*2)
	for i := 0; i < bvMaxCells; i++ {
		r := canvas.NewRectangle(color.Transparent)
		r.StrokeColor = colBorder
		r.StrokeWidth = 0.5
		bv.rects[i] = r

		t := canvas.NewText("", colTextDark)
		t.Alignment = fyne.TextAlignCenter
		t.TextStyle = fyne.TextStyle{Bold: true}
		bv.labels[i] = t

		bv.objects = append(bv.objects, r, t)
	}

	bv.ExtendBaseWidget(bv)
	return bv
}

func (bv *boardView) setBoard(b *core.Board) {
	bv.mu.Lock()
	bv.board = b
	if b != nil {
		bv.state = core.InitialState(b)
	}
	bv.hlSet = make(map[core.Point]bool)
	bv.mu.Unlock()
	bv.Refresh()
}

func (bv *boardView) setState(s core.State) {
	bv.mu.Lock()
	bv.state = s
	bv.mu.Unlock()
	bv.Refresh()
}

func (bv *boardView) setHighlight(cells []core.Point) {
	bv.mu.Lock()
	bv.hlSet = make(map[core.Point]bool, len(cells))
	for _, p := range cells {
		bv.hlSet[p] = true
	}
	bv.mu.Unlock()
	bv.Refresh()
}

func (bv *boardView) MinSize() fyne.Size {
	bv.mu.RLock()
	b := bv.board
	bv.mu.RUnlock()
	if b == nil {
		return fyne.NewSize(360, 360)
	}
	cell := float32(28)
	if b.Rows >= 16 || b.Cols >= 16 {
		cell = 22
	}
	w := float32(b.Cols) * cell
	h := float32(b.Rows) * cell
	if w < 320 {
		w = 320
	}
	if h < 320 {
		h = 320
	}
	if w > 560 {
		w = 560
	}
	if h > 560 {
		h = 560
	}
	return fyne.NewSize(w, h)
}

func (bv *boardView) CreateRenderer() fyne.WidgetRenderer {
	return &boardRenderer{bv: bv}
}

type boardRenderer struct {
	bv *boardView
}

func (r *boardRenderer) MinSize() fyne.Size { return r.bv.MinSize() }

func (r *boardRenderer) Objects() []fyne.CanvasObject { return r.bv.objects }

func (r *boardRenderer) Destroy() {}

func (r *boardRenderer) Layout(size fyne.Size) {
	bv := r.bv
	bv.mu.RLock()
	board := bv.board
	state := bv.state
	hl := bv.hlSet
	bv.mu.RUnlock()

	rows, cols := 1, 1
	if board != nil {
		rows, cols = board.Rows, board.Cols
	}
	if rows > bvMaxRows {
		rows = bvMaxRows
	}
	if cols > bvMaxCols {
		cols = bvMaxCols
	}

	cell := size.Width / float32(cols)
	if hCell := size.Height / float32(rows); hCell < cell {
		cell = hCell
	}
	boardW := cell * float32(cols)
	boardH := cell * float32(rows)
	offX := (size.Width - boardW) / 2
	offY := (size.Height - boardH) / 2

	fontSize := cell * 0.42
	if fontSize < 8 {
		fontSize = 8
	}
	if fontSize > 20 {
		fontSize = 20
	}

	for row := 0; row < bvMaxRows; row++ {
		for col := 0; col < bvMaxCols; col++ {
			i := row*bvMaxCols + col
			p := core.Point{Row: row, Col: col}

			if row >= rows || col >= cols {
				r.bv.rects[i].FillColor = color.Transparent
				r.bv.rects[i].StrokeColor = color.Transparent
				r.bv.labels[i].Text = ""
				r.bv.rects[i].Move(fyne.NewPos(-100, -100))
				r.bv.labels[i].Move(fyne.NewPos(-100, -100))
				continue
			}

			x := offX + float32(col)*cell
			y := offY + float32(row)*cell
			pad := float32(1)
			if cell < 18 {
				pad = 0.5
			}

			r.bv.rects[i].Move(fyne.NewPos(x, y))
			r.bv.rects[i].Resize(fyne.NewSize(cell-pad, cell-pad))
			r.bv.rects[i].StrokeColor = colBorder
			r.bv.rects[i].StrokeWidth = 0.5

			r.bv.labels[i].TextSize = fontSize
			r.bv.labels[i].Move(fyne.NewPos(x, y+(cell-fontSize)/2-1))
			r.bv.labels[i].Resize(fyne.NewSize(cell, fontSize+4))

			applyCell(r.bv.rects[i], r.bv.labels[i], p, board, state, hl)
		}
	}
}

func (r *boardRenderer) Refresh() {
	bv := r.bv
	bv.mu.RLock()
	board := bv.board
	state := bv.state
	hl := bv.hlSet
	bv.mu.RUnlock()

	rows, cols := 1, 1
	if board != nil {
		rows, cols = board.Rows, board.Cols
	}

	for row := 0; row < rows && row < bvMaxRows; row++ {
		for col := 0; col < cols && col < bvMaxCols; col++ {
			i := row*bvMaxCols + col
			p := core.Point{Row: row, Col: col}
			applyCell(bv.rects[i], bv.labels[i], p, board, state, hl)
		}
	}
	canvas.Refresh(bv)
}

func applyCell(
	rect *canvas.Rectangle,
	lbl *canvas.Text,
	p core.Point,
	board *core.Board,
	state core.State,
	hl map[core.Point]bool,
) {
	lbl.Text = ""
	lbl.Color = colTextDark

	if board == nil {
		rect.FillColor = colPath
		return
	}

	if p == state.Pos {
		rect.FillColor = colActor
		lbl.Text = "Z"
		lbl.Color = colTextLight
		return
	}

	if hl[p] {
		rect.FillColor = colHighlight
		return
	}

	cell := board.Cells[p.Row][p.Col]
	switch cell.Type {
	case core.CellWall:
		rect.FillColor = colWall

	case core.CellPath, core.CellStart:
		rect.FillColor = colPath

	case core.CellLava:
		rect.FillColor = colLava
		lbl.Text = "L"
		lbl.Color = colTextLight

	case core.CellGoal:
		rect.FillColor = colGoal
		lbl.Text = "O"
		lbl.Color = colTextLight

	case core.CellNumber:
		num := int(cell.Number)
		if num < int(state.NextCheckpoint) {
			rect.FillColor = colCPDone
			lbl.Color = colTextDark
		} else {
			rect.FillColor = colCPAvail
			lbl.Color = colTextDark
		}
		lbl.Text = fmt.Sprintf("%d", num)
	}
}
