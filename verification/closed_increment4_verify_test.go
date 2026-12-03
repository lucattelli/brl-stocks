//go:build verification && linux

// Slice 9 (the cursor row and closed rows), increment 4: rows of a closed
// market dimmed while another market is open (D120, D129, D131), through the
// real build on a pseudo-terminal read through the terminal emulator. The
// criteria S16.10 to S16.12, S16.23, S16.24, S16.26 and S16.28. Written from
// docs/spec.md and this folder only; the helpers of the earlier files are
// reused. See README.md.
package verification

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// The watchlist: PETR4, VALE3 (B3, open) and AAPL, MSFT, GOOG (US, closed 2 h
// ago); AAPL -1.00% (99/100), GOOG +5.00% (105/100).
var closedTickers = []string{"PETR4", "VALE3", "AAPL", "MSFT", "GOOG"}

func closedQuotes() map[string]override {
	return map[string]override{
		"AAPL": {Price: fp(99), PrevClose: fp(100), Low: fp(98), High: fp(101)},
		"GOOG": {Price: fp(105), PrevClose: fp(100), Low: fp(99), High: fp(106)},
	}
}

// rowDim reads the attributes of a row's parts: ticker, price number, low,
// bar, high, change value and percent; each "dim", "plain", "mixed" or "".
type rowAttrs map[string][]uint8

func readRowAttrs(s ascreen, tk string) (rowAttrs, int, parsedRow) {
	out := rowAttrs{}
	y, p, ok := rowParts(s.screen, tk)
	if !ok {
		return out, y, p
	}
	line := s.lines[y]
	at := func(name string, from int, tok string) int {
		xs := s.textXs(y, from, tok)
		for _, x := range xs {
			out[name] = append(out[name], s.attrs[y][x])
		}
		i := strings.Index(line[from:], tok)
		if i < 0 {
			return from
		}
		return from + i + len(tok)
	}
	pos := at("ticker", 0, tk)
	f := strings.Fields(p.price)
	pos = at("symbol", pos+strings.Index(line[pos:], p.price), f[0])
	pos = at("price", pos, f[1])
	pos = at("value", pos, p.rest[0])
	pos = at("percent", pos, p.rest[1])
	pos = at("low", pos, p.rest[2])
	if p.bar != "" {
		pos = at("bar", pos, p.bar)
	}
	at("high", pos, p.rest[3])
	return out, y, p
}

func allBit(a []uint8, bit uint8) bool {
	if len(a) == 0 {
		return false
	}
	for _, x := range a {
		if x&bit == 0 {
			return false
		}
	}
	return true
}

func noBit(a []uint8, bit uint8) bool {
	for _, x := range a {
		if x&bit != 0 {
			return false
		}
	}
	return true
}

func fmtRowAttrs(r rowAttrs) string {
	var p []string
	for _, k := range []string{"ticker", "symbol", "price", "value", "percent", "low", "bar", "high"} {
		if a, ok := r[k]; ok && len(a) > 0 {
			p = append(p, fmt.Sprintf("%s=%s", k, fmtAttrs(a[0])))
		}
	}
	return strings.Join(p, " ")
}

// S16.10 [view] Given B3 is open, the US market is closed and the cursor on a
// B3 row, when the view is drawn on a terminal, then the ticker and the last
// price of each US row are dim. (D120, D129)
// S16.12 [view] Given B3 is open, the US market is closed and a US row whose
// day change is -1.00 percent, when the view is drawn on a terminal, then that
// row's percent is red. (D120, D129)
// S16.24 [view] ... then that row's percent is not dim. (D129)
// S16.26 [view] Given B3 is open and the US market is closed, when the view is
// drawn on a terminal, then the S&P 500 entry of the summary line is not dim.
// (D120)
// S16.23 [view] Given B3 is open, the US market is closed and the cursor on a
// US row, when the view is drawn on a terminal, then no B3 row's ticker is
// dim. (D120)
// S16.28 [view] ... the cursor on a US row ... then that row's ticker is not
// dim. (D131)
// One view: the cursor starts on PETR4 (B3); then j, j to AAPL (US), then j
// to MSFT. Outside the criteria, asserted as 7.3 states it: the dimming covers
// the day low, the range bar and the day high too, and GOOG's +5.00% stays
// bold; recorded: the cursor moving off AAPL.
func TestVerifyClosed_DimmedRows(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "S16.10, S16.12, S16.23, S16.24, S16.26, S16.28 (view)", cfgSpec{top: closedTickers}.String())
	e.setSource(state{ClosedMarkets: []string{"us"}, ClosedAgoSeconds: 7200, Quotes: closedQuotes()}, "US closed 2 h ago; AAPL -1.00%, GOOG +5.00%")
	v := e.openView(nil)
	v.waitStable("every row, US closed", 15*time.Second, 400*time.Millisecond, func(s screen) bool {
		return rowsShown(closedTickers)(s) && strings.Contains(statusLine(s), "US closed")
	})
	s0 := v.snapAttrs()
	v.logScreen("SCREEN, CURSOR ON PETR4", s0.screen, nil)
	v.pressAndSettle([]byte("j"), "j")
	v.pressAndSettle([]byte("j"), "j")
	s1 := v.snapAttrs()
	v.logScreen("SCREEN, CURSOR ON AAPL", s1.screen, nil)
	v.pressAndSettle([]byte("j"), "j")
	s2 := v.snapAttrs()
	v.logScreen("SCREEN, CURSOR ON MSFT", s2.screen, nil)
	r := v.quit([]byte("q"), "q")
	e.wantExit(result{exit: r.exit}, 0)
	for name, s := range map[string]ascreen{"cursor on PETR4": s0, "cursor on AAPL": s1, "cursor on MSFT": s2} {
		for _, tk := range closedTickers {
			ra, _, _ := readRowAttrs(s, tk)
			e.logf("ATTRS      %s: %s: %s\n", name, tk, fmtRowAttrs(ra))
		}
	}

	crit(e, "S16.10", "cursor on a B3 row: each US row's ticker and last price dim", func(c *ck) {
		if cursorOn(s0.screen) != "PETR4" {
			c.failf("set-up: cursor on %s", cursorOn(s0.screen))
		}
		for _, tk := range []string{"AAPL", "MSFT", "GOOG"} {
			ra, _, _ := readRowAttrs(s0, tk)
			c.notef("%s: %s", tk, fmtRowAttrs(ra))
			if !allBit(ra["ticker"], attrFaint) || !allBit(ra["price"], attrFaint) {
				c.failf("%s: ticker or price not dim (%s)", tk, fmtRowAttrs(ra))
			}
		}
	})
	crit(e, "S16.12", "a US row at -1.00%: its percent red", func(c *ck) {
		ra, y, p := readRowAttrs(s0, "AAPL")
		xs := s0.textXs(y, strings.Index(s0.lines[y], p.price)+len(p.price), p.rest[1])
		c.notef("AAPL %s: %s", p.rest[1], s0.cellsAt(y, xs))
		if p.rest[1] != "-1.00%" {
			c.failf("set-up: AAPL percent %q", p.rest[1])
		}
		for _, x := range xs {
			if i, ok := paletteIndex(s0.cells[y][x].fg); !ok || (i != 1 && i != 9) {
				c.failf("AAPL percent cell %q is %s", s0.cells[y][x].content, fmtColor(s0.cells[y][x].fg))
				break
			}
		}
		_ = ra
	})
	crit(e, "S16.24", "a US row at -1.00%: its percent not dim", func(c *ck) {
		ra, _, _ := readRowAttrs(s0, "AAPL")
		if !noBit(ra["percent"], attrFaint) || len(ra["percent"]) == 0 {
			c.failf("AAPL percent dim (%s)", fmtRowAttrs(ra))
		}
	})
	crit(e, "S16.26", "the S&P 500 entry not dim", func(c *ck) {
		xs := s0.textXs(0, 0, strings.TrimSpace(spxRE.FindString(s0.lines[0])))
		c.notef("summary %q; S&P 500: %s", s0.lines[0], s0.cellsAt(0, xs))
		if len(xs) == 0 {
			c.failf("no S&P 500 entry")
		}
		for _, x := range xs {
			if s0.attrs[0][x]&attrFaint != 0 {
				c.failf("S&P 500 cell %q dim", s0.cells[0][x].content)
				break
			}
		}
	})
	crit(e, "S16.23", "cursor on a US row: no B3 row's ticker dim", func(c *ck) {
		if cursorOn(s1.screen) != "AAPL" {
			c.failf("set-up: cursor on %s", cursorOn(s1.screen))
		}
		for _, tk := range []string{"PETR4", "VALE3"} {
			ra, _, _ := readRowAttrs(s1, tk)
			c.notef("%s: %s", tk, fmtRowAttrs(ra))
			if !noBit(ra["ticker"], attrFaint) || len(ra["ticker"]) == 0 {
				c.failf("%s ticker dim", tk)
			}
		}
	})
	crit(e, "S16.28", "cursor on a US row: that row's ticker not dim", func(c *ck) {
		ra, _, _ := readRowAttrs(s1, "AAPL")
		c.notef("AAPL with the cursor: %s", fmtRowAttrs(ra))
		if !noBit(ra["ticker"], attrFaint) || len(ra["ticker"]) == 0 {
			c.failf("AAPL ticker dim with the cursor on it")
		}
		if !allBit(ra["ticker"], attrBold) {
			c.notef("AAPL ticker not bold with the cursor on it")
		}
	})
	crit(e, "observed: low, bar, high, bold, cursor off", "7.3: the dimming covers low, bar and high; a big move stays bold", func(c *ck) {
		for _, tk := range []string{"AAPL", "MSFT", "GOOG"} {
			ra, _, _ := readRowAttrs(s0, tk)
			for _, part := range []string{"low", "bar", "high"} {
				if !allBit(ra[part], attrFaint) {
					c.failf("%s: %s not dim (%s)", tk, part, fmtRowAttrs(ra))
				}
			}
		}
		ra, _, p := readRowAttrs(s0, "GOOG")
		c.notef("GOOG %s %s: %s", p.rest[0], p.rest[1], fmtRowAttrs(ra))
		if !allBit(ra["percent"], attrBold) || !noBit(ra["percent"], attrFaint) {
			c.failf("GOOG +5.00%%: percent not bold, or dim (%s)", fmtRowAttrs(ra))
		}
		ra2, _, _ := readRowAttrs(s2, "AAPL")
		c.notef("cursor moved to MSFT: AAPL %s", fmtRowAttrs(ra2))
		if !allBit(ra2["ticker"], attrFaint) {
			c.failf("AAPL's ticker not dim again once the cursor left it")
		}
	})
}

// S16.11 [view] Given both markets are closed, when the view is drawn on a
// terminal, then no row's ticker is dim. (D120)
// Also recorded: NO_COLOR with B3 open and the US closed, and `print`.
func TestVerifyClosed_BothClosedNoColorPrint(t *testing.T) {
	t.Parallel()
	t.Run("both_closed", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, "S16.11 (view)", cfgSpec{top: closedTickers}.String())
		e.setSource(state{ClosedMarkets: []string{"b3", "us", "fx"}, ClosedAgoSeconds: 7200, Quotes: closedQuotes()}, "B3, US and FX closed 2 h ago")
		v := e.openView(nil)
		v.waitStable("every row, both closed", 15*time.Second, 400*time.Millisecond, func(s screen) bool {
			return rowsShown(closedTickers)(s) && strings.Contains(statusLine(s), "B3 closed") && strings.Contains(statusLine(s), "US closed")
		})
		s := v.snapAttrs()
		v.logScreen("SCREEN, BOTH CLOSED", s.screen, nil)
		v.quit([]byte("q"), "q")
		crit(e, "S16.11", "both markets closed: no row's ticker dim", func(c *ck) {
			c.notef("status %q", statusLine(s.screen))
			for _, tk := range closedTickers {
				ra, _, _ := readRowAttrs(s, tk)
				c.notef("%s: %s", tk, fmtRowAttrs(ra))
				if len(ra["ticker"]) == 0 || !noBit(ra["ticker"], attrFaint) {
					c.failf("%s ticker dim", tk)
				}
			}
		})
	})
	t.Run("no_color_and_print", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, "outside the criteria: NO_COLOR and print with the US closed", cfgSpec{top: closedTickers}.String())
		e.setSource(state{ClosedMarkets: []string{"us"}, ClosedAgoSeconds: 7200, Quotes: closedQuotes()}, "US closed 2 h ago")
		v := e.openView([]string{"NO_COLOR=1"})
		v.waitStable("rows", 15*time.Second, 400*time.Millisecond, func(s screen) bool {
			return rowsShown(closedTickers)(s) && strings.Contains(statusLine(s), "US closed")
		})
		s := v.snapAttrs()
		v.quit([]byte("q"), "q")
		pt, _, ps := e.ttyPrint(160, 30, nil, "print")
		crit(e, "NO_COLOR and print", "no dim with NO_COLOR, none in print", func(c *ck) {
			if bad := noStyle(s); len(bad) > 0 {
				c.failf("NO_COLOR: styled cells %v", bad[:min(3, len(bad))])
			}
			for y := range ps.lines {
				for x := range ps.cells[y] {
					if ps.attrs[y][x]&attrFaint != 0 {
						c.failf("print on a terminal: dim cell %q in %q", ps.cells[y][x].content, ps.lines[y])
						return
					}
				}
			}
			c.notef("print exit %d; AAPL %q", pt.exit, lineAt(ps.lines, tickerLine(ps.lines, "AAPL")))
		})
	})
}

// Outside the criteria (recorded, and the dimming at the close asserted as 7.3
// states it): the US session ends while the view is open (the stand-in's
// `opens_at_unix` and `session_seconds`: a US session that started a minute
// before the view and ends 30 s after it); a not-found row of the closed
// market; USD/BRL as a row.
func TestVerifyClosed_Observations(t *testing.T) {
	t.Parallel()
	t.Run("us_closes_while_open", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, "outside the criteria: the US market closes while the view is open", "refresh_seconds = 10\ntickers = [\"PETR4\", \"AAPL\", \"MSFT\"]\n")
		start := time.Now().Unix() - 60
		b, _ := json.Marshal(map[string]any{"opens_at_unix": map[string]int64{"us": start}, "session_seconds": 90})
		e.logf("\nSTAND-IN   switched: US session from %d for 90 s  %s\n", start, b)
		resp, err := http.Post(e.src.url+"/_control", "application/json", bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		end := time.Unix(start+90, 0)
		v := e.openView(nil)
		v.waitStable("rows, US open", 15*time.Second, 400*time.Millisecond, func(s screen) bool {
			return rowsShown([]string{"PETR4", "AAPL", "MSFT"})(s) && strings.Contains(statusLine(s), "US open")
		})
		before := v.snapAttrs()
		ra0, _, _ := readRowAttrs(before, "AAPL")
		s, ok := v.waitFor("AAPL dim after the US close", time.Until(end)+40*time.Second, func(screen) bool {
			r, _, _ := readRowAttrs(v.snapAttrs(), "AAPL")
			return allBit(r["ticker"], attrFaint)
		})
		v.logScreen("SCREEN AFTER THE US CLOSE", s, nil)
		v.quit([]byte("q"), "q")
		crit(e, "the US closes while the view is open", "AAPL dims once the US is shown closed", func(c *ck) {
			c.notef("before the close (%s): AAPL %s; status %q", time.Until(end).Round(time.Second), fmtRowAttrs(ra0), statusLine(before.screen))
			c.notef("dimmed %s after the session's end: %v; status %q", s.at.Sub(end).Round(time.Millisecond), ok, statusLine(s))
			if allBit(ra0["ticker"], attrFaint) {
				c.failf("AAPL already dim while the US was open")
			}
			if !ok {
				c.failf("AAPL not dim within 40 s of the US session's end")
			}
		})
	})
	t.Run("not_found_and_usdbrl", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, "outside the criteria: a not-found US row, USD/BRL as a row", "tickers = [\"PETR4\", \"AAPL\", \"US:ZZZZ\", \"USDBRL\"]\n")
		e.setSource(state{ClosedMarkets: []string{"us"}, ClosedAgoSeconds: 7200, SymbolStatus: map[string]int{"ZZZZ": 404}}, "US closed; ZZZZ 404")
		v := e.openView(nil)
		v.waitStable("rows", 15*time.Second, 400*time.Millisecond, func(s screen) bool {
			return rowsShown([]string{"PETR4", "AAPL"})(s) && strings.Contains(statusLine(s), "US closed") && tickerLine(s.lines, "ZZZZ") >= 0
		})
		s := v.snapAttrs()
		v.logScreen("SCREEN", s.screen, nil)
		v.quit([]byte("q"), "q")
		crit(e, "not found, USD/BRL", "recorded", func(c *ck) {
			for _, tk := range []string{"ZZZZ", "USDBRL"} {
				y := tickerLine(s.lines, tk)
				if y < 0 {
					c.notef("%s: no row; screen %q", tk, viewBody(s.screen))
					continue
				}
				c.notef("%s %q: %s", tk, s.lines[y], s.lineCells(y))
			}
		})
	})
}
