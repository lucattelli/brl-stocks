//go:build verification && linux

// Slice 6 (readable list), increments 3 and 4: the status line's parts (S9.18,
// S9.19, S9.21, S9.24, S9.31, S9.44, S9.45) and a narrow status line (S9.22,
// S9.23, S9.29, S9.30, S9.33, S9.46, S12.7, S12.8), through the real build on
// a pseudo-terminal read through the terminal emulator. Widths are never fixed
// numbers: each is derived from the whole status line read at 200 columns, cut
// into its parts at ` · `. Written from docs/spec.md and this folder only. See
// README.md.
package verification

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// statusParts cuts a status line into its parts. The market states are two
// parts (`● B3 open`, `○ US closed`).
func statusParts(st string) []string {
	if st == "" {
		return nil
	}
	return strings.Split(st, " · ")
}

// joinParts joins the parts of the whole line whose kind is kept, as the line
// the spec names ("the status line without the help hint" ...).
func joinParts(parts []string, drop ...string) string {
	var out []string
	for _, p := range parts {
		skip := false
		for _, d := range drop {
			if partKind(p) == d {
				skip = true
			}
		}
		if !skip {
			out = append(out, p)
		}
	}
	return strings.Join(out, " · ")
}

// partKind names a part of the status line: states, sort, range, next,
// updated, help, or warning.
func partKind(p string) string {
	switch {
	case strings.HasPrefix(p, "● ") || strings.HasPrefix(p, "○ "):
		return "states"
	case strings.HasPrefix(p, "sort: "):
		return "sort"
	case strings.HasPrefix(p, "rows "):
		return "range"
	case strings.HasPrefix(p, "next attempt "):
		return "next"
	case strings.HasPrefix(p, "updated "):
		return "updated"
	case p == "? help":
		return "help"
	}
	return "warning"
}

func hasKind(st, kind string) bool {
	for _, p := range statusParts(st) {
		if partKind(p) == kind {
			return true
		}
	}
	return false
}

// eighteen are 18 B3 and US tickers of the stand-in.
var eighteen = []string{"PETR4", "VALE3", "ITUB4", "BBDC4", "ABEV3", "WEGE3", "BBAS3", "MGLU3", "SUZB3",
	"AAPL", "MSFT", "GOOG", "AMZN", "NVDA", "META", "TSLA", "NFLX", "ORCL"}

// visibleOf counts the tickers with a line on screen.
func visibleOf(s screen, tks []string) int {
	n := 0
	for _, tk := range tks {
		if tickerLine(s.lines, tk) >= 0 {
			n++
		}
	}
	return n
}

// openWide opens the view at 200 columns and the given height, and waits
// until cond holds and the screen settles.
func (e *env) openWide(rows int, extra []string, what string, cond func(s screen) bool) (*view, screen) {
	e.t.Helper()
	v := e.openViewSized(200, rows, extra)
	s, _ := v.waitStable(what, 15*time.Second, 400*time.Millisecond, cond)
	v.logScreen("SCREEN AT 200 COLUMNS", s, nil)
	return v, s
}

// quick resizes (or presses a key) and waits until the screen has been quiet
// for 150 ms (at most 1.5 s): the long checks of every width and every key.
func (v *view) quick(do func()) screen {
	do()
	last, since := v.snap().text(), time.Now()
	for t := time.Now().Add(1500 * time.Millisecond); time.Now().Before(t); time.Sleep(20 * time.Millisecond) {
		if cur := v.snap().text(); cur != last {
			last, since = cur, time.Now()
		} else if time.Since(since) >= 150*time.Millisecond {
			break
		}
	}
	return v.snap()
}

// statusAt resizes and returns the status line, logged.
func (v *view) statusAt(cols, rows int) string {
	s := v.resizeAndSettle(cols, rows)
	st := statusLine(s)
	v.e.logf("STATUS     at %dx%d: %q (%d cells)\n", cols, rows, st, runeLen(st))
	return st
}

var rangeRE = regexp.MustCompile(`^rows (\d+)–(\d+) of (\d+) (↑↓|↑|↓)$`)

// ---------------------------------------------------------------------------
// The parts (increment 3).
// ---------------------------------------------------------------------------

// S9.18 [view] Given a config with 18 tickers and no group, on a screen with
// room for 16 of them, when the view starts, then the status line shows
// `rows 1–16 of 18 ↓`. (D127)
// The height with room for 16 is found by opening the view at heights from
// 16 to 24 lines and counting the rows on screen; the check asserts on the
// view started at that height.
// S9.19 [view] Given a list that fits the screen, when the view is drawn, then
// the status line shows no row range. (D127)
// S9.21 [view] Given a terminal wide enough for the whole status line, when the
// view is drawn, then the status line ends with `? help`. (D127)
// S9.24 [view] Given a source that answered at 10:42 local time today, when
// the view is drawn at full width, then the status line shows `updated
// 10:42`. (D127, D130) The child runs with TZ=UTC; the minute of the
// stand-in's answers is the wanted time.
func TestVerifyReadable3_RangeHelpUpdated(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "S9.18, S9.19, S9.21, S9.24 (view)", cfgSpec{top: eighteen}.String())
	type obs struct {
		rows, shown int
		st          string
	}
	var all []obs
	var s16 obs
	found := false
	for h := 16; h <= 24; h++ {
		v := e.openViewSized(120, h, nil)
		s, _ := v.waitStable(fmt.Sprintf("rows with prices at 120x%d", h), 15*time.Second, 400*time.Millisecond, func(s screen) bool {
			return rowsShown(eighteen[:1])(s) && strings.Contains(statusLine(s), "sort:")
		})
		v.logScreen(fmt.Sprintf("SCREEN 120x%d", h), s, nil)
		v.quit([]byte("q"), "q")
		o := obs{h, visibleOf(s, eighteen), statusLine(s)}
		all = append(all, o)
		e.logf("OBSERVED   120x%d: %d rows on screen; status %q\n", h, o.shown, o.st)
		if o.shown == 16 && !found {
			s16, found = o, true
		}
	}
	start := time.Now()
	v, s := e.openWide(40, nil, "all 18 rows and `? help`", func(s screen) bool {
		return rowsShown(eighteen)(s) && strings.HasSuffix(statusLine(s), "? help")
	})
	full := v.statusAt(120, 40)
	r := v.quit([]byte("q"), "q")
	e.wantExit(result{exit: r.exit}, 0)

	crit(e, "S9.18", "18 tickers, room for 16: `rows 1–16 of 18 ↓`", func(c *ck) {
		if !found {
			c.failf("no height from 16 to 24 lines showed exactly 16 rows: %v", all)
			return
		}
		c.notef("at 120x%d: %d rows, status %q", s16.rows, s16.shown, s16.st)
		if !strings.Contains(s16.st, "rows 1–16 of 18 ↓") {
			c.failf("status line %q, want `rows 1–16 of 18 ↓`", s16.st)
		}
	})
	crit(e, "S9.19", "a list that fits: no row range", func(c *ck) {
		st := statusLine(s)
		c.notef("at 200x40 (18 rows shown: %v): %q; at 120x40: %q", visibleOf(s, eighteen) == 18, st, full)
		if hasKind(st, "range") || hasKind(full, "range") || strings.Contains(st+full, "rows ") {
			c.failf("a row range in %q or %q", st, full)
		}
		for _, o := range all {
			if o.shown == 18 && hasKind(o.st, "range") {
				c.failf("at 120x%d all 18 rows fit, yet the status line has a range: %q", o.rows, o.st)
			}
		}
	})
	crit(e, "S9.21", "wide enough for the whole status line: it ends with `? help`", func(c *ck) {
		st := statusLine(s)
		c.notef("at 200 columns: %q", st)
		if !strings.HasSuffix(st, "? help") {
			c.failf("status line %q does not end with `? help`", st)
		}
	})
	crit(e, "S9.24", "a source that answered at HH:MM today: `updated HH:MM` at full width", func(c *ck) {
		var want []string
		// Every answer of this check's runs: the views before kept the cache.
		for _, rc := range e.src.requests() {
			if rc.Status == 200 && rc.AnsweredMS > 0 {
				want = append(want, time.UnixMilli(rc.AnsweredMS).UTC().Format("15:04"))
			}
		}
		c.notef("answered at %v (since %s); status at 120 columns %q", uniq(want), start.UTC().Format("15:04:05"), full)
		ok := false
		for _, w := range want {
			if strings.Contains(full, "updated "+w) {
				ok = true
			}
		}
		if !ok {
			c.failf("status line %q, want `updated HH:MM` with the minute of an answer %v", full, uniq(want))
		}
	})
}

func uniq(l []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, x := range l {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

// S9.31 [view] Given a config with 18 tickers in 3 groups and a screen too
// short for the list, when the view is drawn, then the row range in the status
// line ends its count with `of 18`. (D127) 120 x 15: the group headers and
// their blank lines are not counted.
func TestVerifyReadable3_S9_31_RangeCountsRows(t *testing.T) {
	t.Parallel()
	cfg := cfgSpec{groups: []groupSpec{{"Um", eighteen[:6]}, {"Dois", eighteen[6:12]}, {"Tres", eighteen[12:]}}}
	e := newEnv(t, "S9.31 (view)", cfg.String())
	v := e.openViewSized(120, 15, nil)
	s, _ := v.waitStable("the first rows and a row range", 15*time.Second, 400*time.Millisecond, func(s screen) bool {
		return rowsShown(eighteen[:3])(s) && strings.Contains(statusLine(s), "rows ")
	})
	v.logScreen("SCREEN 120x15", s, nil)
	r := v.quit([]byte("q"), "q")
	e.wantExit(result{exit: r.exit}, 0)
	crit(e, "S9.31", "the row range ends its count with `of 18`", func(c *ck) {
		st := statusLine(s)
		var rg string
		for _, p := range statusParts(st) {
			if partKind(p) == "range" {
				rg = p
			}
		}
		m := rangeRE.FindStringSubmatch(rg)
		c.notef("status %q; range %q; %d rows on screen", st, rg, visibleOf(s, eighteen))
		if m == nil || m[3] != "18" {
			c.failf("range %q in %q, want `rows a–b of 18 ...`", rg, st)
			return
		}
		if m[2] != fmt.Sprint(visibleOf(s, eighteen)) {
			c.notef("the range's end %s and the rows on screen %d differ", m[2], visibleOf(s, eighteen))
		}
	})
}

// shiftCacheDays moves every time in the cache file back by d days. The only
// way to have a cache "fetched on an earlier day" without waiting a day: the
// file the tool keeps is edited, its form read from the file itself.
var rfc3339InJSON = regexp.MustCompile(`"(\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(?:\.\d+)?Z)"`)

func (e *env) shiftCacheDays(days int) {
	e.t.Helper()
	dir := filepath.Join(e.cacheHome, "brl-stocks")
	ents, err := os.ReadDir(dir)
	if err != nil {
		e.t.Fatalf("cache folder: %v", err)
	}
	for _, en := range ents {
		if !strings.HasSuffix(en.Name(), ".json") {
			continue
		}
		p := filepath.Join(dir, en.Name())
		b, _ := os.ReadFile(p)
		out := rfc3339InJSON.ReplaceAllStringFunc(string(b), func(q string) string {
			t, err := time.Parse(time.RFC3339Nano, strings.Trim(q, `"`))
			if err != nil || t.Year() < 2000 {
				return q
			}
			return `"` + t.AddDate(0, 0, -days).Format(time.RFC3339Nano) + `"`
		})
		if err := os.WriteFile(p, []byte(out), 0o644); err != nil {
			e.t.Fatalf("cache: %v", err)
		}
		e.logf("\nCACHE      %s: every time moved back %d days\n", p, days)
	}
}

// S9.44 [view] Given a cache whose quotes were fetched on an earlier day and a
// source that cannot be reached, when the view is drawn at full width, then the
// status line shows `updated` followed by that day as `DD/MM`. (D130)
// S9.45 [view] Given no cache and a source that cannot be reached, when the
// view is drawn, then the status line has no `updated`. (D130)
// S9.44: `print` leaves the cache, its times are moved back two days, the
// stand-in is stopped. Outside the criteria: `updated` after a failed refresh
// on a cache of today (the cache's minute is wanted, 7.3: "one read from the
// cache at start included").
func TestVerifyReadable3_UpdatedFromCache(t *testing.T) {
	t.Parallel()
	t.Run("S9_44_earlier_day", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, "S9.44 (view)", "tickers = [\"PETR4\", \"AAPL\"]\n")
		p := e.run("print")
		e.wantExit(p, 0)
		var last time.Time
		for _, rc := range p.reqs {
			if t := time.UnixMilli(rc.AnsweredMS); t.After(last) {
				last = t
			}
		}
		e.shiftCacheDays(2)
		e.src.stop()
		v := e.openView(nil)
		s, _ := v.waitStable("rows from the cache and the error line", 15*time.Second, 400*time.Millisecond, func(s screen) bool {
			return rowsShown([]string{"PETR4", "AAPL"})(s) && len(errorLines(s)) == 1
		})
		v.logScreen("SCREEN 120x40", s, nil)
		r := v.quit([]byte("q"), "q")
		e.wantExit(result{exit: r.exit}, 0)
		want := "updated " + last.UTC().AddDate(0, 0, -2).Format("02/01")
		crit(e, "S9.44", "a cache from an earlier day: `updated DD/MM`", func(c *ck) {
			st := statusLine(s)
			c.notef("status %q; want %q", st, want)
			if !strings.Contains(st, want) {
				c.failf("status line %q, want %q", st, want)
			}
		})
	})
	t.Run("S9_45_no_cache", func(t *testing.T) {
		t.Parallel()
		for _, variant := range []string{"status_503", "no_connection"} {
			variant := variant
			t.Run(variant, func(t *testing.T) {
				e := newEnv(t, "S9.45 (view; "+variant+")", "tickers = [\"PETR4\", \"AAPL\"]\n")
				if variant == "status_503" {
					e.setSource(state{Status: 503}, "every request 503")
				} else {
					e.src.stop()
				}
				v, s := e.openWide(40, nil, "the error line and `? help`", func(s screen) bool {
					return len(errorLines(s)) == 1 && strings.HasSuffix(statusLine(s), "? help")
				})
				v.quit([]byte("q"), "q")
				crit(e, "S9.45", "no cache, unreachable: no `updated`", func(c *ck) {
					st := statusLine(s)
					c.notef("status at 200 columns %q", st)
					if strings.Contains(st, "updated") {
						c.failf("status line %q has `updated`", st)
					}
				})
			})
		}
	})
	t.Run("observed_updated_after_failed_refresh", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, "outside the criteria: updated after a failed refresh", "refresh_seconds = 10\ntickers = [\"PETR4\", \"AAPL\"]\n")
		p := e.run("print")
		var last time.Time
		for _, rc := range p.reqs {
			if t := time.UnixMilli(rc.AnsweredMS); t.After(last) {
				last = t
			}
		}
		e.sleep(pastInterval, "the cache older than the interval")
		e.setSource(state{Status: 503}, "every request 503")
		v := e.openView(nil)
		s, _ := v.waitStable("stale rows and the error line", 15*time.Second, 400*time.Millisecond, func(s screen) bool {
			return len(errorLines(s)) == 1 && strings.Contains(statusLine(s), "updated")
		})
		v.logScreen("SCREEN 120x40", s, nil)
		v.quit([]byte("q"), "q")
		crit(e, "updated after a failed refresh", "`updated` keeps the cache's minute", func(c *ck) {
			st := statusLine(s)
			want := "updated " + last.UTC().Format("15:04")
			c.notef("status %q; cache fetched at %s", st, last.UTC().Format("15:04:05"))
			if !strings.Contains(st, want) {
				c.failf("status line %q, want %q", st, want)
			}
		})
	})
}

// ---------------------------------------------------------------------------
// A narrow status line (increment 4).
// ---------------------------------------------------------------------------

// S9.22 [view] Given a terminal too narrow for the whole status line but wide
// enough for it without the help hint, when the view is drawn, then the status
// line has no `? help`. (D127)
// S9.29 [view] ... the same terminal ... then the status line shows `updated`.
// (D127)
// S9.23 [view] Given a terminal too narrow for the status line without the
// help hint but wide enough for it without the help hint and `updated`, when
// the view is drawn, then the status line has no `updated`. (D127)
// S9.30 [view] ... the same terminal ... then the status line shows the sort.
// (D127)
// S9.33 [view] Given a list that does not fit the screen and a terminal too
// narrow for the status line with its sort but wide enough for the market
// states and the row range, when the view is drawn, then the status line shows
// the row range. (D127)
// The 18 tickers on 15 lines: the whole line holds states, sort, range,
// updated and help. Each criterion's widths: both ends of its interval,
// resized from 200 columns and started at that width. Outside the criteria:
// every width from 120 down to 20, resized one column at a time: the parts
// leave in the order of 7.3 and no line is wider than the screen.
func TestVerifyReadable3_NarrowStatusLine(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "S9.22, S9.23, S9.29, S9.30, S9.33 (view), and every width 120 to 20", cfgSpec{top: eighteen}.String())
	v, s := e.openWide(15, nil, "a row range and `? help`", func(s screen) bool {
		return rowsShown(eighteen[:3])(s) && strings.Contains(statusLine(s), "rows ") && strings.HasSuffix(statusLine(s), "? help")
	})
	whole := statusLine(s)
	parts := statusParts(whole)
	L := runeLen(whole)
	noHelp := joinParts(parts, "help")
	noUpd := joinParts(parts, "help", "updated")
	withSort := noUpd
	statesRange := joinParts(parts, "help", "updated", "sort")
	e.logf("OBSERVED   whole %q (%d); without help %d; without help and updated %d; states and range %d\n",
		whole, L, runeLen(noHelp), runeLen(noUpd), runeLen(statesRange))
	type ob struct {
		how  string
		cols int
		st   string
	}
	var obs []ob
	widths := []int{L - 1, runeLen(noHelp), runeLen(noHelp) - 1, runeLen(noUpd), runeLen(withSort) - 1, runeLen(statesRange)}
	for _, w := range widths {
		obs = append(obs, ob{"resized", w, v.statusAt(w, 15)})
	}
	// Every width from 120 down to 20.
	every := map[int]string{}
	for w := 120; w >= 20; w-- {
		w := w
		s := v.quick(func() { v.resize(w, 15) })
		every[w] = statusLine(s)
	}
	r := v.quit([]byte("q"), "q")
	e.wantExit(result{exit: r.exit}, 0)
	for _, w := range widths {
		v := e.openViewSized(w, 15, nil)
		s, _ := v.waitStable(fmt.Sprintf("a row range at %d columns", w), 15*time.Second, 400*time.Millisecond, func(s screen) bool {
			return rowsShown(eighteen[:3])(s) && strings.Contains(statusLine(s), "rows ")
		})
		v.logScreen(fmt.Sprintf("SCREEN STARTED AT %dx15", w), s, nil)
		v.quit([]byte("q"), "q")
		obs = append(obs, ob{"started", w, statusLine(s)})
	}
	for _, o := range obs {
		e.logf("OBSERVED   %s at %d: %q (%d)\n", o.how, o.cols, o.st, runeLen(o.st))
	}
	in := func(lo, hi int) []ob { // lo <= cols < hi
		var out []ob
		for _, o := range obs {
			if o.cols >= lo && o.cols < hi {
				out = append(out, o)
			}
		}
		return out
	}
	each := func(c *ck, os []ob, cond func(st string) bool, want string) {
		if len(os) == 0 {
			c.failf("no width in the interval")
		}
		for _, o := range os {
			if !cond(o.st) {
				c.failf("%s at %d columns: %q, want %s", o.how, o.cols, o.st, want)
			}
		}
	}
	crit(e, "S9.22", "without room for `? help`: no `? help`", func(c *ck) {
		each(c, in(runeLen(noHelp), L), func(st string) bool { return !hasKind(st, "help") }, "no `? help`")
	})
	crit(e, "S9.29", "without room for `? help`: `updated` shown", func(c *ck) {
		each(c, in(runeLen(noHelp), L), func(st string) bool { return hasKind(st, "updated") }, "`updated`")
	})
	crit(e, "S9.23", "without room for `updated`: no `updated`", func(c *ck) {
		each(c, in(runeLen(noUpd), runeLen(noHelp)), func(st string) bool { return !hasKind(st, "updated") }, "no `updated`")
	})
	crit(e, "S9.30", "without room for `updated`: the sort shown", func(c *ck) {
		each(c, in(runeLen(noUpd), runeLen(noHelp)), func(st string) bool { return hasKind(st, "sort") }, "the sort")
	})
	crit(e, "S9.33", "without room for the sort, room for states and range: the range shown", func(c *ck) {
		each(c, in(runeLen(statesRange), runeLen(withSort)), func(st string) bool {
			for _, p := range statusParts(st) {
				if partKind(p) == "range" && rangeRE.MatchString(p) {
					return true
				}
			}
			return false
		}, "the whole row range")
	})
	crit(e, "every width 120 to 20", "parts leave in the order help, updated, sort, range; no line wider than the screen", func(c *ck) {
		order := []string{"help", "updated", "sort", "range"}
		for w := 120; w >= 20; w-- {
			st := every[w]
			if runeLen(st) > w {
				c.failf("at %d columns the status line is %d cells: %q", w, runeLen(st), st)
			}
			// A part may be shown only if every part after it in the order of
			// leaving is shown too; a cut part (not whole) is recorded.
			for i, k := range order {
				if !hasKind(st, k) {
					continue
				}
				for _, later := range order[i+1:] {
					if !hasKind(st, later) {
						c.failf("at %d columns %q shows %s but not %s", w, st, k, later)
					}
				}
			}
			for _, p := range statusParts(st) {
				whole := false
				for _, q := range parts {
					if p == q || (partKind(p) == "updated" && partKind(q) == "updated") {
						whole = true
					}
				}
				if !whole {
					c.notef("at %d columns a part is cut: %q in %q", w, p, st)
				}
			}
		}
		prev := ""
		for w := 120; w >= 20; w-- {
			if every[w] != prev {
				c.notef("from %d columns: %q", w, every[w])
				prev = every[w]
			}
		}
	})
}

// S9.46 [view] Given a block and a terminal too narrow for the whole status
// line but wide enough for the market states and the time of the next attempt,
// when the view is drawn, then the status line shows the time of the next
// attempt. (D38, D131) The source refuses (429) from the fetch at start, no
// cache. Widths: the states and the next attempt, and one less than the whole
// line. Outside the criteria: the whole line during the block, and narrower.
func TestVerifyReadable3_S9_46_BlockNarrow(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "S9.46 (view)", "tickers = [\"PETR4\", \"AAPL\"]\n")
	e.setSource(state{Status: 429}, "every request 429")
	v, s := e.openWide(40, nil, "the block's next attempt in the status line", func(s screen) bool {
		return hasKind(statusLine(s), "next") && strings.HasSuffix(statusLine(s), "? help")
	})
	whole := statusLine(s)
	parts := statusParts(whole)
	sn := joinParts(parts, "help", "updated", "sort", "range", "warning")
	e.logf("OBSERVED   whole during the block %q (%d); states and next attempt %q (%d)\n", whole, runeLen(whole), sn, runeLen(sn))
	var got []string
	ws := []int{runeLen(whole) - 1, runeLen(sn) + 1, runeLen(sn)}
	for _, w := range ws {
		got = append(got, v.statusAt(w, 40))
	}
	var narrower []string
	for _, w := range []int{runeLen(sn) - 1, runeLen(sn) - 10, 20} {
		narrower = append(narrower, fmt.Sprintf("%d: %q", w, v.statusAt(w, 40)))
	}
	v.quit([]byte("q"), "q")
	crit(e, "S9.46", "a block, room for the states and the next attempt: the next attempt shown", func(c *ck) {
		var next string
		for _, p := range parts {
			if partKind(p) == "next" {
				next = p
			}
		}
		for i, w := range ws {
			c.notef("at %d columns: %q", w, got[i])
			if !strings.Contains(got[i], next) {
				c.failf("at %d columns %q, want %q", w, got[i], next)
			}
		}
		c.notef("narrower: %v", narrower)
	})
}

// S12.7 [view] Given no file at the default config path and a terminal too
// narrow for the status line with its sort but wide enough for the market
// states and the whole warning, when the view is drawn, then the status line
// does not show the sort. (D95, D127)
// S12.8 [view] ... then the status line shows the whole warning. (D95, D127)
// "The status line with its sort": the whole line without `updated` and
// `? help`, which leave first. Widths: both ends of the interval.
func TestVerifyReadable3_S12_7_8_Warning(t *testing.T) {
	t.Parallel()
	e, path := noConfigEnv(t, "S12.7, S12.8 (view)", "xdg_unset")
	v, s := e.openWide(40, nil, "the example rows and the whole status line", func(s screen) bool {
		return rowsShown(exampleTickers)(s) && strings.Contains(statusLine(s), path) && strings.HasSuffix(statusLine(s), "? help")
	})
	whole := statusLine(s)
	parts := statusParts(whole)
	withSort := joinParts(parts, "help", "updated")
	noSort := joinParts(parts, "help", "updated", "sort")
	var warning string
	for _, p := range parts {
		if partKind(p) == "warning" {
			warning = p
		}
	}
	e.logf("OBSERVED   whole %q; with its sort %d; states and warning %d\n", whole, runeLen(withSort), runeLen(noSort))
	ws := []int{runeLen(noSort), runeLen(withSort) - 1}
	var got []string
	for _, w := range ws {
		got = append(got, v.statusAt(w, 40))
	}
	v.quit([]byte("q"), "q")
	for _, w := range ws {
		v := e.openViewSized(w, 40, nil)
		s, _ := v.waitStable(fmt.Sprintf("the status line at %d", w), 15*time.Second, 400*time.Millisecond, func(s screen) bool {
			return rowsShown(exampleTickers[:1])(s) && strings.Contains(statusLine(s), "config")
		})
		v.logScreen(fmt.Sprintf("SCREEN STARTED AT %dx40", w), s, nil)
		v.quit([]byte("q"), "q")
		got = append(got, statusLine(s))
	}
	ws = append(ws, ws...)
	crit(e, "S12.7", "no sort", func(c *ck) {
		for i, w := range ws {
			c.notef("at %d: %q", w, got[i])
			if hasKind(got[i], "sort") || strings.Contains(got[i], "sort:") {
				c.failf("at %d columns %q shows the sort", w, got[i])
			}
		}
	})
	crit(e, "S12.8", "the whole warning", func(c *ck) {
		for i, w := range ws {
			if !strings.Contains(got[i], warning) {
				c.failf("at %d columns %q, want the whole warning %q", w, got[i], warning)
			}
		}
	})
}

// ---------------------------------------------------------------------------
// Outside the criteria.
// ---------------------------------------------------------------------------

// The row range while scrolling to the end and back (25 tickers, 120 x 15),
// a list exactly as tall as the screen, and 20 and 25 tickers on a short
// screen. Recorded; asserted only that the range counts every row and names
// the sides that hold rows off screen.
func TestVerifyReadable3_RangeObservations(t *testing.T) {
	t.Parallel()
	cfg, _ := scrollConfig()
	all := cfg.all()
	e := newEnv(t, "outside the criteria: the row range while scrolling; exact fit; 20 and 25 tickers short", cfg.String())
	v := e.openViewSized(120, 15, nil)
	v.waitStable("a row range", 15*time.Second, 400*time.Millisecond, func(s screen) bool {
		return rowsShown(all[:2])(s) && strings.Contains(statusLine(s), "rows ")
	})
	var seq []string
	check := func(c *ck, s screen) {
		st := statusLine(s)
		var rg string
		for _, p := range statusParts(st) {
			if partKind(p) == "range" {
				rg = p
			}
		}
		m := rangeRE.FindStringSubmatch(rg)
		if m == nil || m[3] != "25" {
			c.failf("range %q in %q", rg, st)
			return
		}
		first, last := tickerLine(s.lines, all[0]) >= 0, tickerLine(s.lines, all[len(all)-1]) >= 0
		wantArrow := map[[2]bool]string{{true, false}: "↓", {false, true}: "↑", {false, false}: "↑↓"}[[2]bool{first, last}]
		if m[4] != wantArrow {
			c.failf("range %q: first row on screen %v, last %v; want %s", rg, first, last, wantArrow)
		}
	}
	crit(e, "scroll to the end and back", "range counts 25 and its arrows name the sides with rows off screen", func(c *ck) {
		for i := 0; i < 24; i++ {
			s := v.quick(func() { v.key([]byte("j"), "j") })
			seq = append(seq, statusLine(s))
			check(c, s)
		}
		for i := 0; i < 24; i++ {
			s := v.quick(func() { v.key([]byte("k"), "k") })
			seq = append(seq, statusLine(s))
			check(c, s)
		}
		prev := ""
		for i, st := range seq {
			if st != prev {
				c.notef("after key %d: %q", i+1, st)
				prev = st
			}
		}
	})
	crit(e, "exact fit and short screens", "recorded", func(c *ck) {
		for h := 30; h >= 8; h-- {
			h := h
			s := v.quick(func() { v.resize(120, h) })
			c.notef("120x%d: %d of 25 rows on screen; status %q", h, visibleOf(s, all), statusLine(s))
		}
	})
	v.resizeAndSettle(120, 40)
	r := v.quit([]byte("q"), "q")
	e.wantExit(result{exit: r.exit}, 0)
}
