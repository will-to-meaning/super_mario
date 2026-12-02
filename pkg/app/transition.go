package app

import (
	"math"
	"time"

	"github.com/gdamore/tcell/v2"
)

const (
	windowOpenTime  = 300 * time.Millisecond
	windowCloseTime = 220 * time.Millisecond
)

// animateWindow runs without advancing gameplay. A key on startup ends the
// transition immediately and takes its usual action.
func (a *App) animateWindow(events <-chan tcell.Event, frames <-chan time.Time, opening bool) bool {
	duration, amount := windowCloseTime, 1.0
	if opening {
		duration, amount = windowOpenTime, 0
	}
	start := time.Now()
	for {
		w, h := a.screen.Size()
		if w < MinCols || h < MinRows {
			return true
		}
		a.drawWindowFrame(w, h, amount)
		// Keep the final closed line on screen for one refresh before Fini.
		if opening && amount == 1 {
			return true
		}
		select {
		case event, ok := <-events:
			if !ok {
				return false
			}
			if _, key := event.(*tcell.EventKey); opening && key {
				a.handleEvent(event)
				return true
			}
		case now := <-frames:
			elapsed := now.Sub(start)
			if !opening && elapsed >= duration+time.Second/60 && amount == 0 {
				return true
			}
			progress := min(1.0, math.Max(0, float64(elapsed)/float64(duration)))
			amount = progress * progress * (3 - 2*progress)
			if !opening {
				amount = 1 - amount
			}
		}
	}
}

func (a *App) drawWindowFrame(w, h int, amount float64) {
	if amount > 0 {
		// Earlier frames covered cells that the game's diff renderer may
		// otherwise skip. Compose a complete frame before applying the mask.
		a.prevCells = nil
		a.paintFrame(w, h)
	}

	visible := 1 + int(amount*float64(h-1)+0.5)
	top := (h - visible) / 2
	bottom := top + visible
	blank := tcell.StyleDefault.Background(tcell.ColorBlack)
	for row := 0; row < top; row++ {
		fillRow(a.screen, 0, row, w, blank)
	}
	for row := bottom; row < h; row++ {
		fillRow(a.screen, 0, row, w, blank)
	}
	if amount == 0 {
		stroke := '─'
		if !a.unicode {
			stroke = '-'
		}
		style := blank.Foreground(a.theme.HudText)
		for x := 0; x < w; x++ {
			a.screen.SetContent(x, top, stroke, nil, style)
		}
	}
	a.screen.Show()
}
