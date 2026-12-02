package app

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestWindowTransitionDrawsCenteredLineAndRevealsTitle(t *testing.T) {
	a := headlessTitleApp(t)
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(screen.Fini)
	const w, h = 80, 24
	screen.SetSize(w, h)
	a.screen = screen

	a.drawWindowFrame(w, h, 0)
	for y := 0; y < h; y++ {
		want := ' '
		if y == (h-1)/2 {
			want = '─'
		}
		for x := 0; x < w; x++ {
			if got, _, _, _ := screen.GetContent(x, y); got != want {
				t.Fatalf("collapsed at (%d,%d): got %q, want %q", x, y, got, want)
			}
		}
	}
	a.drawWindowFrame(w, h, 0.5)
	_, _, outside, _ := screen.GetContent(0, 0)
	_, _, inside, _ := screen.GetContent(0, h/2)
	if outside == inside {
		t.Fatal("at half-open the outer rows should still be masked")
	}
	a.drawWindowFrame(w, h, 1)
	_, _, open, _ := screen.GetContent(0, 0)
	if open != inside {
		t.Fatal("opening fully should restore the title background")
	}
}
