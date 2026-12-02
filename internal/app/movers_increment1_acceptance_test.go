package app_test

// Acceptance tests of slice 7 (movers), increment 1: groups off with `g`,
// and the mark on the sorted column (spec 7.3, the keys table and the
// paragraph under it). Written from docs/spec.md and the view's test
// boundary before the implementation; they reuse the helpers of the earlier
// acceptance tests (sortedView, groupsUSFirst, rowsUnder, groupHeaderAt,
// columnHeaderAt, statusLine).
//
// A row is read by its ticker as the first word of its line, or the second
// after the cursor mark `▸`, so that the tests hold once the cursor exists.

import (
	"strconv"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Helpers of this increment
// ---------------------------------------------------------------------------

// rowWord is the ticker a line starts with, after the cursor mark, or "".
func rowWord(l string) string {
	f := strings.Fields(l)
	if len(f) > 1 && f[0] == "▸" {
		f = f[1:]
	}
	if len(f) == 0 {
		return ""
	}
	return f[0]
}

// listRows lists, top to bottom, the lines of the frame that are a row of
// one of the tickers.
func listRows(f string, tickers ...string) []string {
	want := map[string]bool{}
	for _, tk := range tickers {
		want[tk] = true
	}
	var got []string
	for _, l := range lines(f) {
		if w := rowWord(l); want[w] {
			got = append(got, w)
		}
	}
	return got
}

// headersShown lists the group names whose header is on screen.
func headersShown(f string, names ...string) []string {
	var got []string
	for _, n := range names {
		for _, l := range lines(f) {
			if isHeaderOf(l, n) {
				got = append(got, n)
				break
			}
		}
	}
	return got
}

// percentOf is the day change percent a row of the ticker shows.
func percentOf(t *testing.T, f, ticker string) float64 {
	t.Helper()
	for _, l := range lines(f) {
		if rowWord(l) != ticker {
			continue
		}
		for _, w := range strings.Fields(l) {
			if strings.HasSuffix(w, "%") {
				v, err := strconv.ParseFloat(strings.Replace(strings.TrimSuffix(w, "%"), ",", ".", 1), 64)
				if err == nil {
					return v
				}
			}
		}
		t.Fatalf("row %s shows no percent: %q", ticker, l)
	}
	t.Fatalf("no row %s in:\n%s", ticker, f)
	return 0
}

// assertOneListByChange: no group header, every ticker on a row, and the
// rows from the highest percent to the lowest.
func assertOneListByChange(t *testing.T, f string, groups, tickers []string) {
	t.Helper()
	if h := headersShown(f, groups...); len(h) > 0 {
		t.Errorf("the group headers %v are shown, want one list:\n%s", h, f)
	}
	rows := listRows(f, tickers...)
	if len(rows) != len(tickers) {
		t.Fatalf("rows %v on screen, want the %d rows of the file:\n%s", rows, len(tickers), f)
	}
	for i := 1; i < len(rows); i++ {
		if a, b := percentOf(t, f, rows[i-1]), percentOf(t, f, rows[i]); a < b {
			t.Errorf("row %s (%.2f%%) stands above row %s (%.2f%%), want the highest percent first:\n%s", rows[i-1], a, rows[i], b, f)
		}
	}
}

// groupsCase: two groups, as the criterion needs them and as the 20 tickers
// of groupedConfig (QR1).
type groupsCase struct {
	name, config string
	groups       []string
	members      map[string][]string // the rows of each group
	fileOrder    []string            // every row, in the order of the file
	byChange     []string            // every row by day change, when the case fixes it
}

func groupsCases() []groupsCase {
	return []groupsCase{
		{"criterion", groupsUSFirst, []string{"US", "Brasil"},
			map[string][]string{"US": {"AAPL", "MSFT"}, "Brasil": {"VALE3", "ITUB4", "PETR4"}},
			[]string{"AAPL", "MSFT", "VALE3", "ITUB4", "PETR4"}, sortByChange},
		{"20 tickers", groupedConfig(), []string{"Brasil", "US"},
			map[string][]string{"Brasil": twentyB3, "US": twentyUS}, twentyTickers(), nil},
	}
}

// open opens the view on the case, both markets open, and presses the keys,
// returning the idle frame after them.
func (c groupsCase) open(t *testing.T, keys ...string) (*viewRun, string) {
	t.Helper()
	w := newWorld(t, bothOpen, c.config)
	loadTwenty(w.src, w.now)
	v := openView(t, w, viewOpts{})
	f := v.settled().text()
	if h := headersShown(f, c.groups...); len(h) != len(c.groups) {
		t.Fatalf("given not established: the view starts with the group headers %v, want %v:\n%s", h, c.groups, f)
	}
	for _, k := range keys {
		v.send(k)
		f = v.settled().text()
	}
	return v, f
}

func sameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	n := map[string]int{}
	for _, x := range a {
		n[x]++
	}
	for _, x := range b {
		n[x]--
	}
	for _, v := range n {
		if v != 0 {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------------------
// S9 - Sort, groups and help
// ---------------------------------------------------------------------------

// S9.8 [view] Given the view is open, when `?` is pressed, then the keys `q`,
// `r`, `s`, `g`, the cursor keys and `?` are listed with their actions.
// (D32, D122)
func TestS9_8_View_HelpListsTheKeysWithG(t *testing.T) {
	// Given
	w := newWorld(t, bothOpen, plainConfig)
	loadQuotes(w.src, w.now, true)
	v := openView(t, w, viewOpts{})
	before := v.settled().text()

	// When
	v.send("?")
	f := v.settled().text()
	t.Logf("help:\n%s", f)

	// Then: each key on a line with more words (its action); the wording is
	// not fixed, nor is that of the cursor keys' action
	if f == before {
		t.Fatalf("the screen did not change on ?:\n%s", f)
	}
	keyLine := func(key string) bool {
		for _, l := range lines(f) {
			fields := strings.Fields(l)
			for _, fl := range fields {
				if strings.Trim(fl, "`,:/") == key && len(fields) > 1 {
					return true
				}
			}
		}
		return false
	}
	for _, key := range []string{"q", "r", "s", "g", "?", "j", "k"} {
		if !keyLine(key) {
			t.Errorf("the help does not list the key %q with its action:\n%s", key, f)
		}
	}
	arrows := false
	for _, a := range []string{"↑", "↓", "up", "down", "arrow"} {
		arrows = arrows || strings.Contains(strings.ToLower(f), a)
	}
	if !arrows {
		t.Errorf("the help does not list the up and down arrow keys:\n%s", f)
	}
}

// S9.12 [view] Given two groups and the order by day change, when `g` is
// pressed, then no group header is shown. (D122)
func TestS9_12_View_GHidesTheGroupHeaders(t *testing.T) {
	for _, c := range groupsCases() {
		t.Run(c.name, func(t *testing.T) {
			// Given
			v, f := c.open(t, "s")
			if !strings.Contains(lines(f)[columnHeaderAt(t, f)], "CHANGE") {
				t.Fatalf("given not established: no CHANGE column:\n%s", f)
			}
			if c.byChange != nil && strings.Join(rowsUnder(t, f, "US"), " ") != "MSFT AAPL" {
				t.Fatalf("given not established: one s did not order the group US by day change:\n%s", f)
			}

			// When
			v.send("g")
			f = v.settled().text()

			// Then
			if h := headersShown(f, c.groups...); len(h) > 0 {
				t.Errorf("after g the group headers %v are shown:\n%s", h, f)
			}
			if rows := listRows(f, c.fileOrder...); len(rows) != len(c.fileOrder) {
				t.Errorf("after g the rows %v are shown, want all %d:\n%s", rows, len(c.fileOrder), f)
			}
		})
	}
}

// S9.13 [view] Given groups turned off, when `g` is pressed, then the group
// headers are shown again, each above its rows. (D122)
func TestS9_13_View_GShowsTheGroupHeadersAgain(t *testing.T) {
	for _, c := range groupsCases() {
		t.Run(c.name, func(t *testing.T) {
			// Given
			v, f := c.open(t, "g")
			if h := headersShown(f, c.groups...); len(h) > 0 {
				t.Fatalf("given not established: after g the group headers %v are still shown:\n%s", h, f)
			}

			// When
			v.send("g")
			f = v.settled().text()

			// Then: each header, followed by its rows down to the next header
			ls := lines(f)
			for gi, g := range c.groups {
				h := groupHeaderAt(t, f, g)
				end := len(ls)
				if gi+1 < len(c.groups) {
					end = groupHeaderAt(t, f, c.groups[gi+1])
				}
				if h >= end {
					t.Errorf("the header %s (line %d) is not above the header of the next group (line %d):\n%s", g, h, end, f)
					continue
				}
				var under []string
				for _, l := range ls[h+1 : end] {
					if w := rowWord(l); w != "" && strings.TrimSpace(l) != "" {
						for _, tk := range c.fileOrder {
							if w == tk {
								under = append(under, w)
							}
						}
					}
				}
				if !sameSet(under, c.members[g]) {
					t.Errorf("under the header %s stand the rows %v, want %v:\n%s", g, under, c.members[g], f)
				}
			}
		})
	}
}

// S9.14 [view] Given the order by day change and groups turned off, when the
// view is drawn, then the status line shows `sort: day change · no groups`.
// (D122)
func TestS9_14_View_StatusLineShowsNoGroups(t *testing.T) {
	for _, c := range groupsCases() {
		t.Run(c.name, func(t *testing.T) {
			// Given and when
			_, f := c.open(t, "s", "g")

			// Then
			const want = "sort: day change · no groups"
			if _, st := statusLine(t, f); !strings.Contains(st, want) {
				t.Errorf("the status line reads %q, want it to show %q", st, want)
			}
		})
	}
}

// columnHeaderOf is the column header of the view on sortConfig after n
// presses of `s`, by its words.
func columnHeaderOf(t *testing.T, presses int, want []string) string {
	t.Helper()
	_, f := sortedView(t, sortConfig, presses)
	if got := listRows(f, sortAllTickers...); strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("given not established: after %d presses of s the rows are %v, want %v:\n%s", presses, got, want, f)
	}
	h := lines(f)[columnHeaderAt(t, f)]
	t.Logf("column header: %q", h)
	return strings.Join(strings.Fields(h), " ")
}

// S9.15 [view] Given the order by day change, when the view is drawn, then
// the column header reads `CHANGE ▼`. (D127)
func TestS9_15_View_ChangeColumnMarkedWhenSortedByChange(t *testing.T) {
	if h := columnHeaderOf(t, 1, sortByChange); !strings.Contains(h, "CHANGE ▼") {
		t.Errorf("the column header reads %q, want it to read `CHANGE ▼`", h)
	}
}

// S9.16 [view] Given the order by ticker, when the view is drawn, then the
// column header reads `TICKER ▲`. (D127)
func TestS9_16_View_TickerColumnMarkedWhenSortedByTicker(t *testing.T) {
	if h := columnHeaderOf(t, 2, sortByTicker); !strings.Contains(h, "TICKER ▲") {
		t.Errorf("the column header reads %q, want it to read `TICKER ▲`", h)
	}
}

// S9.17 [view] Given file order, when the view is drawn, then the column
// header has neither `▲` nor `▼`. (D127)
func TestS9_17_View_NoMarkInFileOrder(t *testing.T) {
	for _, presses := range []int{0, 3} {
		t.Run(strconv.Itoa(presses)+" presses of s", func(t *testing.T) {
			h := columnHeaderOf(t, presses, sortFileOrder)
			if !strings.Contains(h, "CHANGE") || !strings.Contains(h, "TICKER") {
				t.Fatalf("given not established: the column header has no TICKER or CHANGE column: %q", h)
			}
			if strings.ContainsAny(h, "▲▼") {
				t.Errorf("in file order the column header carries a mark: %q", h)
			}
		})
	}
}

// S9.28 [view] Given two groups and the order by day change, when `g` is
// pressed, then all rows form one list from the highest percent to the
// lowest. (D122)
func TestS9_28_View_GroupsOffSortedByChangeIsOneList(t *testing.T) {
	for _, c := range groupsCases() {
		t.Run(c.name, func(t *testing.T) {
			// Given
			v, _ := c.open(t, "s")

			// When
			v.send("g")
			f := v.settled().text()

			// Then
			assertOneListByChange(t, f, c.groups, c.fileOrder)
			if c.byChange != nil {
				if got := listRows(f, c.fileOrder...); strings.Join(got, " ") != strings.Join(c.byChange, " ") {
					t.Errorf("the rows run %v, want %v:\n%s", got, c.byChange, f)
				}
			}
		})
	}
}

// S9.34 [view] Given groups turned off and file order, when `s` is pressed,
// then all rows form one list from the highest percent to the lowest.
// (D122)
func TestS9_34_View_SortWithGroupsOffIsOneList(t *testing.T) {
	for _, c := range groupsCases() {
		t.Run(c.name, func(t *testing.T) {
			// Given
			v, f := c.open(t, "g")
			if h := headersShown(f, c.groups...); len(h) > 0 {
				t.Fatalf("given not established: after g the group headers %v are still shown:\n%s", h, f)
			}

			// When
			v.send("s")
			f = v.settled().text()

			// Then
			assertOneListByChange(t, f, c.groups, c.fileOrder)
			if c.byChange != nil {
				if got := listRows(f, c.fileOrder...); strings.Join(got, " ") != strings.Join(c.byChange, " ") {
					t.Errorf("the rows run %v, want %v:\n%s", got, c.byChange, f)
				}
			}
		})
	}
}

// S9.40 [view] Given two groups and file order, when `g` is pressed, then
// the rows are in the order of the config file. (D130)
func TestS9_40_View_GroupsOffInFileOrderIsTheFileOrder(t *testing.T) {
	for _, c := range groupsCases() {
		t.Run(c.name, func(t *testing.T) {
			// Given
			v, _ := c.open(t)

			// When
			v.send("g")
			f := v.settled().text()

			// Then
			if h := headersShown(f, c.groups...); len(h) > 0 {
				t.Errorf("after g the group headers %v are shown:\n%s", h, f)
			}
			if got := listRows(f, c.fileOrder...); strings.Join(got, " ") != strings.Join(c.fileOrder, " ") {
				t.Errorf("the rows run %v, want the file's order %v:\n%s", got, c.fileOrder, f)
			}
		})
	}
}

// S9.41 [view] Given the same ticker in two groups, when `g` is pressed,
// then the list has two rows for that ticker. (D130)
func TestS9_41_View_TickerInTwoGroupsIsTwoRowsWithGroupsOff(t *testing.T) {
	// Given: AAPL in both groups
	c := groupsCase{"criterion", groupOf("Brasil", "PETR4", "AAPL") + "\n" + groupOf("US", "AAPL", "MSFT"), []string{"Brasil", "US"}, nil, nil, nil}
	v, f := c.open(t)
	if n := len(listRows(f, "AAPL")); n != 2 {
		t.Fatalf("given not established: with groups on, AAPL has %d rows, want one in each group:\n%s", n, f)
	}

	// When
	v.send("g")
	f = v.settled().text()

	// Then
	if h := headersShown(f, c.groups...); len(h) > 0 {
		t.Fatalf("after g the group headers %v are still shown, groups are not off:\n%s", h, f)
	}
	if n := len(listRows(f, "AAPL")); n != 2 {
		t.Errorf("with groups off the list has %d rows for AAPL, want 2:\n%s", n, f)
	}
}

// S9.42 [view] Given two groups, a not-found row in the first of them and
// the order by ticker, when `g` is pressed, then the not-found row is the
// last row of the list. (D130)
func TestS9_42_View_NotFoundRowLastWithGroupsOff(t *testing.T) {
	// Given: AAAA3, which the source does not know and which comes first
	// from A to Z, in the first group; the order by ticker
	tickers := []string{"AAAA3", "PETR4", "AAPL", "VALE3", "MSFT"}
	c := groupsCase{"criterion", groupOf("First", "AAAA3", "PETR4", "AAPL") + "\n" + groupOf("Second", "VALE3", "MSFT"), []string{"First", "Second"}, nil, nil, nil}
	v, f := c.open(t, "s", "s")
	if line := lines(f)[rowAt(t, f, "AAAA3")]; !strings.Contains(line, "not found") {
		t.Fatalf("given not established: AAAA3 is not a not-found row: %q", line)
	}
	if h := lines(f)[columnHeaderAt(t, f)]; strings.Contains(h, "CHANGE ▼") {
		t.Fatalf("given not established: two presses of s left the order by day change: %q", h)
	}

	// When
	v.send("g")
	f = v.settled().text()

	// Then
	if h := headersShown(f, c.groups...); len(h) > 0 {
		t.Fatalf("after g the group headers %v are still shown, groups are not off:\n%s", h, f)
	}
	rows := listRows(f, tickers...)
	if len(rows) != len(tickers) || rows[len(rows)-1] != "AAAA3" {
		t.Errorf("the list runs %v, want the not-found row AAAA3 last:\n%s", rows, f)
	}
}

// S9.43 [view] Given groups were turned off and the view was quit, when the
// view starts again, then the group headers are shown. (D130)
func TestS9_43_View_GroupsAreOnAgainAtTheNextStart(t *testing.T) {
	for _, c := range groupsCases() {
		t.Run(c.name, func(t *testing.T) {
			// Given: the first run turns groups off and quits
			w := newWorld(t, bothOpen, c.config)
			loadTwenty(w.src, w.now)
			first := openView(t, w, viewOpts{})
			first.settled()
			first.send("g")
			if h := headersShown(first.settled().text(), c.groups...); len(h) > 0 {
				t.Fatalf("given not established: after g the group headers %v are still shown", h)
			}
			if code := first.quit("q"); code != 0 {
				t.Fatalf("given not established: q ended the first run with status %d", code)
			}

			// When: a second run on the same folders
			f := openView(t, w, viewOpts{}).settled().text()

			// Then
			if h := headersShown(f, c.groups...); len(h) != len(c.groups) {
				t.Errorf("the second run shows the group headers %v, want %v:\n%s", h, c.groups, f)
			}
		})
	}
}
