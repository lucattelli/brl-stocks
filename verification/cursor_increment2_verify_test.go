//go:build verification && linux

// Slice 9 (the cursor row and closed rows), increments 2 and 3: the scrolling
// list (S1.30, S2.4, S9.20, S9.32) and the cursor staying on its ticker (S9.27,
// S9.35, S9.36, S9.38, S9.39), through the real build on a pseudo-terminal
// read through the terminal emulator. Written from docs/spec.md and this
// folder only; the helpers of the earlier files are reused. See README.md.
package verification

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// heightFor resizes the view (120 columns) until exactly n of the tickers'
// rows are on screen, and returns that height (0 when none gives n).
func (v *view) heightFor(n int, tks []string) (int, screen) {
	for h := 8; h <= 40; h++ {
		h := h
		s := v.quick(func() { v.resize(120, h) })
		if visibleOf(s, tks) == n {
			v.logScreen(fmt.Sprintf("SCREEN 120x%d: room for %d rows", h, n), s, nil)
			return h, s
		}
	}
	return 0, screen{}
}

// rangeOf is the status line's row range part.
func rangeOf(s screen) string {
	for _, p := range statusParts(statusLine(s)) {
		if partKind(p) == "range" {
			return p
		}
	}
	return ""
}

// S1.30 [view] Given more rows than fit the screen and the cursor on the last
// row on screen, when the down arrow is pressed, then the cursor row is on
// screen. (D121)
// S2.4 [view] Given more rows than fit the screen, when the cursor moves down
// until the list scrolls, then the summary line stays in place. (D11)
// S9.20 [view] Given a config with 18 tickers and no group, on a screen with
// room for 16 of them, when the cursor is moved to the last row, then the
// status line shows `rows 3–18 of 18 ↑`. (D121, D127)
// S9.32 [view] Given a config with 18 tickers and no group, on a screen with
// room for 10 of them, when the cursor is moved down to the 14th row, then the
// row range in the status line ends with `↑↓`. (D127, D130)
// The heights with room for 16 and for 10 rows are found by resizing the view
// and counting the rows on screen; then the view is started at that height.
func TestVerifyCursor2_ScrollingList(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "S1.30, S2.4, S9.20, S9.32 (view)", cfgSpec{top: eighteen}.String())
	probe := e.openView(nil)
	probe.waitStable("all 18 rows", 15*time.Second, 400*time.Millisecond, rowsShown(eighteen))
	h16, _ := probe.heightFor(16, eighteen)
	h10, _ := probe.heightFor(10, eighteen)
	probe.quit([]byte("q"), "q")
	e.logf("OBSERVED   room for 16 rows at 120x%d, for 10 at 120x%d\n", h16, h10)
	if h16 == 0 || h10 == 0 {
		e.failf("no height gave room for 16 (%d) or 10 (%d) rows", h16, h10)
		return
	}

	v := e.openViewSized(120, h16, nil)
	s0, _ := v.waitStable("the first 16 rows", 15*time.Second, 400*time.Millisecond, func(s screen) bool {
		return visibleOf(s, eighteen) == 16 && rowsShown(eighteen[:16])(s)
	})
	v.logScreen("SCREEN AT START", s0, nil)
	var path []screen
	for i := 0; i < 15; i++ { // to the 16th row, the last on screen
		path = append(path, v.quick(func() { v.key([]byte("j"), "j") }))
	}
	atLast := path[len(path)-1]
	down, _ := v.pressAndSettle(v.arrow('B'), "down (from the last row on screen)")
	v.logScreen("SCREEN AFTER down FROM THE LAST ROW ON SCREEN", down, nil)
	path = append(path, down)
	end, _ := v.pressAndSettle([]byte("j"), "j (to the 18th row)")
	v.logScreen("SCREEN WITH THE CURSOR ON THE LAST ROW", end, nil)
	path = append(path, end)
	v.quit([]byte("q"), "q")

	v2 := e.openViewSized(120, h10, nil)
	v2.waitStable("the first 10 rows", 15*time.Second, 400*time.Millisecond, func(s screen) bool { return visibleOf(s, eighteen) == 10 })
	var s14 screen
	for i := 0; i < 13; i++ {
		s14 = v2.quick(func() { v2.key([]byte("j"), "j") })
	}
	v2.logScreen("SCREEN WITH THE CURSOR ON THE 14TH ROW", s14, nil)
	v2.quit([]byte("q"), "q")

	crit(e, "S1.30", "the cursor on the last row on screen, down: the cursor row on screen", func(c *ck) {
		c.notef("before: cursor on %s, range %q; after down: cursor on %s, range %q", cursorOn(atLast), rangeOf(atLast), cursorOn(down), rangeOf(down))
		if cursorOn(atLast) != eighteen[15] {
			c.failf("set-up: the cursor is on %s, want %s (the 16th row)", cursorOn(atLast), eighteen[15])
		}
		if cursorOn(down) != eighteen[16] {
			c.failf("after down the cursor is on %s, want %s, on screen", cursorOn(down), eighteen[16])
		}
	})
	crit(e, "S2.4", "the summary line stays in place while the cursor moves the list", func(c *ck) {
		want := s0.lines[0]
		for i, s := range path {
			if s.lines[0] != want {
				c.failf("after key %d (cursor on %s) the first line is %q, want %q", i+1, cursorOn(s), s.lines[0], want)
				return
			}
		}
		if rangeOf(end) == rangeOf(s0) {
			c.failf("set-up: the list never scrolled (range %q)", rangeOf(end))
		}
	})
	crit(e, "S9.20", "room for 16, the cursor on the last row: `rows 3–18 of 18 ↑`", func(c *ck) {
		c.notef("cursor on %s; status %q", cursorOn(end), statusLine(end))
		if cursorOn(end) != eighteen[17] || rangeOf(end) != "rows 3–18 of 18 ↑" {
			c.failf("cursor on %s, range %q; want %s and `rows 3–18 of 18 ↑`", cursorOn(end), rangeOf(end), eighteen[17])
		}
	})
	crit(e, "S9.32", "room for 10, the cursor on the 14th row: the range ends with `↑↓`", func(c *ck) {
		c.notef("cursor on %s; status %q", cursorOn(s14), statusLine(s14))
		if cursorOn(s14) != eighteen[13] {
			c.failf("set-up: cursor on %s, want %s", cursorOn(s14), eighteen[13])
		}
		if !strings.HasSuffix(rangeOf(s14), "↑↓") {
			c.failf("range %q does not end with `↑↓`", rangeOf(s14))
		}
	})
}

// The watchlist of increment 3: Um (PETR4, MSFT) and Dois (AAPL, VALE3); AAPL
// the third row in file order. Day change: PETR4 +0.81%, MSFT +0.40%, VALE3
// 0.00%, AAPL -0.48%.
const cursorTickerCfg = `refresh_seconds = 10

[[group]]
name = "Um"
tickers = ["PETR4", "MSFT"]

[[group]]
name = "Dois"
tickers = ["AAPL", "VALE3"]
`

var cursorTickerAll = []string{"PETR4", "MSFT", "AAPL", "VALE3"}

// toAAPL opens the view and moves the cursor to AAPL (two `j`).
func (e *env) toAAPL() (*view, screen) {
	e.t.Helper()
	v := e.openView(nil)
	v.waitStable("every row", 15*time.Second, 400*time.Millisecond, rowsShown(cursorTickerAll))
	v.pressAndSettle([]byte("j"), "j")
	s, _ := v.pressAndSettle([]byte("j"), "j")
	v.logScreen("SCREEN WITH THE CURSOR ON AAPL", s, nil)
	return v, s
}

// S9.27 [view] Given the cursor on the row of `AAPL` in file order, when `s` is
// pressed, then the cursor is on the row of `AAPL`. (D128)
// S9.35 [view] Given the cursor on the row of `AAPL`, when `g` is pressed, then
// the cursor is on the row of `AAPL`. (D128)
// S9.36 [view] Given the cursor on the row of `AAPL`, which is not the first
// row, when the config file is saved without `AAPL`, then the cursor is on the
// first row. (D128)
// S9.38 [view] Given the cursor on the row of `AAPL`, when the config file is
// saved with one more ticker above `AAPL`, then the cursor is on the row of
// `AAPL`. (D128)
// S9.39 [view] Given the order by day change and the cursor on the row of
// `AAPL`, when a refresh changes the order of the rows, then the cursor is on
// the row of `AAPL`. (D128)
// S9.39: interval 10 s; the stand-in raises AAPL to +5.6% before the next
// refresh, which moves AAPL to the top of its group. Outside the criteria
// (recorded): the config saved with AAPL moved to the other group, and a
// refresh that reorders while groups are off.
func TestVerifyCursor2_StaysOnTicker(t *testing.T) {
	t.Parallel()
	t.Run("s_and_g", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, "S9.27, S9.35 (view)", cursorTickerCfg)
		v, s0 := e.toAAPL()
		ss, _ := v.pressAndSettle([]byte("s"), "s")
		v.logScreen("SCREEN AFTER s", ss, nil)
		sg, _ := v.pressAndSettle([]byte("g"), "g")
		v.logScreen("SCREEN AFTER g", sg, nil)
		v.quit([]byte("q"), "q")
		crit(e, "S9.27", "s: the cursor stays on AAPL", func(c *ck) {
			c.notef("before: %s (%q); after s: %s (%q)", cursorOn(s0), listOrder(s0, cursorTickerAll), cursorOn(ss), listOrder(ss, cursorTickerAll))
			if cursorOn(s0) != "AAPL" || cursorOn(ss) != "AAPL" {
				c.failf("cursor before %s, after s %s; want AAPL", cursorOn(s0), cursorOn(ss))
			}
		})
		crit(e, "S9.35", "g: the cursor stays on AAPL", func(c *ck) {
			c.notef("after g: %s (%q)", cursorOn(sg), listOrder(sg, cursorTickerAll))
			if cursorOn(sg) != "AAPL" {
				c.failf("cursor after g on %s, want AAPL", cursorOn(sg))
			}
		})
	})
	t.Run("config_saves", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, "S9.36, S9.38 (view), and AAPL moved to the other group", cursorTickerCfg)
		v, _ := e.toAAPL()
		more := strings.Replace(cursorTickerCfg, `["AAPL", "VALE3"]`, `["ITUB4", "AAPL", "VALE3"]`, 1)
		at := v.saveCfg(e.cfgPath, more, "ITUB4 above AAPL")
		s38, _, _ := v.after(at, "ITUB4's row", func(s screen) bool { return len(s.rowLines("ITUB4")) == 1 })
		s38, _ = v.waitStable("settled", 5*time.Second, 300*time.Millisecond, func(screen) bool { return true })
		moved := strings.Replace(strings.Replace(more, `["PETR4", "MSFT"]`, `["PETR4", "AAPL", "MSFT"]`, 1), `["ITUB4", "AAPL", "VALE3"]`, `["ITUB4", "VALE3"]`, 1)
		at = v.saveCfg(e.cfgPath, moved, "AAPL moved to the group Um")
		sMoved, _, _ := v.after(at, "AAPL in Um", func(s screen) bool {
			return listOrder(s, append(cursorTickerAll, "ITUB4")) == "PETR4 AAPL MSFT ITUB4 VALE3"
		})
		sMoved, _ = v.waitStable("settled", 5*time.Second, 300*time.Millisecond, func(screen) bool { return true })
		without := strings.Replace(moved, `["PETR4", "AAPL", "MSFT"]`, `["PETR4", "MSFT"]`, 1)
		at = v.saveCfg(e.cfgPath, without, "AAPL removed")
		s36, _, _ := v.after(at, "no AAPL row", noRow("AAPL"))
		s36, _ = v.waitStable("settled", 5*time.Second, 300*time.Millisecond, func(screen) bool { return true })
		v.quit([]byte("q"), "q")
		crit(e, "S9.38", "a ticker added above AAPL: the cursor stays on AAPL", func(c *ck) {
			c.notef("after the save: cursor on %s; list %q", cursorOn(s38), listOrder(s38, append(cursorTickerAll, "ITUB4")))
			if cursorOn(s38) != "AAPL" {
				c.failf("cursor on %s, want AAPL", cursorOn(s38))
			}
		})
		crit(e, "observed: AAPL moved to the other group", "recorded", func(c *ck) {
			c.notef("cursor on %s; list %q", cursorOn(sMoved), listOrder(sMoved, append(cursorTickerAll, "ITUB4")))
		})
		crit(e, "S9.36", "AAPL removed: the cursor on the first row", func(c *ck) {
			c.notef("after the save: cursor on %s; list %q", cursorOn(s36), listOrder(s36, append(cursorTickerAll, "ITUB4")))
			if cursorOn(s36) != "PETR4" {
				c.failf("cursor on %s, want the first row PETR4", cursorOn(s36))
			}
		})
	})
	t.Run("refresh_reorders", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, "S9.39 (view), and a reorder with groups off", cursorTickerCfg)
		v, _ := e.toAAPL()
		v.pressAndSettle([]byte("s"), "s (day change)")
		s0 := v.snap()
		t0 := time.Now()
		e.setSource(state{Quotes: map[string]override{"AAPL": {Price: fp(244)}}}, "AAPL 244.00 (+5.6%)")
		s1, ok := v.waitFor("AAPL first in Dois", 15*time.Second, func(s screen) bool {
			return strings.Contains(lineAt(s.lines, tickerLine(s.lines, "AAPL")), "244.00")
		})
		s1, _ = v.waitStable("settled", 5*time.Second, 300*time.Millisecond, func(screen) bool { return true })
		v.logScreen("SCREEN AFTER THE REFRESH", s1, nil)
		// Groups off, then a refresh that moves AAPL to the bottom.
		v.pressAndSettle([]byte("g"), "g (groups off)")
		e.setSource(state{Quotes: map[string]override{"AAPL": {Price: fp(200)}}}, "AAPL 200.00 (-13%)")
		s2, _ := v.waitFor("AAPL at 200.00", 15*time.Second, func(s screen) bool {
			return strings.Contains(lineAt(s.lines, tickerLine(s.lines, "AAPL")), "200.00")
		})
		s2, _ = v.waitStable("settled", 5*time.Second, 300*time.Millisecond, func(screen) bool { return true })
		v.logScreen("SCREEN AFTER THE SECOND REFRESH (groups off)", s2, nil)
		v.quit([]byte("q"), "q")
		crit(e, "S9.39", "by day change, a refresh changes the order: the cursor stays on AAPL", func(c *ck) {
			c.notef("before (%s): cursor on %s, list %q; after the refresh (%s later): cursor on %s, list %q",
				"day change", cursorOn(s0), listOrder(s0, cursorTickerAll), time.Since(t0).Round(time.Second), cursorOn(s1), listOrder(s1, cursorTickerAll))
			if !ok || listOrder(s1, cursorTickerAll) == listOrder(s0, cursorTickerAll) {
				c.failf("set-up: the refresh did not change the order (%q)", listOrder(s1, cursorTickerAll))
			}
			if cursorOn(s0) != "AAPL" || cursorOn(s1) != "AAPL" {
				c.failf("cursor before %s, after %s; want AAPL", cursorOn(s0), cursorOn(s1))
			}
		})
		crit(e, "observed: reorder with groups off", "recorded", func(c *ck) {
			c.notef("groups off, AAPL dropped: cursor on %s, list %q", cursorOn(s2), listOrder(s2, cursorTickerAll))
		})
	})
}

// Outside the criteria (recorded): the cursor at the last row of a long list
// after a resize to a shorter screen, and 20 tickers.
func TestVerifyCursor2_Observations(t *testing.T) {
	t.Parallel()
	tks := append(append([]string(nil), eighteen...), "KO", "PEP")
	e := newEnv(t, "outside the criteria: a resize with the cursor at the last row; 20 tickers", cfgSpec{top: tks}.String())
	v := e.openView(nil)
	v.waitStable("all 20 rows", 15*time.Second, 400*time.Millisecond, rowsShown(tks))
	var s screen
	for i := 0; i < 19; i++ {
		s = v.quick(func() { v.key([]byte("j"), "j") })
	}
	var notes []string
	notes = append(notes, fmt.Sprintf("120x40: cursor on %s; status %q", cursorOn(s), statusLine(s)))
	for _, h := range []int{20, 12, 8} {
		h := h
		s = v.quick(func() { v.resize(120, h) })
		v.logScreen(fmt.Sprintf("SCREEN 120x%d", h), s, nil)
		notes = append(notes, fmt.Sprintf("120x%d: cursor on %s (on screen: %v); status %q", h, cursorOn(s), tickerLine(s.lines, "PEP") >= 0, statusLine(s)))
	}
	v.quit([]byte("q"), "q")
	crit(e, "resize with the cursor on the last row", "recorded; the cursor row stays on screen", func(c *ck) {
		for _, n := range notes {
			c.notef("%s", n)
		}
		if cursorOn(s) != "PEP" {
			c.failf("after the resize to 8 lines the cursor is on %s, want PEP on screen", cursorOn(s))
		}
	})
}
