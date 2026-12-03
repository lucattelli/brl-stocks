//go:build verification && linux

// Slice 8 (columns and width), increment 1: the drop order of a narrow
// terminal and the sparkline's width (20 or 10), through the real build on a
// pseudo-terminal read through the terminal emulator. The criteria S1.17,
// S1.20, S1.21, S1.31, S1.32, S10.4, S10.8, S10.21, S10.24, S10.25 and S10.27,
// with the stand-in's series of 24 prices (more than 20). Widths are not fixed
// numbers: one view is resized from 160 columns down to 20, one column at a
// time; each layout's own width is the widest row or column header line drawn
// in it, and each criterion's interval is taken from those widths. Written
// from docs/spec.md and this folder only. See README.md.
package verification

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A name of exactly 24 characters, and the same cut to 12.
const (
	name24 = "Companhia Exemplo Testes"
	name12 = "Companhia E…"
)

var colTickers = []string{"PETR4", "AAPL", "LONG3", "ITUB4", "MSFT"}

func colConfig() string { return cfgSpec{top: colTickers}.String() }

// colSource: LONG3 named with 24 characters; ITUB4 a series of 15 prices;
// the others keep the stand-in's 24.
func colSource(e *env) {
	e.setSeries(state4{
		state:  state{Quotes: map[string]override{"LONG3.SA": {Name: sp(name24)}}},
		Series: map[string]seriesSpec{"ITUB4.SA": {Closes: ramp(30, 15)}},
	}, "LONG3 named "+name24+"; ITUB4 15 prices")
}

func colReady(s screen) bool {
	return rowsShown(colTickers)(s) && strings.Contains(statusLine(s), "sort:")
}

// layout is what a row line shows.
type layout struct {
	name           string // the name as shown ("" when dropped)
	value, lowHigh bool   // change value; day low and high
	bar            bool   // range bar
	spark          int    // sparkline characters (0 when dropped)
	timeOK         bool   // ticker, price, percent and time are all there
}

func (l layout) String() string {
	return fmt.Sprintf("name=%q value=%v low/high=%v bar=%v spark=%d", l.name, l.value, l.lowHigh, l.bar, l.spark)
}

// key is the layout without the name's text, as a column layout.
func (l layout) key() string {
	return fmt.Sprintf("name=%d value=%v low/high=%v bar=%v spark=%d", runeLen(l.name), l.value, l.lowHigh, l.bar, l.spark)
}

// rowLayout reads a row line.
func rowLayout(s screen, tk string) (layout, bool) {
	var l layout
	y, p, ok := rowParts(s, tk)
	if !ok || y < 0 {
		return l, false
	}
	l.name = p.name
	pct := -1
	for i, f := range p.rest {
		if strings.HasSuffix(f, "%") {
			pct = i
			break
		}
	}
	if pct < 0 {
		return l, false
	}
	l.value = pct > 0
	tm := -1
	for i := pct + 1; i < len(p.rest); i++ {
		if hhmmRE.MatchString(p.rest[i]) || ddmmRE.MatchString(p.rest[i]) {
			tm = i
			break
		}
		if strings.Contains(p.rest[i], "├") {
			l.bar = true
		} else {
			l.lowHigh = true
		}
	}
	l.timeOK = tm > 0
	if last := p.rest[len(p.rest)-1]; sparkRE.MatchString(last) && sparkRE.FindString(last) == last {
		l.spark = runeLen(last)
	}
	return l, true
}

// listWidth is the widest row or column-header line: the width the list's
// columns take.
func listWidth(s screen) int { return listWidthOf(s, colTickers) }

// listWidthOf is listWidth for the given tickers.
func listWidthOf(s screen, tks []string) int {
	n := 0
	for i, l := range s.lines {
		f := strings.Fields(unmark(l))
		if len(f) == 0 {
			continue
		}
		isRow := i == colHeaderLine(s.lines)
		for _, tk := range tks {
			isRow = isRow || f[0] == tk
		}
		if isRow {
			if w := runeLen(strings.TrimRight(l, " ")); w > n {
				n = w
			}
		}
	}
	return n
}

// step is the view at one width.
type step struct {
	cols  int
	long  layout // LONG3's layout
	all   map[string]layout
	width int // listWidth
	today bool
	s     screen
}

func readStep(s screen, cols int) step {
	st := step{cols: cols, all: map[string]layout{}, width: listWidth(s), s: s}
	for _, tk := range colTickers {
		l, _ := rowLayout(s, tk)
		st.all[tk] = l
	}
	st.long = st.all["LONG3"]
	st.today = strings.Contains(lineAt(s.lines, colHeaderLine(s.lines)), "TODAY")
	return st
}

// The drop order of 7.3 as a sequence of layouts of LONG3's row. The range
// bar (D119, D124) is not drawn by this build at any width (it is not in this
// increment), so the step "range bar dropped" has no layout of its own: "the
// rows without the range bar" are the rows of the third layout.
var dropOrder = []string{
	"name=24 value=true low/high=true bar=false spark=20",
	"name=24 value=true low/high=true bar=false spark=10",
	"name=12 value=true low/high=true bar=false spark=10",
	"name=12 value=true low/high=false bar=false spark=10",
	"name=12 value=true low/high=false bar=false spark=0",
	"name=0 value=true low/high=false bar=false spark=0",
	"name=0 value=false low/high=false bar=false spark=0",
}

// S10.24 [view] Given a row whose series has more than 20 prices and a terminal
// wide enough for every column with a 24-character name and a 20-character
// sparkline, when the view is drawn, then its sparkline is 20 characters wide.
// (D125)
// S10.25 [view] Given a row whose name has 24 characters and a terminal one
// cell too narrow for every column with a 20-character sparkline, when the view
// is drawn, then that name is shown whole. (D125)
// S10.4 [view] Given a row whose series has more than 10 prices and a terminal
// wide enough for every column with a 10-character sparkline but not with a
// 20-character one, when the view is drawn, then its sparkline is 10
// characters wide. (D50, D125)
// S1.17 [view] Given a row whose name has 24 characters and a terminal one cell
// too narrow for every column with that name whole and a 10-character
// sparkline, when the view is drawn, then the name column is 12 characters
// wide. (D118, D131)
// S1.20 [view] Given a terminal too narrow for the rows without the range bar,
// but wide enough without the day low and high as well, when the view is
// drawn, then the rows show no day low and no day high. (D118)
// S1.31 [view] ... the same terminal ... then the rows show the sparkline.
// (D118)
// S10.8 [view] Given a terminal too narrow for ticker, a 12-character name,
// last price, change value, percent, quote time and a 10-character sparkline,
// when the view is drawn, then no row has a sparkline. (D118)
// S10.21 [view] ... the same terminal ... then the column header has no
// `TODAY`. (D107, D118)
// S1.21 [view] Given a terminal too narrow for the rows with a 12-character
// name and no range bar, day low and high or sparkline, but wide enough
// without the name, when the view is drawn, then the rows show no name. (D118)
// S1.32 [view] ... the same terminal ... then the rows show the change value.
// (D118)
// S10.27 [view] Given a row whose series has 15 prices, when the view is drawn
// at full width, then its sparkline is 15 characters wide. (D104, D125)
//
// One view resized from 160 to 20 columns, one column at a time (and back up
// to 160); then a view started at each end of each criterion's interval.
// Outside the criteria, asserted for every width: the layouts follow the drop
// order of 7.3, each layout gives way exactly when the next column no longer
// fits (the widest list line of the layout before a change equals the width
// before it), and every row keeps ticker, price, percent and time.
func TestVerifyColumns_DropOrderAndSparkline(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "S1.17, S1.20, S1.21, S1.31, S1.32, S10.4, S10.8, S10.21, S10.24, S10.25, S10.27 (view)", colConfig())
	colSource(e)
	v := e.openViewSized(160, 30, nil)
	s0, _ := v.waitStable("every row at 160 columns", 15*time.Second, 400*time.Millisecond, colReady)
	v.logScreen("SCREEN 160x30", s0, nil)
	steps := map[int]step{160: readStep(s0, 160)}
	for w := 159; w >= 20; w-- {
		w := w
		steps[w] = readStep(v.quick(func() { v.resize(w, 30) }), w)
	}
	var back []step
	for _, w := range []int{40, 60, 80, 100, 120, 160} {
		w := w
		back = append(back, readStep(v.quick(func() { v.resize(w, 30) }), w))
	}
	r := v.quit([]byte("q"), "q")
	e.wantExit(result{exit: r.exit}, 0)

	// The layouts in the order they appeared, with the width each takes.
	type seen struct {
		key        string
		first      int // widest terminal it was seen at
		last       int
		width      int // its listWidth
		atFirstStp step
	}
	var order []seen
	var cut []int // widths below the narrowest layout: the row is cut
	for w := 160; w >= 20; w-- {
		st := steps[w]
		if !st.long.timeOK {
			cut = append(cut, w)
			continue
		}
		k := st.long.key()
		if len(order) == 0 || order[len(order)-1].key != k {
			order = append(order, seen{key: k, first: w, last: w, width: st.width, atFirstStp: st})
			v.logScreen(fmt.Sprintf("SCREEN %dx30 (new layout: %s)", w, k), st.s, nil)
		} else {
			order[len(order)-1].last = w
		}
	}
	for _, o := range order {
		e.logf("OBSERVED   layout %s from %d to %d columns, lines %d wide\n", o.key, o.first, o.last, o.width)
	}
	widthOf := func(k string) int {
		for _, o := range order {
			if o.key == k {
				return o.width
			}
		}
		return -1
	}
	wFull, w10, w12, wNoLH, wNoSpark, wNoName := widthOf(dropOrder[0]), widthOf(dropOrder[1]), widthOf(dropOrder[2]),
		widthOf(dropOrder[3]), widthOf(dropOrder[4]), widthOf(dropOrder[5])
	wNoBar := w12 // no range bar at any width in this build
	e.logf("OBSERVED   widths: full %d, spark 10 %d, name 12 %d, no bar %d, no low/high %d, no sparkline %d, no name %d\n",
		wFull, w10, w12, wNoBar, wNoLH, wNoSpark, wNoName)

	// Views started at the ends of the intervals.
	started := map[int]step{}
	for _, w := range []int{wFull, wFull - 1, w10, w10 - 1, w12 - 1, wNoBar - 1, wNoLH, wNoLH - 1, wNoSpark, wNoSpark - 1, wNoName} {
		if w < 20 || started[w].cols != 0 {
			continue
		}
		v := e.openViewSized(w, 30, nil)
		s, _ := v.waitStable(fmt.Sprintf("every row at %d columns", w), 15*time.Second, 400*time.Millisecond, colReady)
		v.logScreen(fmt.Sprintf("SCREEN STARTED AT %dx30", w), s, nil)
		v.quit([]byte("q"), "q")
		started[w] = readStep(s, w)
	}
	at := func(lo, hi int) []step { // resized and started, lo <= cols <= hi
		var out []step
		for w := lo; w <= hi; w++ {
			if st, ok := steps[w]; ok {
				out = append(out, st)
			}
			if st, ok := started[w]; ok {
				out = append(out, st)
			}
		}
		return out
	}
	each := func(c *ck, sts []step, what string, ok func(st step) bool) {
		if len(sts) == 0 {
			c.failf("no width in the interval")
			return
		}
		c.notef("%d views from %d to %d columns", len(sts), sts[0].cols, sts[len(sts)-1].cols)
		for _, st := range sts {
			if !ok(st) {
				c.failf("at %d columns: LONG3 %s; want %s", st.cols, st.long, what)
				return
			}
		}
	}
	if wFull < 0 || w10 < 0 || w12 < 0 || wNoLH < 0 || wNoSpark < 0 || wNoName < 0 {
		e.failf("not every layout of the drop order was seen; seen: %v", order)
	}
	crit(e, "S10.24", "more than 20 prices, room for every column with a 20-character sparkline: 20 characters", func(c *ck) {
		each(c, at(wFull, 160), "a sparkline of 20", func(st step) bool { return st.long.spark == 20 })
	})
	crit(e, "S10.25", "one cell too narrow for the 20-character sparkline: the 24-character name whole", func(c *ck) {
		each(c, at(wFull-1, wFull-1), "the name "+name24, func(st step) bool { return st.long.name == name24 })
	})
	crit(e, "S10.4", "room for a 10-character sparkline but not 20: 10 characters", func(c *ck) {
		each(c, at(w10, wFull-1), "a sparkline of 10", func(st step) bool { return st.long.spark == 10 })
	})
	crit(e, "S1.17", "one cell too narrow for the 24-character name and a 10-character sparkline: name column 12", func(c *ck) {
		each(c, at(w10-1, w10-1), "the name "+name12, func(st step) bool { return st.long.name == name12 })
		for _, st := range at(w10-1, w10-1) {
			c.notef("at %d: %q", st.cols, lineAt(st.s.lines, tickerLine(st.s.lines, "LONG3")))
		}
	})
	crit(e, "S1.20", "too narrow without the bar, wide enough without low and high: no low, no high", func(c *ck) {
		each(c, at(wNoLH, wNoBar-1), "no day low and high", func(st step) bool {
			for _, l := range st.all {
				if l.lowHigh {
					return false
				}
			}
			return true
		})
	})
	crit(e, "S1.31", "the same terminal: the sparkline shown", func(c *ck) {
		each(c, at(wNoLH, wNoBar-1), "a sparkline", func(st step) bool { return st.long.spark > 0 })
	})
	crit(e, "S10.8", "too narrow for the row with a 10-character sparkline: no row has a sparkline", func(c *ck) {
		each(c, at(wNoSpark, wNoLH-1), "no sparkline in any row", func(st step) bool {
			for _, l := range st.all {
				if l.spark > 0 {
					return false
				}
			}
			return true
		})
	})
	crit(e, "S10.21", "the same terminal: no `TODAY`", func(c *ck) {
		each(c, at(wNoSpark, wNoLH-1), "no TODAY", func(st step) bool { return !st.today })
	})
	crit(e, "S1.21", "too narrow with a 12-character name, wide enough without: no name", func(c *ck) {
		each(c, at(wNoName, wNoSpark-1), "no name", func(st step) bool {
			for _, l := range st.all {
				if l.name != "" {
					return false
				}
			}
			return true
		})
	})
	crit(e, "S1.32", "the same terminal: the change value shown", func(c *ck) {
		each(c, at(wNoName, wNoSpark-1), "the change value", func(st step) bool {
			for _, l := range st.all {
				if !l.value {
					return false
				}
			}
			return true
		})
	})
	crit(e, "S10.27", "15 prices at full width: 15 characters", func(c *ck) {
		each(c, at(wFull, 160), "ITUB4's sparkline of 15", func(st step) bool { return st.all["ITUB4"].spark == 15 })
	})
	crit(e, "drop order, every width 160 to 20", "the layouts of 7.3 in order, each giving way exactly when it no longer fits", func(c *ck) {
		var keys []string
		for _, o := range order {
			keys = append(keys, o.key)
		}
		if strings.Join(keys, "\n") != strings.Join(dropOrder, "\n") {
			c.failf("layouts seen:\n%s\nwant:\n%s", strings.Join(keys, "\n"), strings.Join(dropOrder, "\n"))
		}
		for i, o := range order {
			if i > 0 && o.width > o.first {
				c.failf("layout %s at %d columns takes %d", o.key, o.first, o.width)
			}
			if i+1 < len(order) && o.width != o.last {
				c.failf("layout %s gave way below %d columns though it takes %d", o.key, o.last, o.width)
			}
		}
		if len(cut) > 0 {
			c.notef("below the narrowest layout (%d to %d columns) the rows are cut, e.g. at %d: %q", cut[len(cut)-1], cut[0], cut[0],
				lineAt(steps[cut[0]].s.lines, tickerLine(steps[cut[0]].s.lines, "LONG3")))
		}
		c.notef("the range bar is drawn at no width (D119, D124: not in this build)")
		for w := 160; w >= 20; w-- {
			for tk, l := range steps[w].all {
				if !l.timeOK {
					c.notef("at %d columns row %s lost its ticker, price, percent or time: %q", w, tk, lineAt(steps[w].s.lines, tickerLine(steps[w].s.lines, tk)))
					break
				}
			}
		}
		for _, st := range back {
			c.notef("resized back up to %d: LONG3 %s", st.cols, st.long)
			if want := steps[st.cols].long; st.long != want {
				c.failf("back up at %d: %s, on the way down %s", st.cols, st.long, want)
			}
		}
	})
}

// Outside the criteria: names all shorter than 12, 20 tickers, and a cache
// written by the build before this increment (commit a8f6b1c) with 10 prices.
func TestVerifyColumns_Observations(t *testing.T) {
	t.Parallel()
	t.Run("short_names", func(t *testing.T) {
		t.Parallel()
		tks := []string{"PETR4", "VALE3", "AAPL"} // names of 12, 7 and 10 characters
		e := newEnv(t, "outside the criteria: names all 12 or shorter", cfgSpec{top: tks}.String())
		v := e.openViewSized(160, 30, nil)
		v.waitStable("rows", 15*time.Second, 400*time.Millisecond, rowsShown(tks))
		prev := ""
		var notes []string
		for w := 160; w >= 20; w-- {
			w := w
			s := v.quick(func() { v.resize(w, 30) })
			l, _ := rowLayout(s, "PETR4")
			if k := l.key(); k != prev {
				notes = append(notes, fmt.Sprintf("from %d: %s (lines %d)", w, k, listWidth(s)))
				prev = k
			}
		}
		v.quit([]byte("q"), "q")
		crit(e, "short names", "recorded", func(c *ck) {
			for _, n := range notes {
				c.notef("%s", n)
			}
		})
	})
	t.Run("twenty_tickers", func(t *testing.T) {
		t.Parallel()
		cfg := cfgSpec{top: append(append([]string(nil), eighteen...), "KO", "PEP")}
		all := cfg.all()
		e := newEnv(t, "outside the criteria: 20 tickers at 160 and 90 columns", cfg.String())
		v := e.openViewSized(160, 30, nil)
		s, _ := v.waitStable("rows", 15*time.Second, 400*time.Millisecond, rowsShown(all))
		n := v.resizeAndSettle(90, 30)
		v.logScreen("SCREEN 90x30", n, nil)
		v.quit([]byte("q"), "q")
		crit(e, "20 tickers", "every row the same layout at each width", func(c *ck) {
			for _, sc := range []screen{s, n} {
				ref, _ := rowLayout(sc, all[0])
				for _, tk := range all {
					if l, ok := rowLayout(sc, tk); ok && (l.bar != ref.bar || l.lowHigh != ref.lowHigh || l.value != ref.value || l.spark != ref.spark) {
						c.failf("%s: %s, %s: %s", tk, l, all[0], ref)
					}
				}
				c.notef("at %d: %s", widest(sc), ref.key())
			}
		})
	})
	t.Run("old_cache_10_prices", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, "outside the criteria: a cache written by the build before this increment", colConfig())
		colSource(e)
		old := filepath.Join(e.root, "old")
		os.MkdirAll(old, 0o755)
		arch := exec.Command("sh", "-c", "git archive a8f6b1c | tar -x -C "+old)
		arch.Dir = ".."
		if out, err := arch.CombinedOutput(); err != nil {
			t.Skipf("git archive of a8f6b1c: %v %s", err, out)
		}
		b := exec.Command("go", "build", "-o", filepath.Join(e.root, "brl-old"), "./cmd/brl-stocks")
		b.Dir = old
		if out, err := b.CombinedOutput(); err != nil {
			t.Fatalf("building the old binary: %v %s", err, out)
		}
		e.logf("\nOLD BUILD  %s built from a8f6b1c\n", filepath.Join(e.root, "brl-old"))
		// The old build fetches once and writes the cache.
		cmd := exec.Command(filepath.Join(e.root, "brl-old"), "print")
		cmd.Env = e.environ()
		out, err := cmd.CombinedOutput()
		e.logf("$ brl-old print\n%s\n(err %v)\n", indent(string(out)), err)
		e.src.stop()
		v := e.openViewSized(160, 30, nil)
		s, _ := v.waitStable("rows from the old cache", 15*time.Second, 400*time.Millisecond, rowsShown(colTickers))
		v.logScreen("SCREEN 160x30 FROM THE OLD CACHE", s, nil)
		v.quit([]byte("q"), "q")
		crit(e, "old cache", "recorded: the sparkline drawn from the old build's cache", func(c *ck) {
			for _, tk := range colTickers {
				l, _ := rowLayout(s, tk)
				c.notef("%s: %s; line %q", tk, l, lineAt(s.lines, tickerLine(s.lines, tk)))
			}
		})
	})
}
