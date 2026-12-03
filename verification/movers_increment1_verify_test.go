//go:build verification && linux

// Slice 7 (movers), increment 1: groups off (`g`) and the sort mark, through
// the real build on a pseudo-terminal read through the terminal emulator. The
// criteria S9.8, S9.12 to S9.17, S9.28, S9.34 and S9.40 to S9.43. Written from
// docs/spec.md and this folder only; the helpers of the earlier files are
// reused. See README.md.
package verification

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"
)

// The watchlist of this increment: two groups, PETR4 in both, and a not-found
// row (AAAA3, answered 404) in the first; AAAA3 sorts first by ticker, so only
// the rule "rows without a quote go last" puts it last.
// Day change (stand-in): PETR4 +0.81%, MSFT +0.40%, VALE3 0.00%, AAPL -0.48%,
// ITUB4 -1.01%.
var moversGroups = []groupSpec{
	{"Um", []string{"MSFT", "AAAA3", "ITUB4", "PETR4"}},
	{"Dois", []string{"AAPL", "PETR4", "VALE3"}},
}

var moversKnown = []string{"MSFT", "AAAA3", "ITUB4", "PETR4", "AAPL", "VALE3"}

const (
	moversFile   = "MSFT AAAA3 ITUB4 PETR4 AAPL PETR4 VALE3"
	moversChange = "PETR4 PETR4 MSFT VALE3 AAPL ITUB4 AAAA3"
	moversTicker = "AAPL ITUB4 MSFT PETR4 PETR4 VALE3 AAAA3"
)

func moversConfig() string { return cfgSpec{groups: moversGroups}.String() }

func moversSource(e *env) {
	e.setSource(state{SymbolStatus: map[string]int{"AAAA3.SA": 404}}, "AAAA3 answered 404")
}

func moversReady(s screen) bool {
	return listReady(map[string]string{"MSFT": "$ ", "ITUB4": "$ ", "PETR4": "$ ", "AAPL": "$ ", "VALE3": "$ ", "AAAA3": "not found"},
		[]string{"Um", "Dois"})(s) && strings.Contains(statusLine(s), "sort:")
}

// listOrder is the tickers of the rows on screen, top to bottom, every
// occurrence.
func listOrder(s screen, known []string) string {
	k := map[string]bool{}
	for _, t := range known {
		k[t] = true
	}
	var out []string
	for _, l := range s.lines {
		if f := strings.Fields(unmark(l)); len(f) > 1 && k[f[0]] {
			out = append(out, f[0])
		}
	}
	return strings.Join(out, " ")
}

// headersOn lists the group headers on screen.
func headersOn(s screen, groups []groupSpec) []string {
	var out []string
	for _, g := range groups {
		if y := groupLine(s.lines, g.name); y >= 0 {
			out = append(out, strings.TrimSpace(s.lines[y]))
		}
	}
	return out
}

// colHeader is the column header's text.
func colHeader(s screen) string { return strings.TrimSpace(lineAt(s.lines, colHeaderLine(s.lines))) }

// sortPart is the status line from `sort:` to the next part that is not
// `no groups`.
func sortPart(st string) string {
	var out []string
	in := false
	for _, p := range statusParts(st) {
		switch {
		case strings.HasPrefix(p, "sort: "):
			in = true
			out = append(out, p)
		case in && p == "no groups":
			out = append(out, p)
		default:
			in = false
		}
	}
	return strings.Join(out, " · ")
}

// press presses a key, waits for the screen to settle, and logs it.
func (v *view) press(b []byte, what string) screen {
	s, _ := v.pressAndSettle(b, what)
	v.logScreen("SCREEN AFTER "+what, s, nil)
	v.e.logf("STATE      after %s: list %q; headers %q; column header %q; status %q\n",
		what, listOrder(s, moversKnown), headersOn(s, moversGroups), colHeader(s), statusLine(s))
	return s
}

// One view, keys in this order (state after each key):
//
//	start  file order, groups on      S9.17
//	g      file order, groups off     S9.40, S9.41
//	s      day change, groups off     S9.34, S9.14, S9.15
//	g      day change, groups on      S9.13
//	g      day change, groups off     S9.12, S9.28
//	g, s   ticker, groups on          S9.16
//	g      ticker, groups off         S9.42
//	?      the help                   S9.8
//	x, q   then the view again        S9.43
//
// S9.8 [view] Given the view is open, when `?` is pressed, then the keys `q`,
// `r`, `s`, `g`, the cursor keys and `?` are listed with their actions. (D32,
// D122)
// S9.12 [view] Given two groups and the order by day change, when `g` is
// pressed, then no group header is shown. (D122)
// S9.13 [view] Given groups turned off, when `g` is pressed, then the group
// headers are shown again, each above its rows. (D122)
// S9.14 [view] Given the order by day change and groups turned off, when the
// view is drawn, then the status line shows `sort: day change · no groups`.
// (D122)
// S9.15 [view] Given the order by day change, when the view is drawn, then the
// column header reads `CHANGE ▼`. (D127)
// S9.16 [view] Given the order by ticker, when the view is drawn, then the
// column header reads `TICKER ▲`. (D127)
// S9.17 [view] Given file order, when the view is drawn, then the column
// header has neither `▲` nor `▼`. (D127)
// S9.28 [view] Given two groups and the order by day change, when `g` is
// pressed, then all rows form one list from the highest percent to the lowest.
// (D122)
// S9.34 [view] Given groups turned off and file order, when `s` is pressed,
// then all rows form one list from the highest percent to the lowest. (D122)
// S9.40 [view] Given two groups and file order, when `g` is pressed, then the
// rows are in the order of the config file. (D130)
// S9.41 [view] Given the same ticker in two groups, when `g` is pressed, then
// the list has two rows for that ticker. (D130)
// S9.42 [view] Given two groups, a not-found row in the first of them and the
// order by ticker, when `g` is pressed, then the not-found row is the last row
// of the list. (D130)
// S9.43 [view] Given groups were turned off and the view was quit, when the
// view starts again, then the group headers are shown. (D130)
func TestVerifyMovers_GroupsOffAndSortMark(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "S9.8, S9.12 to S9.17, S9.28, S9.34, S9.40 to S9.43 (view)", moversConfig())
	moversSource(e)
	v := e.openView(nil)
	s0, _ := v.waitStable("every row, both headers, the status line", 15*time.Second, 400*time.Millisecond, moversReady)
	v.logScreen("SCREEN AT START", s0, nil)
	s1 := v.press([]byte("g"), "g (file order)")
	s2 := v.press([]byte("s"), "s (groups off)")
	s3 := v.press([]byte("g"), "g (day change, groups off)")
	s4 := v.press([]byte("g"), "g (day change, groups on)")
	v.press([]byte("g"), "g (day change, groups off) back on")
	s6 := v.press([]byte("s"), "s (groups on, to ticker)")
	s7 := v.press([]byte("g"), "g (ticker, groups on)")
	sh := v.press([]byte("?"), "?")
	sx := v.press([]byte("x"), "x (closes the help)")
	r := v.quit([]byte("q"), "q (groups off)")
	e.wantExit(result{exit: r.exit}, 0)
	v2 := e.openView(nil)
	s9, _ := v2.waitStable("the view started again", 15*time.Second, 400*time.Millisecond, moversReady)
	v2.logScreen("SCREEN AFTER A NEW START", s9, nil)
	v2.quit([]byte("q"), "q")

	noHeaders := func(c *ck, s screen, when string) {
		if h := headersOn(s, moversGroups); len(h) > 0 {
			c.failf("%s: group headers on screen: %q", when, h)
		}
	}
	crit(e, "S9.17", "file order: no `▲` or `▼` in the column header", func(c *ck) {
		for when, s := range map[string]screen{"at start": s0, "after g in file order": s1} {
			ch := colHeader(s)
			c.notef("%s: %q", when, ch)
			if strings.ContainsAny(ch, "▲▼") {
				c.failf("%s: column header %q has a sort mark", when, ch)
			}
		}
	})
	crit(e, "S9.40", "two groups, file order, g: the rows in the config file's order", func(c *ck) {
		noHeaders(c, s1, "after g")
		if got := listOrder(s1, moversKnown); got != moversFile {
			c.failf("after g: list %q, want %q", got, moversFile)
		}
	})
	crit(e, "S9.41", "the same ticker in two groups, g: two rows for it", func(c *ck) {
		n := strings.Count(" "+listOrder(s1, moversKnown)+" ", " PETR4 ")
		if n != 2 {
			c.failf("after g: %d rows for PETR4 in %q, want 2", n, listOrder(s1, moversKnown))
		}
	})
	crit(e, "S9.34", "groups off, file order, s: one list from the highest percent to the lowest", func(c *ck) {
		noHeaders(c, s2, "after s")
		if got := listOrder(s2, moversKnown); got != moversChange {
			c.failf("after s: list %q, want %q", got, moversChange)
		}
	})
	crit(e, "S9.14", "day change, groups off: `sort: day change · no groups`", func(c *ck) {
		c.notef("status %q", statusLine(s2))
		if !strings.Contains(statusLine(s2), "sort: day change · no groups") {
			c.failf("status line %q", statusLine(s2))
		}
	})
	crit(e, "S9.15", "day change: the column header reads `CHANGE ▼`", func(c *ck) {
		for when, s := range map[string]screen{"groups off": s2, "groups on": s3} {
			c.notef("%s: %q", when, colHeader(s))
			if !strings.Contains(colHeader(s), "CHANGE ▼") {
				c.failf("%s: column header %q", when, colHeader(s))
			}
			if strings.Contains(colHeader(s), "▲") {
				c.failf("%s: column header %q also has `▲`", when, colHeader(s))
			}
		}
	})
	crit(e, "S9.13", "groups off, g: the headers again, each above its rows", func(c *ck) {
		ls := s3.lines
		if len(headersOn(s3, moversGroups)) != 2 {
			c.failf("headers %q", headersOn(s3, moversGroups))
			return
		}
		// Each group's rows between its header and the next header.
		hu, hd := groupLine(ls, "Um"), groupLine(ls, "Dois")
		for gi, g := range moversGroups {
			lo, hi := hu, hd
			if gi == 1 {
				lo, hi = hd, len(ls)
			}
			for _, tk := range g.tickers {
				found := false
				for y := lo + 1; y < hi; y++ {
					if f := strings.Fields(unmark(ls[y])); len(f) > 0 && f[0] == tk {
						found = true
					}
				}
				if !found {
					c.failf("row %s not below the header of %q (lines %d to %d)", tk, g.name, lo, hi)
				}
			}
		}
		c.notef("list %q, headers %q", listOrder(s3, moversKnown), headersOn(s3, moversGroups))
	})
	crit(e, "S9.12", "two groups, day change, g: no group header", func(c *ck) {
		noHeaders(c, s4, "after g")
	})
	crit(e, "S9.28", "two groups, day change, g: one list from the highest percent to the lowest", func(c *ck) {
		if got := listOrder(s4, moversKnown); got != moversChange {
			c.failf("after g: list %q, want %q", got, moversChange)
		}
	})
	crit(e, "S9.16", "ticker order: the column header reads `TICKER ▲`", func(c *ck) {
		for when, s := range map[string]screen{"groups on": s6, "groups off": s7} {
			c.notef("%s: %q", when, colHeader(s))
			if !strings.HasPrefix(colHeader(s), "TICKER ▲") || strings.Contains(colHeader(s), "▼") {
				c.failf("%s: column header %q", when, colHeader(s))
			}
		}
	})
	crit(e, "S9.42", "not-found row in the first group, ticker order, g: it is the last row", func(c *ck) {
		got := listOrder(s7, moversKnown)
		if got != moversTicker {
			c.failf("after g: list %q, want %q (AAAA3 last)", got, moversTicker)
		}
	})
	crit(e, "S9.8", "`?` lists q, r, s, g, the cursor keys and ? with their actions", func(c *ck) {
		c.notef("help screen body %q", viewBody(sh))
		for _, en := range []struct {
			keys   []string
			action string
		}{
			{[]string{"q"}, "quit"}, {[]string{"r"}, "refresh"}, {[]string{"s"}, "sort"}, {[]string{"g"}, "group"},
			{[]string{"j", "↓", "down"}, ""}, {[]string{"k", "↑", "up"}, ""}, {[]string{"?"}, "help"},
		} {
			found := false
			for _, l := range sh.lines {
				ll := strings.ToLower(l)
				if !strings.Contains(ll, en.action) {
					continue
				}
				for _, k := range en.keys {
					if regexp.MustCompile(`(^|[^a-z])`+regexp.QuoteMeta(k)+`($|[^a-z])`).MatchString(ll) &&
						len(strings.Fields(ll)) > 1 {
						found = true
					}
				}
			}
			if !found {
				c.failf("no line lists %v with an action %q", en.keys, en.action)
			}
		}
		if listOrder(sx, moversKnown) != moversTicker {
			c.notef("after x the list reads %q", listOrder(sx, moversKnown))
		}
	})
	crit(e, "S9.43", "groups off, quit, start again: the group headers are shown", func(c *ck) {
		c.notef("before quitting: headers %q; after the new start: headers %q, status %q", headersOn(sx, moversGroups), headersOn(s9, moversGroups), statusLine(s9))
		if len(headersOn(sx, moversGroups)) != 0 {
			c.failf("set-up: groups were not off when the view was quit")
		}
		if len(headersOn(s9, moversGroups)) != 2 {
			c.failf("after a new start: headers %q, want both", headersOn(s9, moversGroups))
		}
		if strings.Contains(statusLine(s9), "no groups") {
			c.failf("after a new start the status line says `no groups`: %q", statusLine(s9))
		}
	})
}

// Outside the criteria (recorded; asserted only what 7.3 states plainly): g
// with no groups in the config, g with only tickers outside groups, g while
// scrolled, g then s then g, the sort mark on a narrow terminal where the
// change value is dropped, `· no groups` on a narrow status line, 20 tickers.
func TestVerifyMovers_Observations(t *testing.T) {
	t.Parallel()
	t.Run("no_groups_in_config", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, "outside the criteria: g with no groups, only tickers outside groups", "tickers = [\"MSFT\", \"PETR4\", \"AAPL\"]\n")
		v := e.openView(nil)
		s0, _ := v.waitStable("rows", 15*time.Second, 400*time.Millisecond, rowsShown([]string{"MSFT", "PETR4", "AAPL"}))
		s1, changed := v.pressAndSettle([]byte("g"), "g")
		v.logScreen("SCREEN AFTER g", s1, nil)
		s2, _ := v.pressAndSettle([]byte("g"), "g again")
		v.quit([]byte("q"), "q")
		crit(e, "g without groups", "recorded", func(c *ck) {
			c.notef("before: %q; after g (changed: %v): list %q status %q; after g again: status %q",
				statusLine(s0), changed, listOrder(s1, []string{"MSFT", "PETR4", "AAPL"}), statusLine(s1), statusLine(s2))
			if listOrder(s1, []string{"MSFT", "PETR4", "AAPL"}) != "MSFT PETR4 AAPL" {
				c.failf("the list changed order after g: %q", listOrder(s1, []string{"MSFT", "PETR4", "AAPL"}))
			}
		})
	})
	t.Run("scrolled_and_gsg", func(t *testing.T) {
		t.Parallel()
		cfg, _ := scrollConfig()
		all := cfg.all()
		e := newEnv(t, "outside the criteria: g while scrolled; g s g", cfg.String())
		v := e.openViewSized(120, 15, nil)
		v.waitStable("rows", 15*time.Second, 400*time.Millisecond, func(s screen) bool {
			return rowsShown(all[:2])(s) && strings.Contains(statusLine(s), "rows ")
		})
		for i := 0; i < 5; i++ {
			v.pressAndSettle([]byte("j"), "j")
		}
		sScrolled := v.snap()
		v.logScreen("SCREEN SCROLLED BY 5", sScrolled, nil)
		sg, _ := v.pressAndSettle([]byte("g"), "g (scrolled)")
		v.logScreen("SCREEN AFTER g (scrolled)", sg, nil)
		ss, _ := v.pressAndSettle([]byte("s"), "s")
		v.logScreen("SCREEN AFTER s", ss, nil)
		sg2, _ := v.pressAndSettle([]byte("g"), "g")
		v.logScreen("SCREEN AFTER g", sg2, nil)
		v.quit([]byte("q"), "q")
		crit(e, "g while scrolled, g s g", "recorded", func(c *ck) {
			c.notef("scrolled: top %q status %q", screenLineUnder(sScrolled, 0), statusLine(sScrolled))
			c.notef("after g: top %q status %q", screenLineUnder(sg, 0), statusLine(sg))
			c.notef("after s: top %q status %q header %q", screenLineUnder(ss, 0), statusLine(ss), colHeader(ss))
			c.notef("after g: top %q status %q header %q", screenLineUnder(sg2, 0), statusLine(sg2), colHeader(sg2))
		})
	})
	t.Run("narrow", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, "outside the criteria: the sort mark and `· no groups` on narrow terminals", moversConfig())
		moversSource(e)
		v := e.openView(nil)
		v.waitStable("rows", 15*time.Second, 400*time.Millisecond, moversReady)
		v.pressAndSettle([]byte("s"), "s")
		v.pressAndSettle([]byte("g"), "g")
		var out []string
		for _, w := range []int{120, 90, 70, 60, 50, 45, 40, 35, 30, 25, 20} {
			s := v.resizeAndSettle(w, 40)
			out = append(out, fmt.Sprintf("%d: header %q | status %q", w, colHeader(s), statusLine(s)))
			v.logScreen(fmt.Sprintf("SCREEN %dx40 (day change, groups off)", w), s, nil)
		}
		v.resizeAndSettle(40, 40)
		st, _ := v.pressAndSettle([]byte("s"), "s (to ticker)")
		out = append(out, fmt.Sprintf("40, ticker: header %q | status %q", colHeader(st), statusLine(st)))
		v.quit([]byte("q"), "q")
		crit(e, "narrow", "recorded", func(c *ck) {
			for _, o := range out {
				c.notef("%s", o)
			}
		})
	})
	t.Run("twenty_tickers", func(t *testing.T) {
		t.Parallel()
		cfg := cfgSpec{groups: []groupSpec{{"Um", eighteen[:9]}, {"Dois", append(append([]string(nil), eighteen[9:]...), "KO", "PEP")}}}
		all := cfg.all()
		e := newEnv(t, "outside the criteria: 20 tickers, g and s", cfg.String())
		v := e.openView(nil)
		v.waitStable("rows", 15*time.Second, 400*time.Millisecond, rowsShown(all))
		sg := v.press([]byte("g"), "g")
		ss := v.press([]byte("s"), "s")
		v.quit([]byte("q"), "q")
		crit(e, "20 tickers", "g: 20 rows, no headers; s: sorted by percent, highest first", func(c *ck) {
			if n := len(strings.Fields(listOrder(sg, all))); n != 20 {
				c.failf("after g: %d rows", n)
			}
			if len(headersOn(sg, cfg.groups)) != 0 {
				c.failf("after g: headers %q", headersOn(sg, cfg.groups))
			}
			prev := 1e9
			for _, tk := range strings.Fields(listOrder(ss, all)) {
				_, p, ok := rowParts(ss, tk)
				if !ok || len(p.rest) < 2 {
					continue
				}
				var x float64
				fmt.Sscanf(strings.NewReplacer(",", ".", "%", "", "+", "").Replace(p.rest[1]), "%g", &x)
				if x > prev+1e-9 {
					c.failf("after s: %s %s after a lower percent", tk, p.rest[1])
				}
				prev = x
			}
			c.notef("after s: %q; status %q", listOrder(ss, all), statusLine(ss))
		})
	})
}
