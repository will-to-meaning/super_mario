package render

import (
	"sort"

	"github.com/gdamore/tcell/v2"

	"super-mario/pkg/game"
	"super-mario/pkg/render/theme"
)

// The castle at the end of each level, where the hero walks in.
// Two towers flank the wide arch. Windows light from the ground up on clear.
var castleArt = art{
	"..KKK...KKK...KKK......KKK...KKK...KKK..",
	"..LLL...LLL...LLL......LLL...LLL...LLL..",
	"..SSS...SSS...SSS......SSS...SSS...SSS..",
	"..SSS...SSS...SSS......SSS...SSS...SSS..",
	"..KSSSSSSSSSSSSSK......KSSSSSSSSSSSSSK..",
	"..KSsSSSSSSSSsSSK......KSSsSSSSSSSSsSK..",
	"..KSSSSSYYYSSSSSK......KSSSSSYYYSSSSSK..",
	"..KSSSSSYYYSSSSSK......KSSSSSYYYSSSSSK..",
	"..KSSSSSYYYSSSSSK......KSSSSSYYYSSSSSK..",
	"..KSSSSSYYYSSSSSK......KSSSSSYYYSSSSSK..",
	"..KSSsSSSSSSSSsSK......KSsSSSSSSSSsSSK..",
	"..KsssssssssssssK......KsssssssssssssK..",
	"..KSSSSSSSSSSSSSLLLLLLLLSSSSSSSSSSSSSK..",
	"..KSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSK..",
	"..KSSsSSSSSSsSSSSSSSSSSSSSSsSSSSSSsSSK..",
	"..KLLLLLLLLLLLLLLLLLLLLLLLLLLLLLLLLLLK..",
	"KssssssssssssssssssssssssssssssssssssssK",
	"KSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSSK",
	"KSSSSYYYSSSSSSSSSSSSSSSSSSSSSSSSYYYSSSSK",
	"KSSSSYYYSSSSSSSSSLLLLLLSSSSSSSSSYYYSSSSK",
	"KSSSSYYYSSSSSSSLLLLooLLLLSSSSSSSYYYSSSSK",
	"KSSSsSSSSSSsSSLLLooooooLLLSSsSSSSSSsSSSK",
	"KSSSSSSSSSSSSLLLooooooooLLLSSSSSSSSSSSSK",
	"KSSSSSSSSSSSLLLooooooooooLLLSSSSSSSSSSSK",
	"KSSSSSSSSSSLLLooooooooooooLLLSSSSSSSSSSK",
	"KSSSSSSSSSSLLooooooOOooooooLLSSSSSSSSSSK",
	"KSSSSsSSSSSLLooooooOOooooooLLSSSSSsSSSSK",
	"KSSSSSSSSSSLLooooooOOooooooLLSSSSSSSSSSK",
	"KSSSSSSSSSSLLooooooOOooooooLLSSSSSSSSSSK",
	"KSSSSSSSSSSLLooooooOOooooooLLSSSSSSSSSSK",
	"KSSSSSSSSSSLLooooooOOooooooLLSSSSSSSSSSK",
	"KSSSsSSSSSSLLooooooOOooooooLLSSSSSSsSSSK",
	"KSSSSSSSSSSLLooooooOOooooooLLSSSSSSSSSSK",
	"KSSSSSSSSSSLLooooooOOooooooLLSSSSSSSSSSK",
	"KssssssssssLLooooooOOooooooLLssssssssssK",
	"KSSSsSSSSSSLLooooooOOooooooLLSSSSSSsSSSK",
	"KSSSSSSSSSSLLooooooOOooooooLLSSSSSSSSSSK",
}

// CastleDoorPx is the middle of the door within the drawing, in drawing pixels.
// The castle is placed so that this lands on the column the hero walks to.
const CastleDoorPx = 20

// CastleDoorTile is how many tiles right of the pole the castle door stands, and
// so how far he walks. It must equal game.CastleDistance; a test checks.
const CastleDoorTile = 7

// windowLightSteps is how far apart the windows come on, in simulation steps:
// a sixth of a second, so the whole castle is lit in about a second.
const windowLightSteps = 10

// castleWindow is one window of the drawing: its pixels, and the row of its
// lowest pixel, which sets when it lights.
type castleWindow struct {
	pixels [][2]int // row, column
	bottom int
}

// castleWindows are the drawing's windows, in the order they light: from the
// ground up, and left to right along a row. Each is a connected group of 'Y'
// pixels.
var castleWindows = findWindows(castleArt)

func findWindows(a art) []castleWindow {
	seen := map[[2]int]bool{}
	var out []castleWindow
	for r, row := range a {
		for c := 0; c < len(row); c++ {
			if row[c] != 'Y' || seen[[2]int{r, c}] {
				continue
			}
			var win castleWindow
			stack := [][2]int{{r, c}}
			seen[[2]int{r, c}] = true
			for len(stack) > 0 {
				p := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				win.pixels = append(win.pixels, p)
				if p[0] > win.bottom {
					win.bottom = p[0]
				}
				for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
					q := [2]int{p[0] + d[0], p[1] + d[1]}
					if q[0] < 0 || q[0] >= len(a) || q[1] < 0 || q[1] >= len(a[q[0]]) {
						continue
					}
					if a[q[0]][q[1]] == 'Y' && !seen[q] {
						seen[q] = true
						stack = append(stack, q)
					}
				}
			}
			out = append(out, win)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].bottom != out[j].bottom {
			return out[i].bottom > out[j].bottom
		}
		return out[i].pixels[0][1] < out[j].pixels[0][1]
	})
	return out
}

// windowsLit is how many windows are lit: none before the pole is grabbed,
// then one more every windowLightSteps until all of them are.
func windowsLit(w *game.World) int {
	if !w.Cleared {
		return 0
	}
	n := (w.StepCount()-w.ClearedAt)/windowLightSteps + 1
	return min(max(n, 0), len(castleWindows))
}

// castlePalette colours the castle. open is set once the pole has been grabbed:
// the door stands open then, and shows as a black doorway.
func castlePalette(t theme.Tokens, open bool) palette {
	c := t.Cast
	return func(l byte) (tcell.Color, bool) {
		switch l {
		case 'S':
			return c.CastleWall, true
		case 's':
			return c.CastleWallDark, true
		case 'L':
			return c.CastleStoneLight, true
		case 'K':
			return c.CastleOutline, true
		case 'Y':
			return c.CastleWindowDark, true
		case 'O', 'o':
			if open {
				return c.CastleDoorOpen, true
			}
			if l == 'O' {
				return c.CastleDoor, true
			}
			return c.CastleDoorDark, true
		}
		return 0, false
	}
}

// castle draws the castle, standing on the ground the flagpole stands on, with
// its door open and as many windows lit as the end-of-level sequence has
// reached.
func (d drawer) castle(w *game.World) {
	lv := w.Level
	k := d.castScale()
	doorX := lv.FlagX + CastleDoorTile
	// Ground line: the row the pole's foot rests on.
	baseY := (lv.FlagBot + 1) * d.px
	x := doorX*d.px - CastleDoorPx*k - d.camX
	y := baseY - len(castleArt)*k - d.camY
	if x >= d.artW || x+castleArt.width()*k <= 0 {
		return
	}
	d.c.blitArt(castleArt, x, y, k, false, castlePalette(d.s.T, w.Cleared))

	lit := d.s.T.Cast.CastleWindow
	for _, win := range castleWindows[:windowsLit(w)] {
		for _, p := range win.pixels {
			d.c.FillRect(x+p[1]*k, y+p[0]*k, k, k, lit)
		}
	}
}
