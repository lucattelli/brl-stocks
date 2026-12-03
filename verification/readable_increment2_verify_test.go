//go:build verification && linux

// Slice 6 (readable list), increment 2: dim text, yellow and the market dots,
// through the real build. The criteria S16.3 (view and `print`), S16.5,
// S16.14, S16.15, S16.19 to S16.21, S16.25, S5.5 and S5.18, on the view (a
// pseudo-terminal read through the terminal emulator; every attribute is read
// from the emulator's cells, never from the raw escape codes) and on `print`
// (a pipe and a pseudo-terminal). Written from docs/spec.md and this folder
// only; the helpers of readable_increment1_verify_test.go are reused. See
// README.md.
package verification

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"
)

// The watchlist of this increment: PETR4 (B3, open) and AAPL (US, closed 2 h
// ago) outside groups; the group Brasil with VALE3, ITUB4, XXXX9 (not found)
// and BBDC4 (no data: every fetch answered 503, empty cache).
const inc2Config = `tickers = ["PETR4", "AAPL"]

[[group]]
name = "Brasil"
tickers = ["VALE3", "ITUB4", "XXXX9", "BBDC4"]
`

func inc2Source(e *env) {
	e.setSource(state{ClosedMarkets: []string{"us"}, ClosedAgoSeconds: 7200,
		SymbolStatus: map[string]int{"XXXX9.SA": 404, "BBDC4.SA": 503}},
		"US closed 2 h ago; XXXX9 404; BBDC4 503")
}

// inc2Ready: the priced rows, the not-found row, the no-data row, the error
// line and the status line with both markets.
func inc2Ready(s screen) bool {
	return listReady(map[string]string{"PETR4": "$ ", "AAPL": "$ ", "VALE3": "$ ", "ITUB4": "$ ", "XXXX9": "not found", "BBDC4": "—"},
		[]string{"Brasil"})(s) && len(errorLines(s)) == 1 && strings.Contains(statusLine(s), "US closed")
}

// A quote time as `DD/MM` (a quote not from today).
var ddmmRE = regexp.MustCompile(`^\d\d/\d\d$`)

// textXs returns the cell columns of the non-blank characters of tok's first
// occurrence in line y at or after byte offset from.
func (s ascreen) textXs(y, from int, tok string) []int {
	var out []int
	for _, x := range s.span(y, from, tok) {
		if strings.TrimSpace(s.cells[y][x].content) != "" {
			out = append(out, x)
		}
	}
	return out
}

// wantAttr asserts that every given cell has (want) or lacks (!want) the
// attribute bit.
func wantAttr(c *ck, s ascreen, y int, xs []int, bit uint8, want bool, what string) {
	c.t.Helper()
	if len(xs) == 0 {
		c.failf("%s: no cells found", what)
		return
	}
	c.notef("%s: %s", what, s.cellsAt(y, xs))
	for _, x := range xs {
		if (s.attrs[y][x]&bit != 0) != want {
			c.failf("%s: cell %q is %s", what, s.cells[y][x].content, fmtAttrs(s.attrs[y][x]))
		}
	}
}

// rowParts returns the row's line, its byte offset of the price, and the
// parsed row (name, price, the columns after it).
func rowParts(s screen, tk string) (int, parsedRow, bool) {
	y := tickerLine(s.lines, tk)
	if y < 0 {
		return -1, parsedRow{}, false
	}
	p, ok := parseRow(unmark(s.lines[y]), tk)
	return y, p, ok
}

// noStyle lists every cell of the screen with a colour or an attribute.
func noStyle(s ascreen) []string {
	var bad []string
	for y := range s.lines {
		for x := range s.cells[y] {
			c := s.cells[y][x]
			if c.fg != nil || c.bg != nil || s.attrs[y][x] != 0 {
				bad = append(bad, fmt.Sprintf("line %d col %d %q fg=%s %s", y, x, c.content, fmtColor(c.fg), fmtAttrs(s.attrs[y][x])))
			}
		}
	}
	return bad
}

// ---------------------------------------------------------------------------
// The view on a terminal.
// ---------------------------------------------------------------------------

// S16.5 [view] Given a watchlist with rows, when the view is drawn on a
// terminal, then the column header is dim. (D127)
// S16.19 [view] Given a row with a quote, when it is drawn on a terminal, then
// its currency symbol is dim. (D127)
// S16.20 [view] Given a row with a quote, when it is drawn on a terminal at
// full width, then its name is dim. (D127)
// S16.21 [view] Given a row with a quote that is not stale, when it is drawn
// on a terminal, then its quote time is dim. (D126, D127)
// S16.14 [view] Given a failed refresh, when the view is drawn on a terminal,
// then the error line is in the terminal palette's yellow. (D127)
// S16.15 [view] Given B3 is open and the US market is closed, when the view is
// drawn on a terminal, then the `●` before `B3 open` is green. (D127)
// S16.25 [view] Given B3 is open and the US market is closed, when the view is
// drawn on a terminal, then the `○` before `US closed` has no colour and is not
// dim. (D131)
// S5.5 [view] Given the US market is closed and B3 is open, when the view is
// drawn, then the status line starts with `● B3 open · ○ US closed`. (D15,
// D47, D127)
// "A failed refresh": the fetch at start, BBDC4 answered 503. "Full width":
// 120 columns.
func TestVerifyReadable2_View_DimYellowDots(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "S16.5, S16.14, S16.15, S16.19, S16.20, S16.21, S16.25, S5.5 (view)", inc2Config)
	inc2Source(e)
	v := e.openView(nil)
	v.waitStable("rows, the error line and the status line", 15*time.Second, 400*time.Millisecond, inc2Ready)
	s := v.snapAttrs()
	v.logScreen("SCREEN BEFORE QUITTING", s.screen, nil)
	for y, l := range s.lines {
		if strings.TrimSpace(l) != "" {
			e.logf("CELLS      line %d: %s\n", y, s.lineCells(y))
		}
	}

	// Outside the criteria: the error line on narrow terminals, and the
	// status line's width with the dots (recorded).
	var narrow []ascreen
	for _, w := range []int{80, 60, 40, 30, 20} {
		v.resizeAndSettle(w, 40)
		ns := v.snapAttrs()
		v.logScreen(fmt.Sprintf("SCREEN %dx40", w), ns.screen, nil)
		narrow = append(narrow, ns)
	}
	r := v.quit([]byte("q"), "q")
	e.wantExit(result{exit: r.exit}, 0)
	ls := s.lines

	crit(e, "S16.5", "the column header is dim", func(c *ck) {
		y := colHeaderLine(ls)
		wantAttr(c, s, y, s.textXs(y, 0, strings.TrimSpace(lineAt(ls, y))), attrFaint, true, "column header")
	})
	crit(e, "S16.19", "the currency symbol of a row with a quote is dim", func(c *ck) {
		for _, tk := range []string{"PETR4", "AAPL", "VALE3", "ITUB4"} {
			y, p, ok := rowParts(s.screen, tk)
			if !ok {
				c.failf("row %s: no price", tk)
				continue
			}
			sym := strings.Fields(p.price)[0]
			wantAttr(c, s, y, s.textXs(y, strings.Index(ls[y], p.price), sym), attrFaint, true, tk+" "+sym)
		}
	})
	crit(e, "S16.20", "the name of a row with a quote is dim", func(c *ck) {
		for _, tk := range []string{"PETR4", "AAPL", "VALE3", "ITUB4"} {
			y, p, ok := rowParts(s.screen, tk)
			if !ok || p.name == "" {
				c.failf("row %s: no name", tk)
				continue
			}
			wantAttr(c, s, y, s.textXs(y, strings.Index(ls[y], tk)+len(tk), p.name), attrFaint, true, tk+" name")
		}
	})
	crit(e, "S16.21", "the quote time of a row with a quote that is not stale is dim", func(c *ck) {
		for _, tk := range []string{"PETR4", "AAPL", "VALE3", "ITUB4"} {
			y, p, ok := rowParts(s.screen, tk)
			if !ok || len(p.rest) < 5 {
				c.failf("row %s: no quote time", tk)
				continue
			}
			tm := ""
			for _, f := range p.rest {
				if hhmmRE.MatchString(f) || ddmmRE.MatchString(f) {
					tm = f
				}
			}
			if tm == "" {
				c.failf("row %s: no HH:MM or DD/MM in %q", tk, p.rest)
				continue
			}
			wantAttr(c, s, y, s.textXs(y, strings.Index(ls[y], p.price)+len(p.price), tm), attrFaint, true, tk+" time "+tm)
		}
	})
	crit(e, "S16.14", "the error line is in the palette's yellow", func(c *ck) {
		el := errorLines(s.screen)
		if len(el) != 1 {
			c.failf("want one error line, got %q", el)
			return
		}
		y := -1
		for i, l := range ls {
			if strings.TrimSpace(l) == strings.TrimSpace(el[0]) {
				y = i
			}
		}
		xs := s.textXs(y, 0, strings.TrimSpace(el[0]))
		c.notef("error line %q: %s", strings.TrimSpace(el[0]), s.cellsAt(y, xs))
		if len(xs) == 0 {
			c.failf("no cells for the error line")
		}
		for _, x := range xs {
			if i, ok := paletteIndex(s.cells[y][x].fg); !ok || (i != 3 && i != 11) {
				c.failf("cell %q of the error line is %s, want the palette's yellow", s.cells[y][x].content, fmtColor(s.cells[y][x].fg))
				break
			}
		}
	})
	st := statusLine(s.screen)
	sy := len(ls) - 1
	for sy > 0 && strings.TrimSpace(ls[sy]) == "" {
		sy--
	}
	crit(e, "S5.5", "the status line starts with `● B3 open · ○ US closed`", func(c *ck) {
		c.notef("status line %q", st)
		if !strings.HasPrefix(st, "● B3 open · ○ US closed") {
			c.failf("status line %q does not start with `● B3 open · ○ US closed`", st)
		}
	})
	crit(e, "S16.15", "the `●` before `B3 open` is green", func(c *ck) {
		xs := s.span(sy, 0, "● B3 open")
		if len(xs) == 0 {
			c.failf("no `● B3 open` in %q", st)
			return
		}
		x := xs[0]
		c.notef("●: %s", s.cellsAt(sy, xs[:1]))
		if i, ok := paletteIndex(s.cells[sy][x].fg); !ok || (i != 2 && i != 10) {
			c.failf("`●` is %s, want the palette's green", fmtColor(s.cells[sy][x].fg))
		}
	})
	crit(e, "S16.25", "the `○` before `US closed` has no colour and is not dim", func(c *ck) {
		xs := s.span(sy, 0, "○ US closed")
		if len(xs) == 0 {
			c.failf("no `○ US closed` in %q", st)
			return
		}
		x := xs[0]
		c.notef("○: %s; the rest of the status line: %s", s.cellsAt(sy, xs[:1]), s.lineCells(sy))
		if s.cells[sy][x].fg != nil || s.cells[sy][x].bg != nil {
			c.failf("`○` has colour fg=%s bg=%s", fmtColor(s.cells[sy][x].fg), fmtColor(s.cells[sy][x].bg))
		}
		if s.attrs[sy][x]&attrFaint != 0 {
			c.failf("`○` is dim")
		}
	})
	crit(e, "observed: not-found and no-data rows, narrow terminals", "recorded, not asserted", func(c *ck) {
		for _, tk := range []string{"XXXX9", "BBDC4"} {
			if y := tickerLine(ls, tk); y >= 0 {
				c.notef("%s row %q: %s", tk, ls[y], s.lineCells(y))
			}
		}
		for i, w := range []int{80, 60, 40, 30, 20} {
			ns := narrow[i]
			el := errorLines(ns.screen)
			c.notef("at %d columns: error lines %q; status line %q (%d cells)", w, el, statusLine(ns.screen), runeLen(statusLine(ns.screen)))
			if widest(ns.screen) > w {
				c.failf("at %d columns a line is %d cells wide", w, widest(ns.screen))
			}
		}
	})
}

// S5.18 [view] Given no cache and a source that cannot be reached, when the
// view is drawn, then the status line starts with `○ B3 unknown · ○ US
// unknown`. (D74, D130)
// Two variants: every request answered 503, and no connection (the stand-in
// stopped). Also recorded: the colour and attributes of the dots.
func TestVerifyReadable2_View_S5_18_Unknown(t *testing.T) {
	t.Parallel()
	for _, variant := range []string{"status_503", "no_connection"} {
		variant := variant
		t.Run(variant, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t, "S5.18 (view; "+variant+")", "tickers = [\"PETR4\", \"AAPL\"]\n")
			if variant == "status_503" {
				e.setSource(state{Status: 503}, "every request 503")
			} else {
				e.src.stop()
				e.logf("\nSTAND-IN   stopped: its port refuses connections\n")
			}
			v := e.openView(nil)
			v.waitStable("the error line and the status line", 15*time.Second, 400*time.Millisecond, func(s screen) bool {
				return len(errorLines(s)) == 1 && strings.Contains(statusLine(s), "unknown")
			})
			s := v.snapAttrs()
			v.logScreen("SCREEN BEFORE QUITTING", s.screen, nil)
			r := v.quit([]byte("q"), "q")
			e.wantExit(result{exit: r.exit}, 0)
			st := statusLine(s.screen)
			crit(e, "S5.18", "the status line starts with `○ B3 unknown · ○ US unknown`", func(c *ck) {
				sy := len(s.lines) - 1
				for sy > 0 && strings.TrimSpace(s.lines[sy]) == "" {
					sy--
				}
				c.notef("status line %q; cells %s", st, s.lineCells(sy))
				if !strings.HasPrefix(st, "○ B3 unknown · ○ US unknown") {
					c.failf("status line %q does not start with `○ B3 unknown · ○ US unknown`", st)
				}
			})
		})
	}
}

// ---------------------------------------------------------------------------
// NO_COLOR, every kind of line on screen.
// ---------------------------------------------------------------------------

// S16.3 [view, print] Given `NO_COLOR` is set, when the view or the one-shot
// output is drawn, then it contains no colour codes and no bold, dim or reverse
// text. (D25, D116)
// The view shows the summary line, the column header, rows of an open and a
// closed market, a group header, a not-found row, a row with no data, the
// error line and the status line with its dots. Asserted on the emulator's
// cells (no colour, no attribute) and on the output (no SGR colour
// parameter). The same view without NO_COLOR is the control: there, cells
// have colour and attributes, and the text is the same.
func TestVerifyReadable2_S16_3_NoColor(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "S16.3 (view and print)", inc2Config)
	inc2Source(e)

	ctl := e.openView(nil)
	ctl.waitStable("the control screen", 15*time.Second, 400*time.Millisecond, inc2Ready)
	cs := ctl.snapAttrs()
	ctl.logScreen("CONTROL SCREEN (no NO_COLOR)", cs.screen, nil)
	ctl.quit([]byte("q"), "q")

	v := e.openView([]string{"NO_COLOR=1"})
	v.waitStable("the screen with NO_COLOR", 15*time.Second, 400*time.Millisecond, inc2Ready)
	s := v.snapAttrs()
	v.logScreen("SCREEN WITH NO_COLOR", s.screen, nil)
	codes := v.colourCodes()
	r := v.quit([]byte("q"), "q")
	e.wantExit(result{exit: r.exit}, 0)

	p := e.runEnv([]string{"NO_COLOR=1"}, "print")
	e.wantExit(p, 0)
	pt, praw, ps := e.ttyPrint(120, 40, []string{"NO_COLOR=1"}, "print")
	e.wantExit(pt, 0)
	_, craw, _ := e.ttyPrint(120, 40, nil, "print")

	crit(e, "S16.3", "with NO_COLOR, no colour codes and no bold, dim or reverse text, view and print", func(c *ck) {
		if bad := noStyle(s); len(bad) > 0 {
			c.failf("view: %d cells with colour or an attribute, e.g. %q", len(bad), bad[:min(len(bad), 5)])
		}
		if len(codes) > 0 {
			c.failf("view: colour codes in the output: %v", codes[:min(len(codes), 5)])
		}
		if s.text() != cs.text() {
			c.failf("view: the text differs from the control screen")
		}
		if cc := sgrColours(p.stdout); len(cc) > 0 || strings.Contains(p.stdout, "\x1b[") {
			c.failf("print (pipe): escape codes in the output")
		}
		if cc := sgrColours(praw); len(cc) > 0 {
			c.failf("print (terminal): colour codes %v", cc)
		}
		if bad := noStyle(ps); len(bad) > 0 {
			c.failf("print (terminal): %d cells with colour or an attribute, e.g. %q", len(bad), bad[:min(len(bad), 5)])
		}
		kinds := map[string]bool{
			"summary":   strings.HasPrefix(lineAt(s.lines, 0), "IBOV"),
			"header":    colHeaderLine(s.lines) >= 0,
			"group":     groupLine(s.lines, "Brasil") >= 0,
			"not found": strings.Contains(lineAt(s.lines, tickerLine(s.lines, "XXXX9")), "not found"),
			"no data":   tickerLine(s.lines, "BBDC4") >= 0,
			"error":     len(errorLines(s.screen)) == 1,
			"dots":      strings.Contains(statusLine(s.screen), "●") || strings.Contains(statusLine(s.screen), "○"),
		}
		c.notef("kinds of line on the NO_COLOR screen: %v; status line %q", kinds, statusLine(s.screen))
		for k, ok := range kinds {
			if !ok {
				c.failf("set-up: no %s line on the screen", k)
			}
		}
		// Control: without NO_COLOR the same view and print do have styling.
		if len(noStyle(cs)) == 0 {
			c.failf("control: the screen without NO_COLOR has no styled cell, so this check could not fail")
		}
		if len(sgrColours(craw)) == 0 {
			c.failf("control: print on a terminal without NO_COLOR has no colour code")
		}
	})
}
