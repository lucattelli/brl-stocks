package app_test

// Acceptance tests of slice 9 (the cursor row and closed rows), increment 1:
// the cursor row's mark and its movement (spec 7.3 "Margin and cursor row",
// keys table). Written from docs/spec.md and the view's test boundary before
// the implementation; they reuse the helpers of the earlier acceptance tests.

import (
	"strings"
	"testing"

	"github.com/lucattelli/brl-stocks/internal/deps"
)

// ---------------------------------------------------------------------------
// Helpers of this increment
// ---------------------------------------------------------------------------

// cursorCase is a watchlist with its rows in the order they are drawn at
// start (file order): the criterion's own, 20 tickers (QR1), and 20 tickers
// in two groups.
type cursorCase struct {
	name, config string
	rows         []string
}

var cursorCases = []cursorCase{
	{"criterion", plainConfig, []string{"PETR4", "VALE3", "AAPL"}},
	{"20 tickers", twentyConfig(), twentyTickers()},
	{"20 tickers in two groups", groupedConfig(), twentyTickers()},
}

func (c cursorCase) open(t *testing.T, env map[string]string) (*viewRun, drawn) {
	t.Helper()
	w := newWorld(t, bothOpen, c.config)
	loadTwenty(w.src, w.now)
	v := openView(t, w, viewOpts{env: env})
	d := v.settled()
	t.Logf("frame:\n%s", d.text())
	return v, d
}

// marked lists the lines of the frame that hold `▸`, as the word after it
// (or "" when none follows).
func marked(f string) []string {
	var got []string
	for _, l := range lines(f) {
		if !strings.Contains(l, "▸") {
			continue
		}
		fs := strings.Fields(l)
		w := ""
		for i, x := range fs {
			if x == "▸" && i+1 < len(fs) {
				w = fs[i+1]
			}
		}
		got = append(got, w)
	}
	return got
}

// cursorOn is the ticker of the one cursor row: the line whose first word is
// `▸`, followed by the ticker.
func cursorOn(t *testing.T, f string) string {
	t.Helper()
	var got []string
	for _, l := range lines(f) {
		if fs := strings.Fields(l); len(fs) > 1 && fs[0] == "▸" {
			got = append(got, fs[1])
		}
	}
	if len(got) != 1 {
		t.Fatalf("%d lines start with the cursor mark ▸ (%v), want one:\n%s", len(got), got, f)
	}
	return got[0]
}

// press sends the key n times and returns the idle frame after them.
func (r *viewRun) press(key string, n int) drawn {
	r.t.Helper()
	for i := 0; i < n; i++ {
		r.send(key)
	}
	return r.settled()
}

// ---------------------------------------------------------------------------
// S1 - The cursor row
// ---------------------------------------------------------------------------

// S1.29 [view] Given a watchlist with rows, when the view starts, then `▸`
// stands before the first row's ticker and before no other. (D121, D128,
// D130)
func TestS1_29_View_CursorStartsOnTheFirstRow(t *testing.T) {
	for _, c := range cursorCases {
		t.Run(c.name, func(t *testing.T) {
			_, d := c.open(t, nil)
			if got := marked(d.text()); len(got) != 1 || got[0] != c.rows[0] {
				t.Errorf("`▸` stands before %v, want before %s alone:\n%s", got, c.rows[0], d.text())
			}
			if got := cursorOn(t, d.text()); got != c.rows[0] {
				t.Errorf("the cursor row is %s, want the first row %s", got, c.rows[0])
			}
		})
	}
}

// ---------------------------------------------------------------------------
// S9 - Moving the cursor
// ---------------------------------------------------------------------------

// S9.6 [view] Given the cursor on a row that is not the last, when the down
// arrow or `j` is pressed, then the cursor is on the next row below. (D32,
// D121)
func TestS9_6_View_DownOrJMovesTheCursorDown(t *testing.T) {
	for _, key := range []string{deps.KeyDown, "j"} {
		for _, c := range cursorCases {
			t.Run(key+" "+c.name, func(t *testing.T) {
				// Given: the cursor on the first row, then on the second
				v, d := c.open(t, nil)
				for at := 0; at < 2 && at+1 < len(c.rows); at++ {
					if got := cursorOn(t, d.text()); got != c.rows[at] {
						t.Fatalf("given not established: the cursor is on %s, want %s", got, c.rows[at])
					}

					// When
					d = v.press(key, 1)

					// Then
					if got := cursorOn(t, d.text()); got != c.rows[at+1] {
						t.Errorf("after %q the cursor is on %s, want the next row below, %s:\n%s", key, got, c.rows[at+1], d.text())
						return
					}
				}
			})
		}
	}
}

// S9.7 [view] Given the cursor on a row that is not the first, when the up
// arrow or `k` is pressed, then the cursor is on the next row above. (D32,
// D121)
func TestS9_7_View_UpOrKMovesTheCursorUp(t *testing.T) {
	for _, key := range []string{deps.KeyUp, "k"} {
		for _, c := range cursorCases {
			t.Run(key+" "+c.name, func(t *testing.T) {
				// Given: the cursor on the third row
				v, _ := c.open(t, nil)
				d := v.press(deps.KeyDown, 2)
				if got := cursorOn(t, d.text()); got != c.rows[2] {
					t.Fatalf("given not established: two down arrows put the cursor on %s, want %s", got, c.rows[2])
				}

				// When
				d = v.press(key, 1)

				// Then
				if got := cursorOn(t, d.text()); got != c.rows[1] {
					t.Errorf("after %q the cursor is on %s, want the next row above, %s:\n%s", key, got, c.rows[1], d.text())
				}
			})
		}
	}
}

// S9.25 [view] Given a group header between two rows and the cursor on the
// upper row, when the down arrow is pressed, then the cursor is on the lower
// row. (D128)
func TestS9_25_View_CursorPassesOverAGroupHeader(t *testing.T) {
	for _, c := range []struct {
		name, config string
		upper, lower string
		header       string
		toUpper      int
	}{
		{"criterion", groupsUSFirst, "MSFT", "VALE3", "Brasil", 1},
		{"20 tickers in two groups", groupedConfig(), "SUZB3", "AAPL", "US", 9},
	} {
		t.Run(c.name, func(t *testing.T) {
			// Given
			cc := cursorCase{c.name, c.config, nil}
			v, _ := cc.open(t, nil)
			d := v.press(deps.KeyDown, c.toUpper)
			f := d.text()
			if got := cursorOn(t, f); got != c.upper {
				t.Fatalf("given not established: the cursor is on %s, want %s", got, c.upper)
			}
			if u, h, l := rowAt(t, f, c.upper), groupHeaderAt(t, f, c.header), rowAt(t, f, c.lower); !(u < h && h < l) {
				t.Fatalf("given not established: the header %s (line %d) is not between %s (line %d) and %s (line %d):\n%s", c.header, h, c.upper, u, c.lower, l, f)
			}

			// When
			d = v.press(deps.KeyDown, 1)

			// Then
			if got := cursorOn(t, d.text()); got != c.lower {
				t.Errorf("the cursor is on %s, want %s, the row under the header %s:\n%s", got, c.lower, c.header, d.text())
			}
		})
	}
}

// S9.26 [view] Given the cursor on the last row, when the down arrow is
// pressed, then nothing changes. (D128)
func TestS9_26_View_DownOnTheLastRowDoesNothing(t *testing.T) {
	for _, c := range cursorCases {
		t.Run(c.name, func(t *testing.T) {
			// Given
			v, _ := c.open(t, nil)
			before := v.press(deps.KeyDown, len(c.rows)-1)
			if got := cursorOn(t, before.text()); got != c.rows[len(c.rows)-1] {
				t.Fatalf("given not established: %d down arrows put the cursor on %s, want the last row %s", len(c.rows)-1, got, c.rows[len(c.rows)-1])
			}
			requests := v.src.total()

			// When
			after := v.press(deps.KeyDown, 1)

			// Then
			if after.raw() != before.raw() {
				t.Errorf("the screen changed on the down arrow at the last row.\nbefore:\n%s\nafter:\n%s", before.text(), after.text())
			}
			if n := v.src.total() - requests; n != 0 {
				t.Errorf("the down arrow sent %d requests", n)
			}
		})
	}
}

// S9.37 [view] Given the cursor on the first row, when the up arrow is
// pressed, then nothing changes. (D128)
func TestS9_37_View_UpOnTheFirstRowDoesNothing(t *testing.T) {
	for _, c := range cursorCases {
		t.Run(c.name, func(t *testing.T) {
			// Given
			v, before := c.open(t, nil)
			if got := cursorOn(t, before.text()); got != c.rows[0] {
				t.Fatalf("given not established: the cursor is on %s, want the first row %s", got, c.rows[0])
			}
			requests := v.src.total()

			// When
			after := v.press(deps.KeyUp, 1)

			// Then
			if after.raw() != before.raw() {
				t.Errorf("the screen changed on the up arrow at the first row.\nbefore:\n%s\nafter:\n%s", before.text(), after.text())
			}
			if n := v.src.total() - requests; n != 0 {
				t.Errorf("the up arrow sent %d requests", n)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// S16 - The cursor row's styling
// ---------------------------------------------------------------------------

// S16.13 [view] Given `NO_COLOR` is set, when the view is drawn, then `▸`
// still stands before the cursor row's ticker. (D116, D121)
func TestS16_13_View_CursorMarkWithoutColour(t *testing.T) {
	for _, c := range cursorCases {
		t.Run(c.name, func(t *testing.T) {
			// Given
			v, d := c.open(t, map[string]string{"NO_COLOR": "1"})
			if strings.Contains(d.raw(), "\x1b[") {
				t.Fatalf("given not established: the frame holds SGR codes with NO_COLOR set")
			}

			// Then: at start, and after the cursor moves
			if got := cursorOn(t, d.text()); got != c.rows[0] {
				t.Errorf("`▸` stands before %s, want the cursor row %s", got, c.rows[0])
			}
			d = v.press(deps.KeyDown, 1)
			if got := cursorOn(t, d.text()); got != c.rows[1] {
				t.Errorf("after the down arrow `▸` stands before %s, want the cursor row %s", got, c.rows[1])
			}
		})
	}
}

// assertCursorTickerBold: the ticker of the cursor row is bold.
func assertCursorTickerBold(t *testing.T, d drawn, ticker string) {
	t.Helper()
	i := rowAt(t, d.text(), ticker)
	cs := styledLines(d.raw(), false)[i]
	for _, cl := range cellsAfter(t, cs, "▸", ticker) {
		if !cl.codes["1"] {
			t.Errorf("the cursor row's ticker %s is not all bold: %q is not, in %q", ticker, string(cl.r), d.f.Lines[i])
			return
		}
	}
}

// S16.18 [view] Given a watchlist with rows, when the view is drawn on a
// terminal, then the cursor row's ticker is bold. (D121)
func TestS16_18_View_CursorTickerIsBold(t *testing.T) {
	for _, c := range cursorCases {
		t.Run(c.name, func(t *testing.T) {
			// Given
			v, d := c.open(t, nil)
			onATerminal(t, d)

			// Then: at start, and after the cursor moves
			assertCursorTickerBold(t, d, cursorOn(t, d.text()))
			d = v.press(deps.KeyDown, 1)
			assertCursorTickerBold(t, d, cursorOn(t, d.text()))
		})
	}
}

// S16.3 [view, print] Given `NO_COLOR` is set, when the view or the one-shot
// output is drawn, then it contains no colour codes and no bold, dim or
// reverse text. (D25, D116)
// Shown with the cursor row, whose ticker is bold on a terminal.
func TestS16_3_Cursor_NoColorMeansNoBoldCursorTicker(t *testing.T) {
	for _, c := range cursorCases {
		t.Run(c.name, func(t *testing.T) {
			// Given established: without NO_COLOR the cursor row's ticker is
			// bold
			_, on := c.open(t, nil)
			i := rowAt(t, on.text(), c.rows[0])
			bold := false
			for _, cl := range cellsAfter(t, styledLines(on.raw(), false)[i], "▸", c.rows[0]) {
				bold = bold || cl.codes["1"]
			}
			if !bold {
				t.Fatalf("given not established: without NO_COLOR the cursor row's ticker is not bold: %q", on.f.Lines[i])
			}

			// When
			v, d := c.open(t, map[string]string{"NO_COLOR": "1"})
			moved := v.press(deps.KeyDown, 1)

			// Then
			for n, f := range []drawn{d, moved} {
				if cursorOn(t, f.text()) == "" {
					t.Fatalf("no cursor row in frame %d", n)
				}
				if codes := styleCodes(f.raw()); len(codes) > 0 {
					t.Errorf("frame %d holds the codes %v with NO_COLOR set:\n%q", n, codes, f.raw())
				}
			}
		})
	}
}
