package app_test

// Acceptance tests of slice 9 (the cursor row and closed rows), increment 3:
// the cursor stays on its ticker (spec 7.3 "Margin and cursor row", D128).
// Written from docs/spec.md and the view's test boundary before the
// implementation; they reuse the helpers of the earlier acceptance tests
// (cursorOn, listRows, openEditable, sortConfig, groupsUSFirst).

import (
	"strings"
	"testing"
	"time"

	"github.com/lucattelli/brl-stocks/internal/deps"
)

// keysOnClock sends the key n times to a view on a clock and returns the
// idle frame after them.
func keysOnClock(v *clockRun, key string, n int) drawn {
	v.t.Helper()
	for i := 0; i < n; i++ {
		v.put(deps.Input{Key: key})
	}
	return v.settled(viewGuard)
}

// moveTo presses the down arrow until the cursor is on the ticker; press
// sends one down arrow and returns the idle frame.
func moveTo(t *testing.T, f string, ticker string, rows int, press func() drawn) string {
	t.Helper()
	for i := 0; i <= rows && cursorOn(t, f) != ticker; i++ {
		f = press().text()
	}
	if got := cursorOn(t, f); got != ticker {
		t.Fatalf("given not established: the down arrow did not bring the cursor to %s (it is on %s):\n%s", ticker, got, f)
	}
	return f
}

// place is where the ticker's row stands among the rows of the frame.
func place(f, ticker string, tickers []string) int {
	for i, tk := range listRows(f, tickers...) {
		if tk == ticker {
			return i
		}
	}
	return -1
}

// S9.27 [view] Given the cursor on the row of `AAPL` in file order, when `s`
// is pressed, then the cursor is on the row of `AAPL`. (D128)
func TestS9_27_View_CursorFollowsItsTickerThroughASort(t *testing.T) {
	for _, c := range []cursorCase{
		{"criterion", sortConfig, sortFileOrder},
		{"20 tickers", twentyConfig(), twentyTickers()},
	} {
		t.Run(c.name, func(t *testing.T) {
			// Given
			v, d := c.open(t, nil)
			f := moveTo(t, d.text(), "AAPL", len(c.rows), func() drawn { return v.press(deps.KeyDown, 1) })
			before := place(f, "AAPL", c.rows)

			// When
			f = v.press("s", 1).text()
			t.Logf("after s:\n%s", f)
			if place(f, "AAPL", c.rows) == before {
				t.Fatalf("given not established: the sort left AAPL at the same place (%d), so the test shows nothing", before)
			}

			// Then
			if got := cursorOn(t, f); got != "AAPL" {
				t.Errorf("after s the cursor is on %s, want AAPL", got)
			}
		})
	}
}

// S9.35 [view] Given the cursor on the row of `AAPL`, when `g` is pressed,
// then the cursor is on the row of `AAPL`. (D128)
func TestS9_35_View_CursorFollowsItsTickerWhenGroupsGoOff(t *testing.T) {
	for _, c := range []cursorCase{
		{"criterion", groupOf("Brasil", "VALE3", "ITUB4", "PETR4") + "\n" + groupOf("US", "AAPL", "MSFT"), []string{"VALE3", "ITUB4", "PETR4", "AAPL", "MSFT"}},
		{"20 tickers in two groups", groupedConfig(), twentyTickers()},
	} {
		t.Run(c.name, func(t *testing.T) {
			// Given: by day change, so that AAPL moves when the groups go;
			// the cursor on AAPL
			v, _ := c.open(t, nil)
			f := v.press("s", 1).text()
			f = moveTo(t, f, "AAPL", len(c.rows), func() drawn { return v.press(deps.KeyDown, 1) })
			before := place(f, "AAPL", c.rows)

			// When
			f = v.press("g", 1).text()
			t.Logf("after g:\n%s", f)
			if place(f, "AAPL", c.rows) == before {
				t.Fatalf("given not established: g left AAPL at the same place (%d), so the test shows nothing", before)
			}

			// Then
			if got := cursorOn(t, f); got != "AAPL" {
				t.Errorf("after g the cursor is on %s, want AAPL", got)
			}
		})
	}
}

// editableView opens the view on a clock on config, both markets open, and
// moves the cursor to AAPL.
func editableView(t *testing.T, config string, rows []string) (*clockRun, *configFile, string) {
	t.Helper()
	w := clockWorld(t, bothOpen, config)
	loadTwenty(w.src, w.now)
	v, c := openEditable(t, w, w.configPath)
	f := v.settled(viewGuard).text()
	f = moveTo(t, f, "AAPL", len(rows), func() drawn { return keysOnClock(v, deps.KeyDown, 1) })
	return v, c, f
}

// S9.36 [view] Given the cursor on the row of `AAPL`, which is not the first
// row, when the config file is saved without `AAPL`, then the cursor is on
// the first row. (D128)
func TestS9_36_View_CursorGoesToTheFirstRowWhenItsTickerLeaves(t *testing.T) {
	for _, c := range []struct {
		name       string
		before     []string
		after      []string
		firstAfter string
	}{
		{"criterion", []string{"PETR4", "VALE3", "AAPL", "MSFT"}, []string{"PETR4", "VALE3", "MSFT"}, "PETR4"},
		{"20 tickers", twentyTickers(), append(append([]string{}, twentyB3...), twentyUS[1:]...), "PETR4"},
	} {
		t.Run(c.name, func(t *testing.T) {
			// Given
			_, cf, f := editableView(t, tickersConfig(c.before...), c.before)
			if listRows(f, c.before...)[0] == "AAPL" {
				t.Fatalf("given not established: AAPL is the first row")
			}

			// When
			cf.save(tickersConfig(c.after...))
			f = cf.within5s()
			t.Logf("after the save:\n%s", f)
			if hasRow(f, "AAPL") {
				t.Fatalf("given not established: AAPL is still shown 5 seconds after the save")
			}

			// Then
			if got := cursorOn(t, f); got != c.firstAfter {
				t.Errorf("the cursor is on %s, want the first row %s", got, c.firstAfter)
			}
		})
	}
}

// S9.38 [view] Given the cursor on the row of `AAPL`, when the config file is
// saved with one more ticker above `AAPL`, then the cursor is on the row of
// `AAPL`. (D128)
func TestS9_38_View_CursorStaysOnItsTickerWhenARowIsAddedAbove(t *testing.T) {
	for _, c := range []struct {
		name          string
		before, after []string
	}{
		{"criterion", []string{"PETR4", "AAPL", "VALE3"}, []string{"PETR4", "MSFT", "AAPL", "VALE3"}},
		{"20 tickers", append(append([]string{}, twentyB3...), twentyUS[:9]...), append(append(append([]string{}, twentyB3...), "F"), twentyUS[:9]...)},
	} {
		t.Run(c.name, func(t *testing.T) {
			// Given
			_, cf, f := editableView(t, tickersConfig(c.before...), c.before)
			before := place(f, "AAPL", c.after)

			// When
			cf.save(tickersConfig(c.after...))
			f = cf.within5s()
			t.Logf("after the save:\n%s", f)
			if got := len(listRows(f, c.after...)); got != len(c.after) {
				t.Fatalf("given not established: %d rows 5 seconds after the save, want %d", got, len(c.after))
			}
			if place(f, "AAPL", c.after) == before {
				t.Fatalf("given not established: AAPL did not move down a row")
			}

			// Then
			if got := cursorOn(t, f); got != "AAPL" {
				t.Errorf("the cursor is on %s, want AAPL", got)
			}
		})
	}
}

// S9.39 [view] Given the order by day change and the cursor on the row of
// `AAPL`, when a refresh changes the order of the rows, then the cursor is
// on the row of `AAPL`. (D128)
func TestS9_39_View_CursorStaysOnItsTickerWhenARefreshReorders(t *testing.T) {
	for _, c := range []cursorCase{
		{"criterion", sortConfig, sortFileOrder},
		{"20 tickers", twentyConfig(), twentyTickers()},
	} {
		t.Run(c.name, func(t *testing.T) {
			// Given: by day change, the cursor on AAPL (-0.48%)
			w := clockWorld(t, bothOpen, c.config)
			loadTwenty(w.src, w.now)
			v := openOnClock(t, w)
			v.settled(viewGuard)
			f := keysOnClock(v, "s", 1).text()
			if !strings.Contains(lines(f)[columnHeaderAt(t, f)], "CHANGE ▼") {
				t.Fatalf("given not established: s did not sort by day change")
			}
			f = moveTo(t, f, "AAPL", len(c.rows), func() drawn { return keysOnClock(v, deps.KeyDown, 1) })
			before := place(f, "AAPL", c.rows)

			// When: AAPL rises to +4% and a refresh brings it
			v.elapse(5 * time.Second)
			w.src.setPrice(aapl, 240.23)
			_, d := v.press("r")
			f = d.text()
			t.Logf("after the refresh:\n%s", f)
			if place(f, "AAPL", c.rows) == before {
				t.Fatalf("given not established: the refresh left AAPL at the same place (%d)", before)
			}

			// Then
			if got := cursorOn(t, f); got != "AAPL" {
				t.Errorf("after the refresh the cursor is on %s, want AAPL", got)
			}
		})
	}
}
