package app_test

// Acceptance tests of slice 9 (the cursor row and closed rows), increment 2:
// the cursor and the scrolling list (spec 7.3 "Margin and cursor row",
// "Status line"). Written from docs/spec.md and the view's test boundary
// before the implementation; they reuse the helpers of the earlier
// acceptance tests (heightFor, openSized, cursorOn, listRows, statusOf).

import (
	"regexp"
	"strings"
	"testing"

	"github.com/lucattelli/brl-stocks/internal/deps"
)

// shortCase is a watchlist on a screen too short for it: the criterion's
// three rows with room for two, and 20 tickers with room for ten (QR1).
type shortCase struct {
	name, config string
	rows         []string
	room         int
}

var shortCases = []shortCase{
	{"criterion", plainConfig, []string{"PETR4", "VALE3", "AAPL"}, 2},
	{"20 tickers", twentyConfig(), twentyTickers(), 10},
}

// open opens the view on a screen with room for c.room rows, and returns
// the run, the height and the idle frame.
func (c shortCase) open(t *testing.T) (*viewRun, int, drawn) {
	t.Helper()
	h := heightFor(t, c.config, c.rows, c.room)
	w := newWorld(t, bothOpen, c.config)
	loadTwenty(w.src, w.now)
	v := openSized(t, w, viewWidth, h)
	d := v.settled()
	t.Logf("frame of %d lines:\n%s", h, d.text())
	if got := listRows(d.text(), c.rows...); len(got) != c.room {
		t.Fatalf("given not established: %d rows on screen, want %d", len(got), c.room)
	}
	return v, h, d
}

// S1.30 [view] Given more rows than fit the screen and the cursor on the
// last row on screen, when the down arrow is pressed, then the cursor row is
// on screen. (D121)
func TestS1_30_View_ListScrollsToKeepTheCursorInSight(t *testing.T) {
	for _, c := range shortCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: the cursor moved down to the last row on screen
			v, _, d := c.open(t)
			for i := 0; i < len(c.rows); i++ {
				vis := listRows(d.text(), c.rows...)
				if cursorOn(t, d.text()) == vis[len(vis)-1] {
					break
				}
				d = v.press(deps.KeyDown, 1)
			}
			vis := listRows(d.text(), c.rows...)
			at := cursorOn(t, d.text())
			if at != vis[len(vis)-1] || at == c.rows[len(c.rows)-1] {
				t.Fatalf("given not established: the cursor is on %s, want the last row on screen (%v), not the last of the list", at, vis)
			}

			// When
			d = v.press(deps.KeyDown, 1)
			t.Logf("after the down arrow:\n%s", d.text())

			// Then: one line starts with the cursor mark, and it is a row on
			// screen
			now := cursorOn(t, d.text())
			found := false
			for _, tk := range listRows(d.text(), c.rows...) {
				found = found || tk == now
			}
			if !found {
				t.Errorf("the cursor row %s is not among the rows on screen:\n%s", now, d.text())
			}
		})
	}
}

// S2.4 [view] Given more rows than fit the screen, when the cursor moves down
// until the list scrolls, then the summary line stays in place. (D11)
func TestS2_4_View_SummaryLineStaysWhenTheCursorScrollsTheList(t *testing.T) {
	for _, c := range shortCases {
		t.Run(c.name, func(t *testing.T) {
			// Given
			v, _, before := c.open(t)
			first := listRows(before.text(), c.rows...)[0]
			summary := lines(before.text())[0]
			if !strings.Contains(summary, "IBOV") {
				t.Fatalf("given not established: the first line is not the summary line: %q", summary)
			}

			// When: the cursor moves down until the first row on screen
			// changes
			after := before
			for i := 0; i < len(c.rows) && listRows(after.text(), c.rows...)[0] == first; i++ {
				after = v.press(deps.KeyDown, 1)
			}
			if listRows(after.text(), c.rows...)[0] == first {
				t.Fatalf("given not established: the list did not scroll as the cursor moved down:\n%s", after.text())
			}

			// Then: the same line, at the same place
			if got := lines(after.text())[0]; got != summary {
				t.Errorf("the summary line moved or changed when the list scrolled: %q, before %q", got, summary)
			}
		})
	}
}

// regexpRowRangeWithArrows is a row range with the arrows after it.
var regexpRowRangeWithArrows = regexp.MustCompile(`rows \d+–\d+ of \d+ ?[↑↓]*`)

// eighteenView opens the view on the 18 tickers with room for n rows.
func eighteenView(t *testing.T, n int) (*viewRun, drawn) {
	t.Helper()
	c := shortCase{"criterion", eighteenConfig(), eighteen, n}
	v, _, d := c.open(t)
	return v, d
}

// S9.20 [view] Given a config with 18 tickers and no group, on a screen with
// room for 16 of them, when the cursor is moved to the last row, then the
// status line shows `rows 3–18 of 18 ↑`. (D121, D127)
func TestS9_20_View_RowRangeFollowsTheCursorToTheEnd(t *testing.T) {
	// Given
	v, _ := eighteenView(t, 16)

	// When
	d := v.press(deps.KeyDown, 17)
	if got := cursorOn(t, d.text()); got != eighteen[17] {
		t.Fatalf("given not established: 17 down arrows put the cursor on %s, want the last row %s", got, eighteen[17])
	}

	// Then
	const want = "rows 3–18 of 18 ↑"
	if st := statusOf(t, d); !strings.Contains(st, want) {
		t.Errorf("the status line reads %q, want it to show %q", st, want)
	}
}

// S9.32 [view] Given a config with 18 tickers and no group, on a screen with
// room for 10 of them, when the cursor is moved down to the 14th row, then
// the row range in the status line ends with `↑↓`. (D127, D130)
func TestS9_32_View_RowRangeWithRowsOffBothSides(t *testing.T) {
	// Given
	v, _ := eighteenView(t, 10)

	// When
	d := v.press(deps.KeyDown, 13)
	if got := cursorOn(t, d.text()); got != eighteen[13] {
		t.Fatalf("given not established: 13 down arrows put the cursor on %s, want the 14th row %s", got, eighteen[13])
	}

	// Then
	st := statusOf(t, d)
	m := regexpRowRangeWithArrows.FindString(st)
	if m == "" {
		t.Fatalf("the status line shows no row range: %q", st)
	}
	if !strings.HasSuffix(m, "↑↓") {
		t.Errorf("the row range %q does not end with ↑↓: %q", m, st)
	}
}
