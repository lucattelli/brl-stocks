//go:build verification && linux

// Slice 9 (the cursor row and closed rows), increment 1: the cursor row (D121,
// D128, D130), through the real build on a pseudo-terminal read through the
// terminal emulator. The criteria S1.29, S9.6, S9.7, S9.25, S9.26, S9.37,
// S16.13 and S16.18. Written from docs/spec.md and this folder only; the
// helpers of the earlier files are reused. See README.md.
package verification

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// cursorRows returns the tickers of the lines that carry the cursor mark,
// and the line of the first.
func cursorRows(s screen) ([]string, int) {
	var out []string
	y := -1
	for i, l := range s.lines {
		if t := strings.TrimLeft(l, " "); strings.HasPrefix(t, cursorMark) {
			f := strings.Fields(strings.TrimPrefix(t, cursorMark))
			if len(f) > 0 {
				out = append(out, f[0])
			} else {
				out = append(out, "")
			}
			if y < 0 {
				y = i
			}
		}
	}
	return out, y
}

func cursorOn(s screen) string {
	c, _ := cursorRows(s)
	if len(c) != 1 {
		return fmt.Sprintf("(%d marks: %v)", len(c), c)
	}
	return c[0]
}

var cursorGroups = []groupSpec{{"Um", []string{"MSFT", "PETR4"}}, {"Dois", []string{"AAPL", "VALE3"}}}

// keyStep is one key and what it left.
type keyStep struct {
	key     string
	s       screen
	changed bool
}

// S1.29 [view] Given a watchlist with rows, when the view starts, then `▸`
// stands before the first row's ticker and before no other. (D121, D128, D130)
// S9.6 [view] Given the cursor on a row that is not the last, when the down
// arrow or `j` is pressed, then the cursor is on the next row below. (D32,
// D121)
// S9.25 [view] Given a group header between two rows and the cursor on the
// upper row, when the down arrow is pressed, then the cursor is on the lower
// row. (D128)
// S9.26 [view] Given the cursor on the last row, when the down arrow is
// pressed, then nothing changes. (D128)
// S9.7 [view] Given the cursor on a row that is not the first, when the up
// arrow or `k` is pressed, then the cursor is on the next row above. (D32,
// D121)
// S9.37 [view] Given the cursor on the first row, when the up arrow is pressed,
// then nothing changes. (D128)
// S16.18 [view] Given a watchlist with rows, when the view is drawn on a
// terminal, then the cursor row's ticker is bold. (D121)
// Two groups, Um (MSFT, PETR4) and Dois (AAPL, VALE3): the first row is under
// a header. Keys: j, down (over the header Dois), j, down (on the last row),
// k, up (over the header), up, up (on the first row). "Nothing changes":
// the screen watched 2 s after the key (the default interval: no refresh in
// that time).
func TestVerifyCursor_MoveAndMark(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "S1.29, S9.6, S9.7, S9.25, S9.26, S9.37, S16.18 (view)", cfgSpec{groups: cursorGroups}.String())
	all := []string{"MSFT", "PETR4", "AAPL", "VALE3"}
	v := e.openView(nil)
	s0, _ := v.waitStable("every row", 15*time.Second, 400*time.Millisecond, rowsShown(all))
	a0 := v.snapAttrs()
	v.logScreen("SCREEN AT START", s0, nil)
	var steps []keyStep
	for _, k := range []struct {
		name string
		b    func() []byte
	}{
		{"j", func() []byte { return []byte("j") }},
		{"down", func() []byte { return v.arrow('B') }},
		{"j", func() []byte { return []byte("j") }},
		{"down", func() []byte { return v.arrow('B') }},
		{"k", func() []byte { return []byte("k") }},
		{"up", func() []byte { return v.arrow('A') }},
		{"up", func() []byte { return v.arrow('A') }},
		{"up", func() []byte { return v.arrow('A') }},
	} {
		s, ch := v.pressAndSettle(k.b(), k.name)
		v.logScreen("SCREEN AFTER "+k.name, s, nil)
		e.logf("CURSOR     after %s: %s (changed: %v)\n", k.name, cursorOn(s), ch)
		steps = append(steps, keyStep{k.name, s, ch})
	}
	r := v.quit([]byte("q"), "q")
	e.wantExit(result{exit: r.exit}, 0)

	on := func(i int) string { return cursorOn(steps[i].s) }
	crit(e, "S1.29", "at start `▸` before the first row's ticker and no other", func(c *ck) {
		cs, y := cursorRows(s0)
		c.notef("marks %v, line %q", cs, lineAt(s0.lines, y))
		if len(cs) != 1 || cs[0] != "MSFT" {
			c.failf("cursor marks %v, want one, before MSFT", cs)
		}
		if t := strings.TrimLeft(lineAt(s0.lines, y), " "); !strings.HasPrefix(t, cursorMark+" MSFT") {
			c.failf("`▸` does not stand right before MSFT: %q", lineAt(s0.lines, y))
		}
	})
	crit(e, "S9.6", "j and down move the cursor to the next row below", func(c *ck) {
		for i, want := range map[int]string{0: "PETR4", 2: "VALE3"} {
			if on(i) != want {
				c.failf("after %s (#%d): cursor on %s, want %s", steps[i].key, i+1, on(i), want)
			}
		}
	})
	crit(e, "S9.25", "a group header between the rows: down moves to the lower row", func(c *ck) {
		if on(1) != "AAPL" {
			c.failf("after down from PETR4 (header Dois between): cursor on %s, want AAPL", on(1))
		}
	})
	crit(e, "S9.26", "on the last row, down changes nothing", func(c *ck) {
		if steps[3].changed || steps[3].s.trimmed() != steps[2].s.trimmed() {
			c.failf("after down on VALE3 the screen changed; cursor on %s", on(3))
		}
	})
	crit(e, "S9.7", "k and up move the cursor to the next row above", func(c *ck) {
		for i, want := range map[int]string{4: "AAPL", 5: "PETR4", 6: "MSFT"} {
			if on(i) != want {
				c.failf("after %s (#%d): cursor on %s, want %s", steps[i].key, i+1, on(i), want)
			}
		}
	})
	crit(e, "S9.37", "on the first row, up changes nothing", func(c *ck) {
		if steps[7].changed || steps[7].s.trimmed() != steps[6].s.trimmed() {
			c.failf("after up on MSFT the screen changed; cursor on %s", on(7))
		}
	})
	crit(e, "S16.18", "the cursor row's ticker is bold", func(c *ck) {
		_, y := cursorRows(a0.screen)
		xs := a0.textXs(y, 0, "MSFT")
		wantAttr(c, a0, y, xs, attrBold, true, "cursor row MSFT")
		for _, tk := range []string{"PETR4", "AAPL", "VALE3"} {
			yy := tickerLine(a0.lines, tk)
			c.notef("%s ticker: %s", tk, a0.cellsAt(yy, a0.textXs(yy, 0, tk)))
		}
		c.notef("margin: %q", lineAt(a0.lines, y)[:6])
	})
}

// S16.13 [view] Given `NO_COLOR` is set, when the view is drawn, then `▸`
// still stands before the cursor row's ticker. (D116, D121)
// Also recorded: the cursor row's ticker is then not bold (7.3: no styling),
// and j still moves the mark.
func TestVerifyCursor_S16_13_NoColor(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "S16.13 (view)", cfgSpec{groups: cursorGroups}.String())
	v := e.openView([]string{"NO_COLOR=1"})
	v.waitStable("every row", 15*time.Second, 400*time.Millisecond, rowsShown([]string{"MSFT", "PETR4", "AAPL", "VALE3"}))
	s := v.snapAttrs()
	v.logScreen("SCREEN NO_COLOR", s.screen, nil)
	sj, _ := v.pressAndSettle([]byte("j"), "j")
	v.quit([]byte("q"), "q")
	crit(e, "S16.13", "with NO_COLOR, `▸` before the cursor row's ticker", func(c *ck) {
		cs, y := cursorRows(s.screen)
		c.notef("marks %v; line cells %s; after j: %s", cs, s.lineCells(y), cursorOn(sj))
		if len(cs) != 1 || cs[0] != "MSFT" {
			c.failf("cursor marks %v, want one before MSFT", cs)
		}
		if bad := noStyle(s); len(bad) > 0 {
			c.notef("styled cells with NO_COLOR: %v", bad[:min(len(bad), 3)])
		}
	})
}

// Outside the criteria (recorded): the cursor with groups off, after `s`, on a
// not-found row, with one row, with no rows, the help's text, and on a list
// longer than the screen.
func TestVerifyCursor_Observations(t *testing.T) {
	t.Parallel()
	t.Run("groups_off_sort_not_found_help", func(t *testing.T) {
		t.Parallel()
		cfg := cfgSpec{groups: []groupSpec{{"Um", []string{"MSFT", "XXXX9", "PETR4"}}, {"Dois", []string{"AAPL", "VALE3"}}}}
		e := newEnv(t, "outside the criteria: groups off, s, a not-found row, the help", cfg.String())
		e.setSource(state{SymbolStatus: map[string]int{"XXXX9.SA": 404}}, "XXXX9 404")
		v := e.openView(nil)
		v.waitStable("rows", 15*time.Second, 400*time.Millisecond, rowsShown([]string{"MSFT", "PETR4", "AAPL", "VALE3"}))
		var notes []string
		do := func(b []byte, name string) screen {
			s, _ := v.pressAndSettle(b, name)
			notes = append(notes, fmt.Sprintf("after %s: cursor on %s; list %q", name, cursorOn(s), listOrder(s, []string{"MSFT", "XXXX9", "PETR4", "AAPL", "VALE3"})))
			return s
		}
		do([]byte("j"), "j (onto the not-found row?)")
		do([]byte("j"), "j")
		do([]byte("s"), "s (day change)")
		do([]byte("g"), "g (groups off)")
		do([]byte("j"), "j")
		do([]byte("g"), "g (groups on)")
		sh := do([]byte("?"), "?")
		do([]byte("x"), "x")
		v.quit([]byte("q"), "q")
		crit(e, "cursor observations", "recorded", func(c *ck) {
			for _, n := range notes {
				c.notef("%s", n)
			}
			var help []string
			for _, l := range sh.lines {
				if strings.TrimSpace(l) != "" {
					help = append(help, strings.TrimSpace(l))
				}
			}
			c.notef("help: %q", help)
		})
	})
	t.Run("one_row_and_no_rows", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, "outside the criteria: one row; no rows", "tickers = [\"PETR4\"]\n")
		v := e.openView(nil)
		s0, _ := v.waitStable("the row", 15*time.Second, 400*time.Millisecond, rowsShown([]string{"PETR4"}))
		_, chj := v.pressAndSettle([]byte("j"), "j")
		_, chk := v.pressAndSettle([]byte("k"), "k")
		v.quit([]byte("q"), "q")
		writeFile(t, e.cfgPath, "")
		v2 := e.openView(nil)
		s1, _ := v2.waitStable("an empty list", 15*time.Second, 400*time.Millisecond, func(s screen) bool { return strings.Contains(statusLine(s), "sort:") })
		_, chj2 := v2.pressAndSettle([]byte("j"), "j")
		r2 := v2.quit([]byte("q"), "q")
		crit(e, "one row, no rows", "recorded", func(c *ck) {
			c.notef("one row: cursor on %s; j changed %v, k changed %v", cursorOn(s0), chj, chk)
			cs, _ := cursorRows(s1)
			c.notef("no rows: marks %v; body %q; j changed %v; exit %d", cs, viewBody(s1), chj2, r2.exit)
			if len(cs) != 0 {
				c.failf("no rows, yet a cursor mark: %v", cs)
			}
		})
	})
	t.Run("longer_than_the_screen", func(t *testing.T) {
		t.Parallel()
		cfg, _ := scrollConfig()
		all := cfg.all()
		e := newEnv(t, "outside the criteria: the cursor on a list longer than the screen", cfg.String())
		v := e.openViewSized(120, 15, nil)
		v.waitStable("rows", 15*time.Second, 400*time.Millisecond, func(s screen) bool { return rowsShown(all[:2])(s) })
		var notes []string
		for i := 0; i < 12; i++ {
			s := v.quick(func() { v.key([]byte("j"), "j") })
			_, y := cursorRows(s)
			notes = append(notes, fmt.Sprintf("j #%d: cursor on %s at line %d; top %q; status %q", i+1, cursorOn(s), y, screenLineUnder(s, 0), statusLine(s)))
		}
		v.quit([]byte("q"), "q")
		crit(e, "a long list", "recorded: the list scrolls to keep the cursor row in sight", func(c *ck) {
			for _, n := range notes {
				c.notef("%s", n)
			}
		})
	})
}
