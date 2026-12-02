//go:build verification && linux

// Slice 7 (movers), increment 2: the size of the change (bold and dim) and the
// price flash (reverse video for 2 seconds), through the real build on a
// pseudo-terminal read through the terminal emulator. The criteria S16.7 to
// S16.9, S16.27, S13.28, S1.26 to S1.28, S1.37, S1.38 and S2.11. The flash's
// 2 seconds are on the real clock: the smallest interval (10 s), the screen
// sampled every 25 ms. Written from docs/spec.md and this folder only. See
// README.md.
package verification

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// priceCells returns the cell columns of a row's price: the currency symbol
// and the number apart.
func priceCells(s ascreen, tk string) (y int, sym, num []int, price string) {
	y, p, ok := rowParts(s.screen, tk)
	if !ok {
		return -1, nil, nil, ""
	}
	f := strings.Fields(p.price)
	at := strings.Index(s.lines[y], p.price)
	sym = s.textXs(y, at, f[0])
	num = s.textXs(y, at+len(f[0]), f[1])
	return y, sym, num, f[1]
}

// allAttr reports whether every cell has the bit; anyAttr whether one has.
func allAttr(s ascreen, y int, xs []int, bit uint8) bool {
	if len(xs) == 0 {
		return false
	}
	for _, x := range xs {
		if s.attrs[y][x]&bit == 0 {
			return false
		}
	}
	return true
}

func anyAttr(s ascreen, y int, xs []int, bit uint8) bool {
	for _, x := range xs {
		if s.attrs[y][x]&bit != 0 {
			return true
		}
	}
	return false
}

// sample is one reading of a row's price.
type sample struct {
	at             time.Time
	price          string
	numRev, symRev bool
	sumRev         bool // any cell of the summary line in reverse video
}

// watchPrice samples the row's price every 25 ms until the deadline.
func (v *view) watchPrice(tk string, until time.Time) []sample {
	var out []sample
	for time.Now().Before(until) {
		s := v.snapAttrs()
		y, sym, num, price := priceCells(s, tk)
		smp := sample{at: s.at, price: price}
		if y >= 0 {
			smp.numRev = allAttr(s, y, num, attrReverse)
			smp.symRev = anyAttr(s, y, sym, attrReverse)
		}
		for x := range s.cells[0] {
			if s.attrs[0][x]&attrReverse != 0 {
				smp.sumRev = true
			}
		}
		out = append(out, smp)
		time.Sleep(25 * time.Millisecond)
	}
	return out
}

// fmtSamples logs the samples where something changed.
func fmtSamples(ss []sample, base time.Time) string {
	var b strings.Builder
	prev := ""
	for _, s := range ss {
		k := fmt.Sprintf("price %s reverse=%v symbol reverse=%v summary reverse=%v", s.price, s.numRev, s.symRev, s.sumRev)
		if k != prev {
			fmt.Fprintf(&b, "    +%s %s\n", s.at.Sub(base).Round(time.Millisecond), k)
			prev = k
		}
	}
	return b.String()
}

// firstAnswer is the time the stand-in answered the first request for sym
// that arrived after t.
func firstAnswer(recs []record, sym string, t time.Time) (time.Time, bool) {
	for _, r := range recs {
		if r.Symbol == sym && r.UnixMS >= t.UnixMilli() && r.AnsweredMS > 0 {
			return time.UnixMilli(r.AnsweredMS), true
		}
	}
	return time.Time{}, false
}

// ---------------------------------------------------------------------------
// The size of the change.
// ---------------------------------------------------------------------------

// S16.7 [view] Given a B3 row whose day change is +3.00 percent, when it is
// drawn on a terminal, then its change value and its percent are bold. (D123,
// D130)
// S16.8 [view] Given a US row whose day change is -0.24 percent, when it is
// drawn on a terminal, then its change value and its percent are dim. (D123,
// D130)
// S16.9 [view] Given a row whose day change is +0.25 percent, when it is drawn
// on a terminal, then its change value and its percent are neither bold nor
// dim. (D123, D130)
// S16.27 [view] Given a B3 row whose day change is +2.996 percent, when it is
// drawn on a terminal, then its percent reads `+3,00%` and is bold. (D130)
// Rows: BBDC4 103/100 (+3.00%), GOOG 99.76/100 (-0.24%), AMZN 100.25/100 and
// WEGE3 100.25/100 (+0.25%), ABEV3 102.996/100 (+2.996%). Outside the
// criteria: -3.00% (MGLU3), +0.24% (B3, BBAS3), a not-found row, and the
// summary line with the Ibovespa at +3.16% and USD/BRL at +0.05% (no bold or
// dim expected there).
func TestVerifyMovers2_SizeOfChange(t *testing.T) {
	t.Parallel()
	tks := []string{"BBDC4", "GOOG", "AMZN", "WEGE3", "ABEV3", "MGLU3", "BBAS3", "XXXX9"}
	e := newEnv(t, "S16.7, S16.8, S16.9, S16.27 (view)", cfgSpec{top: tks}.String())
	q := func(p, prev float64) override {
		return override{Price: fp(p), PrevClose: fp(prev), Low: fp(min(p, prev) - 1), High: fp(max(p, prev) + 1)}
	}
	e.setSource(state{SymbolStatus: map[string]int{"XXXX9.SA": 404}, Quotes: map[string]override{
		"BBDC4.SA": q(103, 100), "GOOG": q(99.76, 100), "AMZN": q(100.25, 100), "WEGE3.SA": q(100.25, 100),
		"ABEV3.SA": q(102.996, 100), "MGLU3.SA": q(97, 100), "BBAS3.SA": q(100.24, 100),
		"^BVSP": q(163000, 158000), "BRL=X": q(5.4327, 5.43),
	}}, "changes of +3.00, -0.24, +0.25, +2.996, -3.00, +0.24 percent; XXXX9 404; IBOV +3.16%, USD/BRL +0.05%")
	v := e.openView(nil)
	v.waitStable("every row", 15*time.Second, 400*time.Millisecond, func(s screen) bool {
		return rowsShown(tks[:7])(s) && strings.Contains(lineAt(s.lines, tickerLine(s.lines, "XXXX9")), "not found")
	})
	s := v.snapAttrs()
	v.logScreen("SCREEN", s.screen, nil)
	for _, tk := range tks {
		if y := tickerLine(s.lines, tk); y >= 0 {
			e.logf("CELLS      %s: %s\n", tk, s.lineCells(y))
		}
	}
	e.logf("CELLS      summary: %s\n", s.lineCells(0))
	r := v.quit([]byte("q"), "q")
	e.wantExit(result{exit: r.exit}, 0)

	change := func(tk string) (int, []int, []int, parsedRow) {
		y, p, ok := rowParts(s.screen, tk)
		if !ok || len(p.rest) < 2 {
			return -1, nil, nil, p
		}
		at := strings.Index(s.lines[y], p.price) + len(p.price)
		val := s.textXs(y, at, p.rest[0])
		pct := s.textXs(y, at+strings.Index(s.lines[y][at:], p.rest[0])+len(p.rest[0]), p.rest[1])
		return y, val, pct, p
	}
	want := func(c *ck, tk, text string, bold, dim bool) {
		y, val, pct, p := change(tk)
		if y < 0 {
			c.failf("row %s: no change", tk)
			return
		}
		c.notef("%s %s %s: value %s; percent %s", tk, p.rest[0], p.rest[1], s.cellsAt(y, val), s.cellsAt(y, pct))
		if text != "" && p.rest[1] != text {
			c.failf("%s: percent %q, want %q", tk, p.rest[1], text)
		}
		for what, xs := range map[string][]int{"value": val, "percent": pct} {
			for _, x := range xs {
				a := s.attrs[y][x]
				if (a&attrBold != 0) != bold || (a&attrFaint != 0) != dim {
					c.failf("%s %s: cell %q is %s, want bold=%v dim=%v", tk, what, s.cells[y][x].content, fmtAttrs(a), bold, dim)
					break
				}
			}
		}
	}
	crit(e, "S16.7", "B3 +3.00%: change value and percent bold", func(c *ck) { want(c, "BBDC4", "+3,00%", true, false) })
	crit(e, "S16.8", "US -0.24%: change value and percent dim", func(c *ck) { want(c, "GOOG", "-0.24%", false, true) })
	crit(e, "S16.9", "+0.25%: neither bold nor dim", func(c *ck) {
		want(c, "AMZN", "+0.25%", false, false)
		want(c, "WEGE3", "+0,25%", false, false)
	})
	crit(e, "S16.27", "B3 +2.996%: percent `+3,00%` and bold", func(c *ck) { want(c, "ABEV3", "+3,00%", true, false) })
	crit(e, "observed: -3.00%, +0.24%, not found, summary", "recorded; -3.00% bold and +0.24% dim as 7.3 says", func(c *ck) {
		want(c, "MGLU3", "-3,00%", true, false)
		want(c, "BBAS3", "+0,24%", false, true)
		if y := tickerLine(s.lines, "XXXX9"); y >= 0 {
			c.notef("XXXX9: %s", s.lineCells(y))
			for _, x := range s.textXs(y, 0, strings.TrimSpace(s.lines[y])) {
				if s.attrs[y][x]&attrBold != 0 {
					c.notef("XXXX9: cell %q is bold", s.cells[y][x].content)
				}
			}
		}
		c.notef("summary %q", s.lines[0])
		for x := range s.cells[0] {
			if s.attrs[0][x]&(attrBold|attrFaint) != 0 {
				c.failf("summary line: cell %q is %s", s.cells[0][x].content, fmtAttrs(s.attrs[0][x]))
				break
			}
		}
	})
}

// S13.28 [print] Given a terminal and rows with day changes of +5 percent and
// +0.10 percent, when `brl-stocks print` is run, then the output has no bold,
// dim or reverse text. (D115) PETR4 105/100, VALE3 100.10/100; stdin and
// stdout on a pseudo-terminal; the emulator's cells and the raw output.
func TestVerifyMovers2_S13_28_PrintPlain(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "S13.28 (print)", "tickers = [\"PETR4\", \"VALE3\"]\n")
	e.setSource(state{Quotes: map[string]override{
		"PETR4.SA": {Price: fp(105), PrevClose: fp(100), Low: fp(99), High: fp(106)},
		"VALE3.SA": {Price: fp(100.10), PrevClose: fp(100), Low: fp(99), High: fp(101)},
	}}, "PETR4 +5%, VALE3 +0.10%")
	r, raw, s := e.ttyPrint(120, 40, nil, "print")
	e.wantExit(r, 0)
	crit(e, "S13.28", "no bold, dim or reverse text", func(c *ck) {
		for _, tk := range []string{"PETR4", "VALE3"} {
			if y := tickerLine(s.lines, tk); y >= 0 {
				c.notef("%s: %s", tk, s.lineCells(y))
			} else {
				c.failf("no row %s", tk)
			}
		}
		for y := range s.lines {
			for x := range s.cells[y] {
				if s.attrs[y][x] != 0 {
					c.failf("line %d %q: cell %q is %s", y, s.lines[y], s.cells[y][x].content, fmtAttrs(s.attrs[y][x]))
					return
				}
			}
		}
		for _, m := range sgrRE.FindAllStringSubmatch(raw, -1) {
			for _, p := range strings.FieldsFunc(m[1], func(r rune) bool { return r == ';' || r == ':' }) {
				if p == "1" || p == "2" || p == "7" {
					c.failf("raw output carries %q", m[0])
				}
			}
		}
		if len(sgrColours(raw)) == 0 {
			c.failf("control: no colour on the terminal, so the terminal path was not taken")
		}
	})
}

// ---------------------------------------------------------------------------
// The price flash, on the real clock.
// ---------------------------------------------------------------------------

// S1.28 [view] Given no cache, when the view starts and a row's first quote
// arrives, then the row's price is not in reverse video. (D127)
// S1.26 [view] Given the view open on a terminal and a row that shows the price
// 38,42 from a refresh of this run, when the next refresh brings the price
// 38,50, then the row's price is in reverse video. (D127, D130)
// S1.38 [view] ... the same ... then the row's currency symbol is not in
// reverse video. (D137)
// S1.27 [view] Given a price shown in reverse video after a refresh changed it,
// when 2 seconds have passed since that refresh, then the price is no longer in
// reverse video. (D127)
// S2.11 [view] Given the view open on a terminal and a summary entry with a
// value, when a refresh brings a different value, then the entry is not in
// reverse video. (D130)
// Interval 10 s, no cache. The view's first fetch shows 38,42 (sampled 3 s:
// S1.28); the stand-in then answers 38.50 for PETR4 and a new Ibovespa value;
// the screen is sampled from then until 4 s after the answer. "That refresh"
// is timed by the stand-in's answer to PETR4's request; S1.27 asserts no
// reverse video from 2 s + 250 ms after it (the emulator's own delay allowed).
func TestVerifyMovers2_PriceFlash(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "S1.26, S1.27, S1.28, S1.38, S2.11 (view, real clock)", "refresh_seconds = 10\ntickers = [\"PETR4\", \"AAPL\"]\n")
	v := e.openView(nil)
	v.waitFor("PETR4 at 38,42", 15*time.Second, rowsShownWith(map[string]string{"PETR4": "R$ 38,42"}))
	first := v.watchPrice("PETR4", time.Now().Add(3*time.Second))
	e.logf("SAMPLES    first quote (from the start):\n%s", fmtSamples(first, v.start))
	changed := time.Now()
	e.setSource(state{Quotes: map[string]override{
		"PETR4.SA": {Price: fp(38.50)},
		"^BVSP":    {Price: fp(159000)},
	}}, "PETR4 38.50, ^BVSP 159000")
	var flash []sample
	var answered time.Time
	deadline := time.Now().Add(16 * time.Second)
	for time.Now().Before(deadline) {
		flash = append(flash, v.watchPrice("PETR4", time.Now().Add(500*time.Millisecond))...)
		if a, ok := firstAnswer(e.src.requests(), "PETR4.SA", changed); ok && answered.IsZero() {
			answered = a
			deadline = a.Add(4 * time.Second)
		}
	}
	e.logf("SAMPLES    around the refresh that brought 38,50 (times from the answer at %s):\n%s",
		answered.UTC().Format("15:04:05.000"), fmtSamples(flash, answered))
	sAfter := v.snapAttrs()
	v.logScreen("SCREEN AFTER THE FLASH", sAfter.screen, nil)
	r := v.quit([]byte("q"), "q")
	e.wantExit(result{exit: r.exit}, 0)

	crit(e, "S1.28", "no cache: the first quote's price is not in reverse video", func(c *ck) {
		for _, s := range first {
			if s.numRev || s.symRev {
				c.failf("at +%s the first quote's price %s is in reverse video", s.at.Sub(v.start).Round(time.Millisecond), s.price)
				return
			}
		}
		c.notef("%d samples over 3 s from %s, none in reverse video", len(first), first[0].at.Sub(v.start).Round(time.Millisecond))
	})
	var during []sample
	for _, s := range flash {
		if s.price == "38,50" {
			during = append(during, s)
		}
	}
	crit(e, "S1.26", "the next refresh brings 38,50: the price in reverse video", func(c *ck) {
		if answered.IsZero() || len(during) == 0 {
			c.failf("38,50 never appeared (answered: %v)", !answered.IsZero())
			return
		}
		c.notef("38,50 first seen %s after the answer, reverse video %v", during[0].at.Sub(answered).Round(time.Millisecond), during[0].numRev)
		if !during[0].numRev {
			c.failf("when 38,50 first appeared the price was not in reverse video")
		}
	})
	crit(e, "S1.38", "the currency symbol is not in reverse video", func(c *ck) {
		for _, s := range during {
			if s.symRev {
				c.failf("at +%s after the answer `R$` is in reverse video", s.at.Sub(answered).Round(time.Millisecond))
				return
			}
		}
	})
	crit(e, "S1.27", "2 seconds after the refresh: no longer in reverse video", func(c *ck) {
		var last time.Time
		for _, s := range during {
			if s.numRev {
				last = s.at
			}
		}
		c.notef("last sample in reverse video %s after the answer", last.Sub(answered).Round(time.Millisecond))
		for _, s := range during {
			if s.numRev && s.at.After(answered.Add(2*time.Second+250*time.Millisecond)) {
				c.failf("at +%s after the answer the price is still in reverse video", s.at.Sub(answered).Round(time.Millisecond))
				return
			}
		}
		if last.IsZero() {
			c.failf("the price was never in reverse video, so its end cannot be timed")
		} else if last.Sub(answered) < 1500*time.Millisecond {
			c.notef("the flash ended %s after the answer, well before 2 s", last.Sub(answered).Round(time.Millisecond))
		}
	})
	crit(e, "S2.11", "a summary entry with a new value is not in reverse video", func(c *ck) {
		c.notef("summary after: %q", sAfter.lines[0])
		if !strings.Contains(sAfter.lines[0], "159.000") {
			c.failf("set-up: the Ibovespa did not change to 159.000: %q", sAfter.lines[0])
		}
		for _, s := range flash {
			if s.sumRev {
				c.failf("at +%s after the answer a summary cell is in reverse video", s.at.Sub(answered).Round(time.Millisecond))
				return
			}
		}
	})
}

// S1.37 [view] Given a cache that holds the price 38,42 for a row, when the
// view starts on a terminal and the source's first answer brings the price
// 38,50, then the row's price is not in reverse video. (D127, D131)
// `print` leaves the cache (interval 10 s), 12 s later the stand-in answers
// 38.50; the view shows 38,42 from the cache, then 38,50; sampled until 3 s
// after the answer.
func TestVerifyMovers2_S1_37_CacheThenFirstAnswer(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "S1.37 (view, real clock)", "refresh_seconds = 10\ntickers = [\"PETR4\", \"AAPL\"]\n")
	e.wantExit(e.run("print"), 0)
	e.sleep(pastInterval, "the cache older than the interval")
	e.setSource(state{Quotes: map[string]override{"PETR4.SA": {Price: fp(38.50)}}, DelayMS: 500}, "PETR4 38.50, answers after 500 ms")
	v := e.openView(nil)
	ss := v.watchPrice("PETR4", time.Now().Add(4*time.Second))
	e.logf("SAMPLES    from the start:\n%s", fmtSamples(ss, v.start))
	r := v.quit([]byte("q"), "q")
	e.wantExit(result{exit: r.exit}, 0)
	crit(e, "S1.37", "cache 38,42, first answer 38,50: not in reverse video", func(c *ck) {
		saw42, saw50 := false, false
		for _, s := range ss {
			saw42 = saw42 || s.price == "38,42"
			saw50 = saw50 || s.price == "38,50"
			if s.numRev || s.symRev {
				c.failf("at +%s the price %s is in reverse video", s.at.Sub(v.start).Round(time.Millisecond), s.price)
				return
			}
		}
		if !saw42 || !saw50 {
			c.failf("set-up: cached 38,42 seen %v, answered 38,50 seen %v", saw42, saw50)
		}
	})
}

// Outside the criteria (recorded): a flash on a stale row's recovery, a flash
// while sorted by change (the row moves), a flash during a resize, and 20
// tickers changing at once (vary_quotes).
func TestVerifyMovers2_FlashObservations(t *testing.T) {
	t.Parallel()
	t.Run("stale_recovery_sorted_resize", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, "outside the criteria: flash on recovery, while sorted, during a resize", "refresh_seconds = 10\ntickers = [\"PETR4\", \"AAPL\", \"MSFT\"]\n")
		v := e.openView(nil)
		v.waitFor("rows", 15*time.Second, rowsShown([]string{"PETR4", "AAPL", "MSFT"}))
		// A failed refresh, then the source answers with a new price.
		e.setSource(state{Status: 503}, "503")
		v.waitFor("PETR4 stale", 15*time.Second, func(s screen) bool { return strings.Contains(lineAt(s.lines, tickerLine(s.lines, "PETR4")), "!") })
		t0 := time.Now()
		e.setSource(state{Quotes: map[string]override{"PETR4.SA": {Price: fp(38.70)}}}, "answers again, PETR4 38.70")
		var rec []sample
		for time.Now().Before(t0.Add(30 * time.Second)) {
			rec = append(rec, v.watchPrice("PETR4", time.Now().Add(500*time.Millisecond))...)
			if n := len(rec); n > 0 && rec[n-1].price == "38,70" && rec[n-1].at.After(t0.Add(time.Second)) {
				// Recorded until 3 s after 38,70 appeared.
				var first time.Time
				for _, s := range rec {
					if s.price == "38,70" {
						first = s.at
						break
					}
				}
				if time.Since(first) > 3*time.Second {
					break
				}
			}
		}
		e.logf("SAMPLES    recovery (from the switch):\n%s", fmtSamples(rec, t0))
		// Sorted by change; PETR4 moves to the bottom with a drop.
		v.pressAndSettle([]byte("s"), "s (day change)")
		t1 := time.Now()
		e.setSource(state{Quotes: map[string]override{"PETR4.SA": {Price: fp(30)}}}, "PETR4 30.00 (moves to the bottom)")
		var moved []sample
		var orders []string
		for time.Now().Before(t1.Add(14 * time.Second)) {
			moved = append(moved, v.watchPrice("PETR4", time.Now().Add(300*time.Millisecond))...)
			orders = append(orders, listOrder(v.snap(), []string{"PETR4", "AAPL", "MSFT"}))
		}
		e.logf("SAMPLES    sorted by change (from the switch):\n%s", fmtSamples(moved, t1))
		e.logf("OBSERVED   orders: %v\n", uniq(orders))
		// A resize during the flash.
		t2 := time.Now()
		e.setSource(state{Quotes: map[string]override{"PETR4.SA": {Price: fp(31)}}}, "PETR4 31.00")
		var rs []sample
		resized := false
		for time.Now().Before(t2.Add(14 * time.Second)) {
			rs = append(rs, v.watchPrice("PETR4", time.Now().Add(100*time.Millisecond))...)
			if n := len(rs); !resized && n > 0 && rs[n-1].numRev {
				v.resize(80, 30)
				e.logf("RESIZED    to 80x30 during the flash, %s after the switch\n", time.Since(t2).Round(time.Millisecond))
				resized = true
			}
		}
		e.logf("SAMPLES    resize during the flash (from the switch):\n%s", fmtSamples(rs, t2))
		v.quit([]byte("q"), "q")
		crit(e, "flash observations", "recorded", func(c *ck) {
			for name, ss := range map[string][]sample{"recovery": rec, "sorted": moved, "resize": rs} {
				rev := 0
				for _, s := range ss {
					if s.numRev {
						rev++
					}
				}
				c.notef("%s: %d samples in reverse video of %d", name, rev, len(ss))
			}
		})
	})
	t.Run("twenty_tickers_at_once", func(t *testing.T) {
		t.Parallel()
		cfg := cfgSpec{interval: 10, top: append(append([]string(nil), eighteen...), "KO", "PEP")}
		all := cfg.all()
		e := newEnv(t, "outside the criteria: 20 tickers changing at once", cfg.String())
		e.setVarying("vary_quotes: a new price on every answer")
		v := e.openView(nil)
		v.waitFor("20 rows", 15*time.Second, rowsShown(all))
		most, when := 0, time.Duration(0)
		for end := time.Now().Add(13 * time.Second); time.Now().Before(end); time.Sleep(25 * time.Millisecond) {
			s := v.snapAttrs()
			n := 0
			for _, tk := range all {
				if y, _, num, _ := priceCells(s, tk); y >= 0 && allAttr(s, y, num, attrReverse) {
					n++
				}
			}
			if n > most {
				most, when = n, s.at.Sub(v.start)
				v.logScreen(fmt.Sprintf("SCREEN WITH %d PRICES IN REVERSE VIDEO", n), s.screen, nil)
			}
		}
		v.quit([]byte("q"), "q")
		crit(e, "20 tickers", "recorded: the most prices in reverse video at once", func(c *ck) {
			c.notef("at most %d of 20 prices in reverse video at once (at +%s)", most, when.Round(time.Millisecond))
		})
	})
}
