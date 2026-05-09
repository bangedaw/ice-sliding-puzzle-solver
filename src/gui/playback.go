package gui

import (
	"fmt"
	"sync"
	"time"

	"Tucil3_13524036/core"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type playbackBar struct {
	bv *boardView

	mu      sync.Mutex
	board   *core.Board
	result  *core.SolveResult
	step    int
	speed   float64
	runID   uint64
	playing bool
	stopCh  chan struct{}

	content      *fyne.Container
	stepLbl      *widget.Label
	moveLbl      *widget.Label
	progressSldr *widget.Slider
	speedSel     *widget.Select
	playAction   *widget.ToolbarAction
	sliderBusy   bool
}

func newPlaybackBar(bv *boardView) *playbackBar {
	pb := &playbackBar{bv: bv, stopCh: make(chan struct{}, 1)}
	pb.build()
	return pb
}

func (pb *playbackBar) widget() fyne.CanvasObject { return pb.content }

func (pb *playbackBar) load(board *core.Board, result *core.SolveResult) {
	pb.stopPlaying()

	pb.mu.Lock()
	pb.board = board
	pb.result = result
	pb.step = 0
	pb.mu.Unlock()

	total := 0
	if result != nil {
		total = len(result.Steps)
	}

	pb.progressSldr.SetValue(0)
	pb.progressSldr.Min = 0
	pb.progressSldr.Max = float64(total)

	pb.syncUI()

	if board != nil {
		pb.bv.setState(core.InitialState(board))
		pb.bv.setHighlight(nil)
	}
}

func (pb *playbackBar) goTo(n int) {
	pb.mu.Lock()
	total := 0
	if pb.result != nil {
		total = len(pb.result.Steps)
	}
	if n < 0 {
		n = 0
	}
	if n > total {
		n = total
	}
	pb.step = n
	pb.mu.Unlock()

	pb.applyStep(n)
	pb.syncUI()
}

func (pb *playbackBar) applyStep(n int) {
	pb.mu.Lock()
	board := pb.board
	result := pb.result
	pb.mu.Unlock()

	if board == nil {
		return
	}
	pb.bv.setHighlight(nil)
	if n == 0 {
		pb.bv.setState(core.InitialState(board))
	} else if result != nil && n <= len(result.Steps) {
		pb.bv.setState(result.Steps[n-1].StateAfter)
	}
}

func (pb *playbackBar) first() { pb.goTo(0) }
func (pb *playbackBar) prev()  { pb.mu.Lock(); s := pb.step; pb.mu.Unlock(); pb.goTo(s - 1) }
func (pb *playbackBar) next()  { pb.mu.Lock(); s := pb.step; pb.mu.Unlock(); pb.goTo(s + 1) }
func (pb *playbackBar) last() {
	pb.mu.Lock()
	total := 0
	if pb.result != nil {
		total = len(pb.result.Steps)
	}
	pb.mu.Unlock()
	pb.goTo(total)
}

func (pb *playbackBar) togglePlay() {
	pb.mu.Lock()
	playing := pb.playing
	pb.mu.Unlock()

	if playing {
		pb.stopPlaying()
	} else {
		pb.startPlaying()
	}
}

func (pb *playbackBar) stopPlaying() {
	pb.mu.Lock()
	if pb.playing {
		pb.playing = false
		pb.runID++
		pb.drainStop()
		select {
		case pb.stopCh <- struct{}{}:
		default:
		}
	}
	pb.mu.Unlock()
	pb.showPlaying(false)
}

func (pb *playbackBar) startPlaying() {
	pb.mu.Lock()
	if pb.result == nil || len(pb.result.Steps) == 0 {
		pb.mu.Unlock()
		return
	}
	restart := pb.step >= len(pb.result.Steps)
	if restart {
		pb.step = 0
	}
	pb.drainStop()
	pb.runID++
	runID := pb.runID
	pb.playing = true
	pb.mu.Unlock()

	if restart {
		pb.applyStep(0)
		pb.syncUI()
	}

	pb.showPlaying(true)
	go pb.playLoop(runID)
}

func (pb *playbackBar) playLoop(runID uint64) {
	for {
		pb.mu.Lock()
		still := pb.playing && pb.runID == runID
		step := pb.step
		result := pb.result
		stepsPerSec := pb.speed
		pb.mu.Unlock()

		if !still || result == nil {
			break
		}
		total := len(result.Steps)
		if step >= total {
			pb.finishPlaying(runID)
			break
		}

		nextStep := step + 1
		sdata := result.Steps[nextStep-1]

		if stepsPerSec < 0.5 {
			stepsPerSec = 0.5
		}
		stepDur := time.Duration(float64(time.Second) / stepsPerSec)

		fyne.DoAndWait(func() {
			pb.bv.setHighlight(nil)
			pb.bv.setState(sdata.StateBefore)
		})

		pathLen := len(sdata.Path)
		if pathLen > 0 && stepDur > 80*time.Millisecond {
			cellDelay := stepDur * 2 / 3 / time.Duration(pathLen)
			for k := 1; k <= pathLen; k++ {
				if !pb.isRunActive(runID) {
					return
				}
				select {
				case <-pb.stopCh:
					return
				default:
				}
				path := sdata.Path[:k]
				fyne.DoAndWait(func() {
					pb.bv.setHighlight(path)
				})
				time.Sleep(cellDelay)
			}
		}

		fyne.DoAndWait(func() {
			pb.bv.setHighlight(nil)
		})

		pb.mu.Lock()
		pb.step = nextStep
		pb.mu.Unlock()

		fyne.DoAndWait(func() {
			pb.applyStep(nextStep)
			pb.syncUI()
		})

		pause := stepDur / 3
		if pause < 20*time.Millisecond {
			pause = 20 * time.Millisecond
		}
		select {
		case <-pb.stopCh:
			return
		case <-time.After(pause):
		}
	}
}

func (pb *playbackBar) finishPlaying(runID uint64) {
	pb.mu.Lock()
	finished := false
	if pb.runID == runID {
		pb.playing = false
		finished = true
	}
	pb.mu.Unlock()
	if finished {
		fyne.Do(func() {
			pb.showPlaying(false)
		})
	}
}

func (pb *playbackBar) isRunActive(runID uint64) bool {
	pb.mu.Lock()
	active := pb.playing && pb.runID == runID
	pb.mu.Unlock()
	return active
}

func (pb *playbackBar) drainStop() {
	for {
		select {
		case <-pb.stopCh:
		default:
			return
		}
	}
}

func (pb *playbackBar) showPlaying(playing bool) {
	if playing {
		pb.playAction.SetIcon(theme.MediaPauseIcon())
		return
	}
	pb.playAction.SetIcon(theme.MediaPlayIcon())
}

func (pb *playbackBar) setSpeed(mode string) {
	speed := 1.5
	switch mode {
	case "Slow":
		speed = 0.8
	case "Fast":
		speed = 3
	}
	pb.mu.Lock()
	pb.speed = speed
	pb.mu.Unlock()
}

func (pb *playbackBar) syncUI() {
	pb.mu.Lock()
	step := pb.step
	result := pb.result
	pb.mu.Unlock()

	total := 0
	moveStr := "–"
	if result != nil {
		total = len(result.Steps)
		if step > 0 && step <= total {
			moveStr = string([]byte{result.Steps[step-1].Move})
		}
	}

	pb.stepLbl.SetText(fmt.Sprintf("Step %d / %d", step, total))
	pb.moveLbl.SetText(fmt.Sprintf("Langkah: %s", moveStr))

	pb.sliderBusy = true
	pb.progressSldr.SetValue(float64(step))
	pb.sliderBusy = false
}

func (pb *playbackBar) build() {
	pb.speed = 1.5
	pb.stepLbl = widget.NewLabelWithStyle(
		"Step 0 / 0", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	pb.moveLbl = widget.NewLabel("Langkah: –")

	firstAction := widget.NewToolbarAction(theme.MediaSkipPreviousIcon(), pb.first)
	prevAction := widget.NewToolbarAction(theme.MediaFastRewindIcon(), pb.prev)
	pb.playAction = widget.NewToolbarAction(theme.MediaPlayIcon(), pb.togglePlay)
	nextAction := widget.NewToolbarAction(theme.MediaFastForwardIcon(), pb.next)
	lastAction := widget.NewToolbarAction(theme.MediaSkipNextIcon(), pb.last)
	navBar := widget.NewToolbar(firstAction, prevAction, pb.playAction, nextAction, lastAction)

	pb.progressSldr = widget.NewSlider(0, 0)
	pb.progressSldr.OnChanged = func(v float64) {
		if pb.sliderBusy {
			return
		}
		pb.stopPlaying()
		pb.goTo(int(v))
	}

	pb.speedSel = widget.NewSelect([]string{"Slow", "Normal", "Fast"}, pb.setSpeed)
	pb.speedSel.SetSelected("Normal")
	speedBox := container.NewHBox(
		widget.NewLabel("Speed"),
		pb.speedSel,
	)

	infoBox := container.NewHBox(pb.stepLbl, widget.NewSeparator(), pb.moveLbl)
	controlRow := container.NewGridWithColumns(3,
		infoBox,
		container.NewCenter(navBar),
		container.NewHBox(widget.NewSeparator(), speedBox),
	)

	pb.content = container.NewVBox(
		pb.progressSldr,
		controlRow,
	)
}
