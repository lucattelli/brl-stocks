//go:build verification && linux

// Slice 8 (columns and width), increment 2: the range bar, through the real
// build, on the view (a pseudo-terminal read through the terminal emulator)
// and in `print` (a pipe and a pseudo-terminal). The criteria S1.18, S1.19,
// S1.22 to S1.25, S1.34 to S1.36 and S13.26. Written from docs/spec.md and this
// folder only; the helpers of the earlier files are reused. See README.md.
package verification

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// barCase is one row of the bar's watchlist: day low, day high and last price
// set at the stand-in, and the bar 7.3 wants (empty: no bar).
type barCase struct {
	tk, id          string
	low, high, last float64
	want            string
	low1, high1     string // the low and the high as the row shows them
}

var barCases = []barCase{
	{"GOOG", "S1.22", 10, 20, 20, "├─────●┤", "10.00", "20.00"},
	{"AMZN", "S1.23", 10, 20, 14, "├──●───┤", "10.00", "20.00"},
	{"NVDA", "S1.24", 10, 10, 10, "├──●───┤", "10.00", "10.00"},
	{"META", "S1.35", 10, 20, 11, "├─●────┤", "10.00", "20.00"},
	{"TSLA", "S1.36", 10, 20, 21, "├─────●┤", "10.00", "20.00"},
	{"NFLX", "S13.26", 10, 20, 10, "├●─────┤", "10.00", "20.00"},
	// Outside the criteria: below the range, a day low of zero, a large price.
	{"KO", "below the range", 10, 20, 9, "├●─────┤", "10.00", "20.00"},
	{"PEP", "a day low of zero", 0, 10, 5, "├───●──┤", "0.00", "10.00"},
	{"BBDC4", "a large price", 12000, 12500, 12345.67, "├───●──┤", "12.000,00", "12.500,00"},
}

var barTickers = func() []string {
	var out []string
	for _, b := range barCases {
		out = append(out, b.tk)
	}
	return append(out, "XXXX9")
}()

func barSource(e *env) {
	q := map[string]override{}
	for _, b := range barCases {
		q[symOf(b.tk)] = override{Price: fp(b.last), PrevClose: fp(b.last - 0.5), Low: fp(b.low), High: fp(b.high)}
	}
	e.setSource(state{Quotes: q, SymbolStatus: map[string]int{"XXXX9.SA": 404}}, "day low, high and last price per row; XXXX9 404")
}

func barReady(s screen) bool {
	return rowsShown(barTickers[:len(barTickers)-1])(s) && strings.Contains(lineAt(s.lines, tickerLine(s.lines, "XXXX9")), "not found")
}

// rowBar reads the words between the percent and the time: the low, the bar
// and the high.
func rowBar(line, tk string) (low, bar, high string, ok bool) {
	p, okp := parseRow(unmark(line), tk)
	if !okp {
		return "", "", "", false
	}
	pct := -1
	for i, f := range p.rest {
		if strings.HasSuffix(f, "%") {
			pct = i
			break
		}
	}
	if pct < 0 || pct+2 >= len(p.rest) {
		return "", "", "", false
	}
	return p.rest[pct+1], p.bar, p.rest[pct+2], true
}

// wantBars asserts each case's low, bar and high in a list of lines.
func wantBars(c *ck, ls []string, cases []barCase) {
	c.t.Helper()
	for _, b := range cases {
		l := lineAt(ls, tickerLine(ls, b.tk))
		low, bar, high, ok := rowBar(l, b.tk)
		c.notef("%s (%v/%v/%v): %q", b.tk, b.low, b.high, b.last, l)
		if !ok || bar != b.want || low != b.low1 || high != b.high1 {
			c.failf("%s: low %q, bar %q, high %q; want %q %q %q", b.tk, low, bar, high, b.low1, b.want, b.high1)
		}
	}
}

func casesOf(ids ...string) []barCase {
	var out []barCase
	for _, b := range barCases {
		for _, id := range ids {
			if b.id == id {
				out = append(out, b)
			}
		}
	}
	return out
}

func noBar(c *ck, ls []string, tk string) {
	c.t.Helper()
	l := lineAt(ls, tickerLine(ls, tk))
	c.notef("%s: %q", tk, l)
	if strings.ContainsAny(l, "├┤●") {
		c.failf("%s: a range bar in %q", tk, l)
	}
}

// S1.22 [view, print] Given a row with day low 10.00, day high 20.00 and last
// price 20.00, when the row is drawn at full width, then `├─────●┤` stands
// between the low and the high. (D115, D119, D124)
// S1.23 [view, print] ... last price 14.00 ... the range bar reads `├──●───┤`.
// (D124, D130)
// S1.24 [view, print] Given a row whose day low, day high and last price are
// all 10.00, when the row is drawn at full width, then the range bar reads
// `├──●───┤`. (D124)
// S1.25 [view, print] Given a not-found row, when the row is drawn at full
// width, then it has no range bar. (D130)
// S1.35 [view, print] ... last price 11.00 ... `├─●────┤`. (D130)
// S1.36 [view, print] ... last price 21.00 ... `├─────●┤`. (D130)
// S1.34 [view] Given a row with a quote, when it is drawn on a terminal at full
// width, then its range bar has no colour. (D124)
// S13.26 [print] Given a US row with day low 10.00, day high 20.00 and last
// price 10.00, when `brl-stocks print` is run, then the row shows `├●─────┤`
// between `10.00` and `20.00`. (D115, D119)
// One watchlist on the view at 160 columns ("full width"), `print` through a
// pipe and `print` on a terminal. Outside the criteria, asserted as 7.3 states
// it: a last price below the range takes the first position; recorded: a day
// low of zero and a large price, and the bar's column in every row.
func TestVerifyColumns2_RangeBar(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "S1.22 to S1.25, S1.34 to S1.36, S13.26 (view and print)", cfgSpec{top: barTickers}.String())
	barSource(e)
	v := e.openViewSized(160, 30, nil)
	v.waitStable("every row", 15*time.Second, 400*time.Millisecond, barReady)
	s := v.snapAttrs()
	v.logScreen("SCREEN 160x30", s.screen, nil)
	r := v.quit([]byte("q"), "q")
	e.wantExit(result{exit: r.exit}, 0)
	p := e.run("print")
	e.wantExit(p, 0)
	pt, _, ps := e.ttyPrint(160, 30, nil, "print")
	e.wantExit(pt, 0)
	surfaces := []struct {
		name string
		ls   []string
	}{{"view", s.lines}, {"print (pipe)", lines(p.stdout)}, {"print (terminal)", lines(pt.stdout)}}

	for _, id := range []string{"S1.22", "S1.23", "S1.24", "S1.35", "S1.36"} {
		id := id
		crit(e, id, "the range bar at full width, view and print", func(c *ck) {
			for _, sf := range surfaces {
				c.notef("on %s:", sf.name)
				wantBars(c, sf.ls, casesOf(id))
			}
		})
	}
	crit(e, "S13.26", "print: `├●─────┤` between `10.00` and `20.00`", func(c *ck) {
		for _, sf := range surfaces[1:] {
			wantBars(c, sf.ls, casesOf("S13.26"))
		}
	})
	crit(e, "S1.25", "a not-found row has no range bar, view and print", func(c *ck) {
		for _, sf := range surfaces {
			noBar(c, sf.ls, "XXXX9")
		}
	})
	crit(e, "S1.34", "on a terminal the range bar has no colour", func(c *ck) {
		for _, b := range barCases {
			y := tickerLine(s.lines, b.tk)
			_, bar, _, ok := rowBar(lineAt(s.lines, y), b.tk)
			if !ok {
				c.failf("%s: no bar", b.tk)
				continue
			}
			xs := s.span(y, 0, bar)
			for _, x := range xs {
				if s.cells[y][x].fg != nil || s.cells[y][x].bg != nil {
					c.failf("%s: bar cell %q has colour fg=%s bg=%s", b.tk, s.cells[y][x].content, fmtColor(s.cells[y][x].fg), fmtColor(s.cells[y][x].bg))
					break
				}
			}
			if b.tk == "GOOG" {
				c.notef("GOOG bar cells: %s", s.cellsAt(y, xs))
			}
		}
		// The same on `print` on a terminal.
		for _, b := range casesOf("S13.26") {
			y := tickerLine(ps.lines, b.tk)
			for _, x := range ps.span(y, 0, b.want) {
				if ps.cells[y][x].fg != nil {
					c.failf("print on a terminal: %s bar cell %q has colour", b.tk, ps.cells[y][x].content)
				}
			}
		}
	})
	crit(e, "observed: below the range, low of zero, large price, column", "below the range takes the first position (7.3); the rest recorded", func(c *ck) {
		for _, sf := range surfaces {
			wantBars(c, sf.ls, casesOf("below the range"))
			for _, b := range casesOf("a day low of zero", "a large price") {
				l := lineAt(sf.ls, tickerLine(sf.ls, b.tk))
				low, bar, high, _ := rowBar(l, b.tk)
				c.notef("%s %s (%s): low %q bar %q high %q", sf.name, b.tk, b.id, low, bar, high)
			}
			cols := map[int]bool{}
			for _, b := range barCases {
				l := lineAt(sf.ls, tickerLine(sf.ls, b.tk))
				if i := strings.Index(l, "├"); i >= 0 {
					cols[runeLen(l[:i])] = true
				}
			}
			c.notef("%s: the bar starts in %d column(s): %v", sf.name, len(cols), cols)
			if len(cols) != 1 {
				c.failf("%s: the bars start in different columns: %v", sf.name, cols)
			}
		}
	})
}

// S1.18 [view] Given a terminal too narrow for every column with a 12-character
// name, but wide enough without the range bar, when the view is drawn, then no
// row has a range bar. (D124)
// S1.19 [view] ... the same terminal ... then the rows show the day low, the
// day high and the sparkline. (D124)
// The watchlist of increment 1 (LONG3 with 24 characters): one view resized
// from 160 to 20, one column at a time; the layout with a 12-character name
// and the bar, and the one after it without the bar, each take their widest
// row line; the interval between them is checked resized and started at its
// ends. Outside the criteria: the whole drop order with the bar's step, in
// TestVerifyColumns_DropOrderAndSparkline.
func TestVerifyColumns2_S1_18_19_BarDropped(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "S1.18, S1.19 (view)", colConfig())
	colSource(e)
	v := e.openViewSized(160, 30, nil)
	v.waitStable("every row", 15*time.Second, 400*time.Millisecond, colReady)
	var w12, wNoBar int
	steps := map[int]step{}
	for w := 160; w >= 30; w-- {
		w := w
		st := readStep(v.quick(func() { v.resize(w, 30) }), w)
		steps[w] = st
		l := st.long
		if w12 == 0 && runeLen(l.name) == 12 && l.bar {
			w12 = st.width
		}
		if w12 != 0 && wNoBar == 0 && !l.bar {
			wNoBar = st.width
			v.logScreen(fmt.Sprintf("SCREEN %dx30 (bar gone)", w), st.s, nil)
			v.logScreen(fmt.Sprintf("SCREEN %dx30 (before)", w+1), steps[w+1].s, nil)
		}
	}
	v.quit([]byte("q"), "q")
	e.logf("OBSERVED   name 12 with the bar: %d; without the bar: %d\n", w12, wNoBar)
	var sts []step
	for w := wNoBar; w < w12 && w12 > 0; w++ {
		sts = append(sts, steps[w])
	}
	for _, w := range []int{wNoBar, w12 - 1} {
		if w <= 0 {
			continue
		}
		v := e.openViewSized(w, 30, nil)
		s, _ := v.waitStable(fmt.Sprintf("rows at %d", w), 15*time.Second, 400*time.Millisecond, colReady)
		v.logScreen(fmt.Sprintf("SCREEN STARTED AT %dx30", w), s, nil)
		v.quit([]byte("q"), "q")
		sts = append(sts, readStep(s, w))
	}
	crit(e, "S1.18", "too narrow with a 12-character name and the bar, wide enough without: no row has a bar", func(c *ck) {
		if w12 == 0 || wNoBar == 0 || len(sts) == 0 {
			c.failf("the layouts were not found: with bar %d, without %d", w12, wNoBar)
			return
		}
		if steps[w12].width != w12 || steps[w12].long.bar != true {
			c.failf("at %d columns the layout with the bar is %s (%d wide)", w12, steps[w12].long, steps[w12].width)
		}
		c.notef("%d views from %d to %d columns", len(sts), wNoBar, w12-1)
		for _, st := range sts {
			for tk, l := range st.all {
				if l.bar {
					c.failf("at %d columns %s has a range bar", st.cols, tk)
				}
			}
		}
	})
	crit(e, "S1.19", "the same terminal: the day low, the day high and the sparkline", func(c *ck) {
		for _, st := range sts {
			for tk, l := range st.all {
				if !l.lowHigh || l.spark == 0 {
					c.failf("at %d columns %s: %s", st.cols, tk, l)
				}
			}
		}
	})
}

// Outside the criteria: the bar's column with 20 tickers, view and print.
func TestVerifyColumns2_TwentyTickersBarColumn(t *testing.T) {
	t.Parallel()
	cfg := cfgSpec{top: append(append([]string(nil), eighteen...), "KO", "PEP")}
	all := cfg.all()
	e := newEnv(t, "outside the criteria: the bar's column with 20 tickers", cfg.String())
	v := e.openViewSized(160, 30, nil)
	s, _ := v.waitStable("rows", 15*time.Second, 400*time.Millisecond, rowsShown(all))
	v.logScreen("SCREEN 160x30", s, nil)
	v.quit([]byte("q"), "q")
	p := e.run("print")
	crit(e, "20 tickers", "every bar starts and ends in the same column", func(c *ck) {
		for name, ls := range map[string][]string{"view": s.lines, "print": lines(p.stdout)} {
			starts, ends := map[int]bool{}, map[int]bool{}
			for _, tk := range all {
				l := lineAt(ls, tickerLine(ls, tk))
				if i := strings.Index(l, "├"); i >= 0 {
					starts[runeLen(l[:i])] = true
					ends[runeLen(l[:strings.Index(l, "┤")])] = true
				}
			}
			c.notef("%s: starts %v, ends %v", name, starts, ends)
			if len(starts) != 1 || len(ends) != 1 {
				c.failf("%s: bars not aligned: starts %v ends %v", name, starts, ends)
			}
		}
	})
}
