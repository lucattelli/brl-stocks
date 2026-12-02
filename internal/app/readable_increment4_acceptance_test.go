package app_test

// Acceptance tests of slice 6 (readable list), increment 4: what a status
// line too wide for the screen leaves out (spec 7.3 "Status line"): in this
// order the help hint, `updated`, the sort, the row range; market states,
// warnings and the time of the next attempt stay; the sort is left out
// before a warning is cut. Written from docs/spec.md and the view's test
// boundary before the implementation; they reuse the helpers of the earlier
// acceptance tests.
//
// Widths come from frames alone (design, "Styling", "Widths"): the whole
// status line is read at a terminal far wider than it, split into its parts
// at the separator ` · `, and the width of a line with only some of the
// parts is the width of those parts joined in their order.

import (
	"strings"
	"testing"
	"time"

	"github.com/lucattelli/brl-stocks/internal/provider"
)

// ---------------------------------------------------------------------------
// Reading the parts of a status line
// ---------------------------------------------------------------------------

func isHelpPart(s string) bool    { return s == "? help" }
func isUpdatedPart(s string) bool { return strings.HasPrefix(s, "updated ") }
func isSortPart(s string) bool    { return strings.HasPrefix(s, "sort: ") }
func isRangePart(s string) bool   { return rowRange.MatchString(s) }
func isStatePart(s string) bool {
	for _, end := range []string{" open", " closed", " unknown"} {
		if strings.HasSuffix(s, end) && (strings.Contains(s, "B3") || strings.Contains(s, "US")) {
			return true
		}
	}
	return false
}

// wholeStatus is the status line read at a terminal far wider than it, with
// its parts.
type wholeStatus struct {
	line  string
	parts []string
}

func readWhole(t *testing.T, d drawn) wholeStatus {
	t.Helper()
	st := statusOf(t, d)
	if cells(st) >= wideStatus {
		t.Fatalf("given not established: the status line fills all %d columns, so it may be cut: %q", wideStatus, st)
	}
	return wholeStatus{line: st, parts: statusSegments(st)}
}

// part returns the one part of the whole line that is, failing the test
// when the line has none.
func (w wholeStatus) part(t *testing.T, what string, is func(string) bool) string {
	t.Helper()
	for _, p := range w.parts {
		if is(p) {
			return p
		}
	}
	t.Fatalf("given not established: the whole status line has no %s: %q", what, w.line)
	return ""
}

// width is the width of the line with only the parts keep keeps.
func (w wholeStatus) width(keep func(string) bool) int {
	var kept []string
	for _, p := range w.parts {
		if keep(p) {
			kept = append(kept, p)
		}
	}
	return cells(strings.Join(kept, " · "))
}

// between are the widths of a given "too narrow for hi, wide enough for
// lo": lo and hi-1.
func between(t *testing.T, lo, hi int) []int {
	t.Helper()
	if lo >= hi {
		t.Fatalf("given not established: the narrower line (%d cells) is not narrower than the wider (%d)", lo, hi)
	}
	if lo == hi-1 {
		return []int{lo}
	}
	return []int{lo, hi - 1}
}

// statusAtWidth resizes the terminal to width by height and returns the
// status line of the idle frame after it.
func statusAtWidth(t *testing.T, v *viewRun, width, height int) string {
	t.Helper()
	v.resize(width, height)
	d := v.settled()
	st := statusOf(t, d)
	t.Logf("at %d columns the status line reads %q", width, st)
	return st
}

// wideView opens the view on the case's watchlist, both markets open, at a
// terminal far wider than the status line, and reads the whole line.
func wideView(t *testing.T, config string) (*viewRun, wholeStatus) {
	t.Helper()
	w := newWorld(t, bothOpen, config)
	loadTwenty(w.src, w.now)
	v := openSized(t, w, wideStatus, viewHeight)
	return v, readWhole(t, v.settled())
}

func not(f func(string) bool) func(string) bool { return func(s string) bool { return !f(s) } }

func and(fs ...func(string) bool) func(string) bool {
	return func(s string) bool {
		for _, f := range fs {
			if !f(s) {
				return false
			}
		}
		return true
	}
}

// ---------------------------------------------------------------------------
// S9 - The status line on a narrow terminal
// ---------------------------------------------------------------------------

// S9.22 [view] Given a terminal too narrow for the whole status line but
// wide enough for it without the help hint, when the view is drawn, then the
// status line has no `? help`. (D127)
func TestS9_22_View_NarrowStatusLineLeavesOutTheHelpHint(t *testing.T) {
	for _, c := range fullCases {
		t.Run(c.name, func(t *testing.T) {
			// Given
			v, whole := wideView(t, c.config)
			whole.part(t, "help hint", isHelpPart)
			for _, width := range between(t, whole.width(not(isHelpPart)), cells(whole.line)) {
				// When
				st := statusAtWidth(t, v, width, viewHeight)

				// Then
				if strings.Contains(st, "? help") {
					t.Errorf("at %d columns (whole line %d) the status line shows `? help`: %q", width, cells(whole.line), st)
				}
			}
		})
	}
}

// S9.29 [view] Given a terminal too narrow for the whole status line but
// wide enough for it without the help hint, when the view is drawn, then the
// status line shows `updated`. (D127)
func TestS9_29_View_NarrowStatusLineKeepsUpdatedFirst(t *testing.T) {
	for _, c := range fullCases {
		t.Run(c.name, func(t *testing.T) {
			// Given
			v, whole := wideView(t, c.config)
			whole.part(t, "help hint", isHelpPart)
			updated := whole.part(t, "`updated`", isUpdatedPart)
			for _, width := range between(t, whole.width(not(isHelpPart)), cells(whole.line)) {
				// When
				st := statusAtWidth(t, v, width, viewHeight)

				// Then
				if !strings.Contains(st, updated) {
					t.Errorf("at %d columns (whole line %d) the status line does not show %q: %q", width, cells(whole.line), updated, st)
				}
			}
		})
	}
}

// S9.23 [view] Given a terminal too narrow for the status line without the
// help hint but wide enough for it without the help hint and `updated`, when
// the view is drawn, then the status line has no `updated`. (D127)
func TestS9_23_View_NarrowerStatusLineLeavesOutUpdated(t *testing.T) {
	for _, c := range fullCases {
		t.Run(c.name, func(t *testing.T) {
			// Given
			v, whole := wideView(t, c.config)
			whole.part(t, "help hint", isHelpPart)
			whole.part(t, "`updated`", isUpdatedPart)
			lo := whole.width(and(not(isHelpPart), not(isUpdatedPart)))
			for _, width := range between(t, lo, whole.width(not(isHelpPart))) {
				// When
				st := statusAtWidth(t, v, width, viewHeight)

				// Then
				if strings.Contains(st, "updated") {
					t.Errorf("at %d columns (whole line %d) the status line shows `updated`: %q", width, cells(whole.line), st)
				}
			}
		})
	}
}

// S9.30 [view] Given a terminal too narrow for the status line without the
// help hint but wide enough for it without the help hint and `updated`, when
// the view is drawn, then the status line shows the sort. (D127)
func TestS9_30_View_NarrowerStatusLineKeepsTheSort(t *testing.T) {
	for _, c := range fullCases {
		t.Run(c.name, func(t *testing.T) {
			// Given
			v, whole := wideView(t, c.config)
			whole.part(t, "help hint", isHelpPart)
			whole.part(t, "`updated`", isUpdatedPart)
			sort := whole.part(t, "sort", isSortPart)
			lo := whole.width(and(not(isHelpPart), not(isUpdatedPart)))
			for _, width := range between(t, lo, whole.width(not(isHelpPart))) {
				// When
				st := statusAtWidth(t, v, width, viewHeight)

				// Then
				if !strings.Contains(st, sort) {
					t.Errorf("at %d columns (whole line %d) the status line does not show the sort %q: %q", width, cells(whole.line), sort, st)
				}
			}
		})
	}
}

// S9.33 [view] Given a list that does not fit the screen and a terminal too
// narrow for the status line with its sort but wide enough for the market
// states and the row range, when the view is drawn, then the status line
// shows the row range. (D127)
func TestS9_33_View_NarrowStatusLineKeepsTheRowRange(t *testing.T) {
	for _, c := range []struct {
		name, config string
		tickers      []string
		rows         int // on screen
	}{
		{"criterion", plainConfig, []string{"PETR4", "VALE3", "AAPL"}, 2},
		{"20 tickers", twentyConfig(), twentyTickers(), 10},
	} {
		t.Run(c.name, func(t *testing.T) {
			// Given: a screen with room for fewer rows than the list holds
			h := heightFor(t, c.config, c.tickers, c.rows)
			w := newWorld(t, bothOpen, c.config)
			loadTwenty(w.src, w.now)
			v := openSized(t, w, wideStatus, h)
			d := v.settled()
			if got := rowTickers(d.text(), c.tickers...); len(got) == 0 || len(got) >= len(c.tickers) {
				t.Fatalf("given not established: %d of %d rows on a screen of %d lines", len(got), len(c.tickers), h)
			}
			whole := readWhole(t, d)
			whole.part(t, "market states", isStatePart)
			whole.part(t, "sort", isSortPart)
			rng := whole.part(t, "row range", isRangePart)
			lo := whole.width(func(s string) bool { return isStatePart(s) || isRangePart(s) })
			hi := whole.width(func(s string) bool { return isStatePart(s) || isRangePart(s) || isSortPart(s) })
			for _, width := range between(t, lo, hi) {
				// When
				st := statusAtWidth(t, v, width, h)

				// Then
				if !strings.Contains(st, rng) {
					t.Errorf("at %d columns (market states and range %d, with the sort %d) the status line does not show the row range %q: %q", width, lo, hi, rng, st)
				}
			}
		})
	}
}

// S9.46 [view] Given a block and a terminal too narrow for the whole status
// line but wide enough for the market states and the time of the next
// attempt, when the view is drawn, then the status line shows the time of
// the next attempt. (D38, D131)
func TestS9_46_View_NarrowStatusLineKeepsTheNextAttempt(t *testing.T) {
	for _, c := range fullCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: a cache from a print a minute ago; then the source
			// refuses (rate limit): a block whose first wait is 5 minutes
			w := newWorld(t, bothOpen, c.config)
			loadTwenty(w.src, w.now)
			w.prime(instruments(c.tickers...)...)
			w.advance(2 * time.Minute)
			w.src.failAll(provider.RateLimited)
			next := hhmm(w.now.Add(5 * time.Minute))
			v := openSized(t, w, wideStatus, viewHeight)
			whole := readWhole(t, v.settled())
			whole.part(t, "market states", isStatePart)
			attempt := whole.part(t, "time of the next attempt ("+next+")", func(s string) bool { return strings.Contains(s, next) })
			lo := whole.width(func(s string) bool { return isStatePart(s) || s == attempt })
			for _, width := range between(t, lo, cells(whole.line)) {
				// When
				st := statusAtWidth(t, v, width, viewHeight)

				// Then
				if !strings.Contains(st, attempt) {
					t.Errorf("at %d columns (market states and next attempt %d, whole line %d) the status line does not show %q: %q", width, lo, cells(whole.line), attempt, st)
				}
			}
		})
	}
}

// ---------------------------------------------------------------------------
// S12 - No config yet
// ---------------------------------------------------------------------------

// noConfigWhole opens the view with no config file and reads the whole
// status line and its warning: the parts that are none of the others.
func noConfigWhole(t *testing.T) (*viewRun, wholeStatus, []string) {
	t.Helper()
	v, _ := noConfigView(t)
	v.settled()
	v.resize(wideStatus, viewHeight)
	whole := readWhole(t, v.settled())
	whole.part(t, "market states", isStatePart)
	whole.part(t, "sort", isSortPart)
	var warning []string
	for _, p := range whole.parts {
		if !isStatePart(p) && !isSortPart(p) && !isRangePart(p) && !isUpdatedPart(p) && !isHelpPart(p) {
			warning = append(warning, p)
		}
	}
	if len(warning) == 0 || !strings.Contains(strings.Join(warning, " · "), "config") {
		t.Fatalf("given not established: no warning about the config in the status line: %q", whole.line)
	}
	return v, whole, warning
}

// noConfigWidths: too narrow for the status line with its sort, wide enough
// for the market states and the whole warning.
func noConfigWidths(t *testing.T, whole wholeStatus) (lo, hi int, widths []int) {
	t.Helper()
	statesAndWarning := not(func(s string) bool { return isSortPart(s) || isRangePart(s) || isUpdatedPart(s) || isHelpPart(s) })
	lo = whole.width(statesAndWarning)
	hi = whole.width(func(s string) bool { return statesAndWarning(s) || isSortPart(s) })
	return lo, hi, between(t, lo, hi)
}

// S12.7 [view] Given no file at the default config path and a terminal too
// narrow for the status line with its sort but wide enough for the market
// states and the whole warning, when the view is drawn, then the status line
// does not show the sort. (D95, D127)
func TestS12_7_View_NarrowStatusLineLeavesOutTheSortBeforeTheWarning(t *testing.T) {
	// Given
	v, whole, _ := noConfigWhole(t)
	sort := whole.part(t, "sort", isSortPart)
	lo, hi, widths := noConfigWidths(t, whole)
	for _, width := range widths {
		// When
		st := statusAtWidth(t, v, width, viewHeight)

		// Then
		if strings.Contains(st, sort) || strings.Contains(st, "sort:") {
			t.Errorf("at %d columns (states and warning %d, with the sort %d) the status line shows the sort %q: %q", width, lo, hi, sort, st)
		}
	}
}

// S12.8 [view] Given no file at the default config path and a terminal too
// narrow for the status line with its sort but wide enough for the market
// states and the whole warning, when the view is drawn, then the status line
// shows the whole warning. (D95, D127)
func TestS12_8_View_NarrowStatusLineKeepsTheWholeWarning(t *testing.T) {
	// Given
	v, whole, warning := noConfigWhole(t)
	lo, hi, widths := noConfigWidths(t, whole)
	for _, width := range widths {
		// When
		st := statusAtWidth(t, v, width, viewHeight)

		// Then
		for _, s := range warning {
			if !strings.Contains(st, s) {
				t.Errorf("at %d columns (states and warning %d, with the sort %d) the status line does not show the warning %q whole: %q", width, lo, hi, s, st)
			}
		}
	}
}
