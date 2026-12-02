//go:build verification && linux

// Slice 8 (columns and width), increment 3: the sparkline's colour per
// character (D117) and the stale mark (D126), through the real build on a
// pseudo-terminal read through the terminal emulator. The criteria S10.5 to
// S10.7, S10.26, S16.6 and S16.22. Written from docs/spec.md and this folder
// only; the helpers of the earlier files are reused. See README.md.
package verification

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// sparkColours returns a row's sparkline and the palette colour of each of
// its characters: "green", "red", "none", or the colour's description.
func sparkColours(s screen, tk string) (string, []string) {
	sp, x, y := spark(s, tk)
	if sp == "" {
		return "", nil
	}
	var out []string
	for _, cl := range s.cells[y][x : x+len([]rune(sp))] {
		i, ok := paletteIndex(cl.fg)
		switch {
		case cl.fg == nil:
			out = append(out, "none")
		case ok && (i == 2 || i == 10):
			out = append(out, "green")
		case ok && (i == 1 || i == 9):
			out = append(out, "red")
		default:
			out = append(out, fmtColor(cl.fg))
		}
	}
	return sp, out
}

// sparkCase is a row whose series and previous close are set at the stand-in.
type sparkCase struct {
	tk     string
	prev   float64
	series []float64
	want   []string // the colour of each character, or nil (recorded only)
}

func repeat(s string, n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = s
	}
	return out
}

func seq(from float64, n int) []float64 {
	var out []float64
	for i := 0; i < n; i++ {
		out = append(out, from+float64(i))
	}
	return out
}

var sparkCases = []sparkCase{
	{"GOOG", 10, seq(11, 20), repeat("green", 20)},                                  // S10.5: all above
	{"AMZN", 40, seq(11, 20), repeat("red", 20)},                                    // S10.6: all below
	{"NVDA", 10, []float64{9, 10, 11}, []string{"red", "none", "green"}},            // S10.7: one equal
	{"META", 10, []float64{9, 9, 11, 11}, []string{"red", "red", "green", "green"}}, // S10.26
	// Outside the criteria.
	{"TSLA", 10, []float64{9, 11, 9, 11, 10, 12, 8, 10.01, 9.99}, []string{"red", "green", "red", "green", "none", "green", "red", "green", "red"}},
	{"NFLX", 10, []float64{10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10}, repeat("none", 12)},
}

func sparkCaseTickers() []string {
	var out []string
	for _, c := range sparkCases {
		out = append(out, c.tk)
	}
	return out
}

func sparkCaseSource(e *env) {
	q := map[string]override{}
	sr := map[string]seriesSpec{}
	for _, c := range sparkCases {
		last := c.series[len(c.series)-1]
		lo, hi := last, last
		for _, v := range c.series {
			lo, hi = min(lo, v), max(hi, v)
		}
		q[symOf(c.tk)] = override{Price: fp(last), PrevClose: fp(c.prev), Low: fp(lo), High: fp(hi)}
		sr[symOf(c.tk)] = seriesSpec{Closes: prices(c.series...)}
	}
	e.setSeries(state4{state: state{Quotes: q}, Series: sr}, "previous close and series per row")
}

// S10.5 [view] Given a row whose prices of the day are all above its previous
// close, when it is drawn on a terminal at full width, then every character of
// its sparkline is in the terminal palette's green. (D25, D117)
// S10.6 [view] ... all below ... every character ... red. (D25, D117)
// S10.7 [view] Given a row whose series holds a price equal to its previous
// close, when it is drawn on a terminal at full width, then that price's
// character has no colour. (D117)
// S10.26 [view] Given a row with previous close 10 whose series is the prices
// 9, 9, 11, 11, when it is drawn on a terminal at full width, then the first
// two characters of its sparkline are red and the last two green. (D117)
// "Full width": 160 columns. Outside the criteria: a series that crosses the
// previous close several times (asserted per character, as D117 states it), a
// flat series at the previous close, the 10-character sparkline on a narrower
// terminal, and NO_COLOR.
func TestVerifyColumns3_SparklineColour(t *testing.T) {
	t.Parallel()
	tks := sparkCaseTickers()
	e := newEnv(t, "S10.5, S10.6, S10.7, S10.26 (view)", cfgSpec{top: tks}.String())
	sparkCaseSource(e)
	v := e.openViewSized(160, 30, nil)
	s, _ := v.waitStable("every row", 15*time.Second, 400*time.Millisecond, rowsShown(tks))
	v.logScreen("SCREEN 160x30", s, nil)
	got := map[string][]string{}
	for _, tk := range tks {
		sp, cs := sparkColours(s, tk)
		got[tk] = cs
		e.logf("SPARKLINE  %s %q: %v\n", tk, sp, cs)
	}
	// The 10-character sparkline: the narrowest width that still has 20.
	var narrow screen
	for w := 160; w > 60; w-- {
		w := w
		ns := v.quick(func() { v.resize(w, 30) })
		if sp, _, _ := spark(ns, "GOOG"); runeLen(sp) == 10 {
			narrow = ns
			v.logScreen(fmt.Sprintf("SCREEN %dx30 (sparkline of 10)", w), ns, nil)
			break
		}
	}
	r := v.quit([]byte("q"), "q")
	e.wantExit(result{exit: r.exit}, 0)
	vn := e.openViewSized(160, 30, []string{"NO_COLOR=1"})
	sn, _ := vn.waitStable("every row, NO_COLOR", 15*time.Second, 400*time.Millisecond, rowsShown(tks))
	vn.logScreen("SCREEN 160x30 NO_COLOR", sn, nil)
	vn.quit([]byte("q"), "q")

	check := func(c *ck, tk string) {
		for _, sc := range sparkCases {
			if sc.tk != tk {
				continue
			}
			c.notef("%s previous close %v, series %v: %v", tk, sc.prev, sc.series, got[tk])
			if strings.Join(got[tk], " ") != strings.Join(sc.want, " ") {
				c.failf("%s: colours %v, want %v", tk, got[tk], sc.want)
			}
		}
	}
	crit(e, "S10.5", "all above the previous close: every character green", func(c *ck) { check(c, "GOOG") })
	crit(e, "S10.6", "all below the previous close: every character red", func(c *ck) { check(c, "AMZN") })
	crit(e, "S10.7", "a price equal to the previous close: its character uncoloured", func(c *ck) { check(c, "NVDA") })
	crit(e, "S10.26", "previous close 10, prices 9, 9, 11, 11: red, red, green, green", func(c *ck) { check(c, "META") })
	crit(e, "observed: crossing, flat, narrow, NO_COLOR", "crossing and flat per character (D117); the rest recorded", func(c *ck) {
		check(c, "TSLA")
		check(c, "NFLX")
		for _, tk := range []string{"GOOG", "AMZN"} {
			sp, cs := sparkColours(narrow, tk)
			c.notef("narrow: %s %q %v", tk, sp, cs)
			want := map[string]string{"GOOG": "green", "AMZN": "red"}[tk]
			if strings.Join(cs, " ") != strings.Join(repeat(want, 10), " ") {
				c.failf("narrow: %s %v, want all %s", tk, cs, want)
			}
		}
		for _, tk := range []string{"TSLA", "META"} {
			sp, cs := sparkColours(narrow, tk)
			c.notef("narrow: %s %q %v", tk, sp, cs)
		}
		for _, tk := range tks {
			if _, cs := sparkColours(sn, tk); strings.Join(cs, " ") != strings.Join(repeat("none", len(cs)), " ") {
				c.failf("NO_COLOR: %s sparkline colours %v", tk, cs)
			}
		}
	})
}

// S16.6 [view] Given a stale row, when it is drawn on a terminal, then its
// stale mark is in the terminal palette's yellow. (D126)
// S16.22 [view] Given a stale row, when it is drawn on a terminal, then its
// stale mark is not dim. (D126)
// Interval 10 s: the view's first fetch answers, then every request is
// answered 503; at the next refresh the rows turn stale (`!10s` ...).
// Outside the criteria: the stale row's sparkline (kept, coloured as before).
func TestVerifyColumns3_StaleMark(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "S16.6, S16.22 (view)", "refresh_seconds = 10\ntickers = [\"PETR4\", \"AAPL\"]\n")
	v := e.openViewSized(160, 30, nil)
	s0, _ := v.waitStable("rows", 15*time.Second, 400*time.Millisecond, rowsShown([]string{"PETR4", "AAPL"}))
	_, c0 := sparkColours(s0, "PETR4")
	e.setSource(state{Status: 503}, "every request 503")
	v.waitStable("PETR4 stale", 25*time.Second, 400*time.Millisecond, func(s screen) bool {
		return strings.Contains(lineAt(s.lines, tickerLine(s.lines, "PETR4")), "!")
	})
	s := v.snapAttrs()
	v.logScreen("SCREEN WITH STALE ROWS", s.screen, nil)
	r := v.quit([]byte("q"), "q")
	e.wantExit(result{exit: r.exit}, 0)
	markCells := func(c *ck, tk string) (int, []int, string) {
		y := tickerLine(s.lines, tk)
		m := staleRE.FindString(lineAt(s.lines, y))
		if m == "" {
			c.failf("%s: no stale mark in %q", tk, lineAt(s.lines, y))
			return y, nil, ""
		}
		xs := s.textXs(y, 0, m)
		c.notef("%s mark %q: %s", tk, m, s.cellsAt(y, xs))
		return y, xs, m
	}
	crit(e, "S16.6", "the stale mark in the palette's yellow", func(c *ck) {
		for _, tk := range []string{"PETR4", "AAPL"} {
			y, xs, _ := markCells(c, tk)
			for _, x := range xs {
				if i, ok := paletteIndex(s.cells[y][x].fg); !ok || (i != 3 && i != 11) {
					c.failf("%s: mark cell %q is %s, want the palette's yellow", tk, s.cells[y][x].content, fmtColor(s.cells[y][x].fg))
					break
				}
			}
		}
	})
	crit(e, "S16.22", "the stale mark is not dim", func(c *ck) {
		for _, tk := range []string{"PETR4", "AAPL"} {
			y, xs, _ := markCells(c, tk)
			for _, x := range xs {
				if s.attrs[y][x]&attrFaint != 0 {
					c.failf("%s: mark cell %q is dim", tk, s.cells[y][x].content)
				}
			}
			// The quote time before the mark stays dim (control, S16.21 is
			// for a row that is not stale; recorded).
			if _, p, ok := rowParts(s.screen, tk); ok {
				for _, f := range p.rest {
					if hhmmRE.MatchString(f) {
						c.notef("%s time %q: %s", tk, f, s.cellsAt(y, s.textXs(y, 0, f)))
					}
				}
			}
		}
	})
	crit(e, "observed: the stale row's sparkline", "kept, with the colours it had", func(c *ck) {
		sp, cs := sparkColours(s.screen, "PETR4")
		c.notef("PETR4 stale %q %v; before %v", sp, cs, c0)
		if strings.Join(cs, " ") != strings.Join(c0, " ") {
			c.failf("the stale row's sparkline colours changed: %v, before %v", cs, c0)
		}
	})
}
