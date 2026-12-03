package app_test

// Acceptance tests of slice 8 (columns and width), increment 1: the drop
// order on a narrow terminal and the sparkline's width (spec 7.3 "Narrow
// terminal", "Name", "Sparkline"). Written from docs/spec.md and the view's
// test boundary before the implementation; they reuse the helpers of the
// earlier acceptance tests.
//
// Widths come from frames alone (design, "Styling", "Widths"): the widest
// line of the list (the column header and the rows) is read at a terminal
// far wider than it; the terminal is made one cell narrower than the layout
// it shows, and the layout it then gets is measured, and so on down. Each
// layout is recognised by what makes it that layout (the sparkline's width,
// the name column's width, the columns in the header) before its width is
// used as a given. The layouts are, widest first: everything with a
// 20-character sparkline; a 10-character sparkline; the name at 12; no range
// bar (slice 8, increment 2); no day low and high; no sparkline; no name; no
// change value.

import (
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/lucattelli/brl-stocks/internal/market"
)

// ---------------------------------------------------------------------------
// Helpers of this increment
// ---------------------------------------------------------------------------

// name24 has 24 characters.
const name24 = "Petroleo Brasileiro Pref"

// colCase is a watchlist the widths are measured on: the criterion's three
// rows and 20 tickers (QR1). Every row carries a series of 25 prices, and
// PETR4 the name name24.
type colCase struct {
	name, config string
	tickers      []string
	load         func(src *fakeSource, now time.Time)
}

var colCases = []colCase{
	{"criterion", plainConfig, []string{"PETR4", "VALE3", "AAPL"}, func(src *fakeSource, now time.Time) { loadQuotes(src, now, true) }},
	{"20 tickers", twentyConfig(), twentyTickers(), func(src *fakeSource, now time.Time) { loadTwenty(src, now) }},
}

// layout names, widest first.
const (
	layFull     = iota // every column, a 20-character sparkline
	laySpark10         // a 10-character sparkline
	layName12          // the name column at 12
	layNoBar           // no range bar
	layNoLowHi         // no day low and high
	layNoSpark         // no sparkline
	layNoName          // no name
	layNoChange        // no change value
)

var layoutNames = []string{"every column with a 20-character sparkline", "a 10-character sparkline", "the name at 12", "no range bar", "no day low and high", "no sparkline", "no name", "no change value"}

// steps is a view on a colCase and the widths of its layouts, measured as
// far as asked.
type steps struct {
	c      colCase
	w      *world
	v      *viewRun
	widths []int // widths[l] is the width of layout l
}

// sparkOfRow is the sparkline of the row of tk, read after the cursor mark.
func sparkOfRow(t *testing.T, f, tk string) string {
	t.Helper()
	s, _ := sparkOf(lines(f)[rowAt(t, f, tk)])
	return s
}

func colHeader(t *testing.T, f string) []string {
	t.Helper()
	return strings.Fields(lines(f)[columnHeaderAt(t, f)])
}

func hasWord(ws []string, w string) bool {
	for _, x := range ws {
		if strings.Trim(x, "▲▼") == w {
			return true
		}
	}
	return false
}

// widestList is the width in cells of the widest line of the list: the
// column header and the rows of the tickers.
func widestList(t *testing.T, f string, tickers []string) int {
	t.Helper()
	ls := lines(f)
	n := utf8.RuneCountInString(strings.TrimRight(ls[columnHeaderAt(t, f)], " "))
	for _, tk := range tickers {
		if c := utf8.RuneCountInString(strings.TrimRight(ls[rowAt(t, f, tk)], " ")); c > n {
			n = c
		}
	}
	return n
}

// is reports whether frame f shows layout l, with why when it does not.
func (s *steps) is(t *testing.T, f string, l int) (bool, string) {
	t.Helper()
	h := colHeader(t, f)
	switch l {
	case layFull, laySpark10:
		want := 20
		if l == laySpark10 {
			want = 10
		}
		for _, tk := range s.c.tickers {
			if n := utf8.RuneCountInString(sparkOfRow(t, f, tk)); n != want {
				return false, "row " + tk + " has a sparkline of " + strconv.Itoa(n) + " characters, want " + strconv.Itoa(want)
			}
		}
		if got := nameShown(t, f, "PETR4", "R$"); got != name24 {
			return false, "PETR4 shows the name " + strconv.Quote(got) + ", want it whole"
		}
	case layName12:
		if got := nameShown(t, f, "PETR4", "R$"); utf8.RuneCountInString(got) != 12 {
			return false, "PETR4 shows the name " + strconv.Quote(got) + ", want 12 characters"
		}
		for _, tk := range s.c.tickers {
			if line := lines(f)[rowAt(t, f, tk)]; barOf(line) == "" {
				return false, "row " + tk + " has no range bar"
			}
		}
	case layNoBar:
		for _, tk := range s.c.tickers {
			if line := lines(f)[rowAt(t, f, tk)]; strings.ContainsAny(line, "├┤") {
				return false, "row " + tk + " still has a range bar"
			}
		}
		if !hasWord(h, "LOW") || !hasWord(h, "HIGH") {
			return false, "the column header has no LOW or no HIGH"
		}
	case layNoLowHi:
		if hasWord(h, "LOW") || hasWord(h, "HIGH") {
			return false, "the column header still has LOW or HIGH"
		}
		if !hasWord(h, "TODAY") {
			return false, "the column header has no TODAY"
		}
	case layNoSpark:
		if hasWord(h, "TODAY") {
			return false, "the column header still has TODAY"
		}
		if !hasWord(h, "NAME") {
			return false, "the column header has no NAME"
		}
	case layNoName:
		if hasWord(h, "NAME") {
			return false, "the column header still has NAME"
		}
	case layNoChange:
		if strings.Contains(lines(f)[rowAt(t, f, "PETR4")], "+0,31") {
			return false, "PETR4 still shows its change value +0,31"
		}
	}
	return true, ""
}

// measure opens the view on c at a terminal far wider than the list and
// measures the layouts down to layout upto: layout l+1 is the one the view
// draws one cell narrower than layout l.
func measure(t *testing.T, c colCase, upto int, series []float64) *steps {
	t.Helper()
	w := newWorld(t, bothOpen, c.config)
	c.load(w.src, w.now)
	setAllSeries(w.src, series...)
	editQuote(w, petr4, func(q *market.Quote) { q.Name = name24 })
	s := &steps{c: c, w: w}
	s.v = openSized(t, w, wideStatus, viewHeight)
	f := s.v.settled().text()
	width := wideStatus
	for l := layFull; l <= upto; l++ {
		if l > layFull {
			width = s.widths[l-1] - 1
			s.v.resize(width, viewHeight)
			f = s.v.settled().text()
		}
		if ok, why := s.is(t, f, l); !ok {
			t.Fatalf("given not established: at %d columns the view does not show the layout with %s: %s:\n%s", width, layoutNames[l], why, f)
		}
		s.widths = append(s.widths, widestList(t, f, c.tickers))
		t.Logf("layout with %s: %d columns", layoutNames[l], s.widths[l])
	}
	return s
}

// at resizes the terminal to width and returns the idle frame.
func (s *steps) at(t *testing.T, width int) string {
	t.Helper()
	s.v.resize(width, viewHeight)
	f := s.v.settled().text()
	t.Logf("at %d columns:\n%s", width, f)
	return f
}

// range of a given "too narrow for layout l, wide enough for layout l+1":
// the width of l+1 and one cell under the width of l.
func (s *steps) between(t *testing.T, l int) []int {
	t.Helper()
	return between(t, s.widths[l+1], s.widths[l])
}

var series25 = seq(10, 0.5, 25)

// ---------------------------------------------------------------------------
// S1 - Narrow terminal
// ---------------------------------------------------------------------------

// S1.17 [view] Given a row whose name has 24 characters and a terminal one
// cell too narrow for every column with that name whole and a 10-character
// sparkline, when the view is drawn, then the name column is 12 characters
// wide. (D118, D131)
func TestS1_17_View_NameColumnGoesTo12(t *testing.T) {
	for _, c := range colCases {
		t.Run(c.name, func(t *testing.T) {
			// Given
			s := measure(t, c, laySpark10, series25)

			// When
			f := s.at(t, s.widths[laySpark10]-1)

			// Then
			if got := nameShown(t, f, "PETR4", "R$"); utf8.RuneCountInString(got) != 12 {
				t.Errorf("the name of 24 characters shows as %q, %d characters, want the column 12 wide", got, utf8.RuneCountInString(got))
			}
		})
	}
}

// assertNoLowHigh: the rows of PETR4 and AAPL show neither their day low nor
// their day high (loadQuotes: 37,73 and 38,80; 227.57 and 233.30).
func assertNoLowHigh(t *testing.T, f string) {
	t.Helper()
	for tk, vals := range map[string][]string{"PETR4": {"37,73", "38,80"}, "AAPL": {"227.57", "233.30"}} {
		line := lines(f)[rowAt(t, f, tk)]
		for _, v := range vals {
			if hasWord(strings.Fields(line), v) {
				t.Errorf("row %s still shows %s, its day low or high: %q", tk, v, line)
			}
		}
	}
}

// S1.20 [view] Given a terminal too narrow for the rows without the range
// bar, but wide enough without the day low and high as well, when the view
// is drawn, then the rows show no day low and no day high. (D118)
func TestS1_20_View_DayLowAndHighGoNext(t *testing.T) {
	for _, c := range colCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: "the rows without the range bar" are the layout with
			// the name at 12 and no bar
			s := measure(t, c, layNoLowHi, series25)
			for _, width := range s.between(t, layNoBar) {
				// When
				f := s.at(t, width)

				// Then
				assertNoLowHigh(t, f)
			}
		})
	}
}

// S1.31 [view] Given a terminal too narrow for the rows without the range
// bar, but wide enough without the day low and high as well, when the view
// is drawn, then the rows show the sparkline. (D118)
func TestS1_31_View_SparklineStaysWhenLowAndHighGo(t *testing.T) {
	for _, c := range colCases {
		t.Run(c.name, func(t *testing.T) {
			// Given
			s := measure(t, c, layNoLowHi, series25)
			for _, width := range s.between(t, layNoBar) {
				// When
				f := s.at(t, width)

				// Then
				for _, tk := range c.tickers {
					if sparkOfRow(t, f, tk) == "" {
						t.Errorf("at %d columns row %s shows no sparkline: %q", width, tk, lines(f)[rowAt(t, f, tk)])
					}
				}
			}
		})
	}
}

// S1.21 [view] Given a terminal too narrow for the rows with a 12-character
// name and no range bar, day low and high or sparkline, but wide enough
// without the name, when the view is drawn, then the rows show no name.
// (D118)
func TestS1_21_View_NameGoesAfterTheSparkline(t *testing.T) {
	for _, c := range colCases {
		t.Run(c.name, func(t *testing.T) {
			// Given
			s := measure(t, c, layNoName, series25)
			for _, width := range s.between(t, layNoSpark) {
				// When
				f := s.at(t, width)

				// Then
				for tk, part := range map[string]string{"PETR4": "Petrol", "AAPL": "Apple"} {
					if line := lines(f)[rowAt(t, f, tk)]; strings.Contains(line, part) {
						t.Errorf("at %d columns row %s still shows its name: %q", width, tk, line)
					}
				}
			}
		})
	}
}

// S1.32 [view] Given a terminal too narrow for the rows with a 12-character
// name and no range bar, day low and high or sparkline, but wide enough
// without the name, when the view is drawn, then the rows show the change
// value. (D118)
func TestS1_32_View_ChangeValueStaysWhenTheNameGoes(t *testing.T) {
	for _, c := range colCases {
		t.Run(c.name, func(t *testing.T) {
			// Given
			s := measure(t, c, layNoName, series25)
			for _, width := range s.between(t, layNoSpark) {
				// When
				f := s.at(t, width)

				// Then
				for tk, v := range map[string]string{"PETR4": "+0,31", "AAPL": "-1.12"} {
					if line := lines(f)[rowAt(t, f, tk)]; !hasWord(strings.Fields(line), v) {
						t.Errorf("at %d columns row %s does not show its change value %s: %q", width, tk, v, line)
					}
				}
			}
		})
	}
}

// S1.6 [view] Given a terminal too narrow for the full row, when the view is
// drawn, then ticker, last price, day change percent and quote time are
// still shown. (D50)
// Shown again with the drop order of slice 8: at one cell under each layout,
// down to the narrowest.
func TestS1_6_Columns_EveryLayoutKeepsTheFourColumns(t *testing.T) {
	for _, c := range colCases {
		t.Run(c.name, func(t *testing.T) {
			// Given
			s := measure(t, c, layNoName, series25)
			widths := []int{}
			for _, w := range s.widths {
				widths = append(widths, w-1)
			}
			for _, width := range widths {
				// When
				f := s.at(t, width)

				// Then
				assertRowHas(t, f, "PETR4", "PETR4", "R$ 38,42", "+0,81%", wantTime(s.w.now.Add(-15*time.Minute), s.w.now))
				assertRowHas(t, f, "AAPL", "AAPL", "US$ 229.87", "-0.48%", wantTime(s.w.now.Add(-time.Second), s.w.now))
			}
		})
	}
}

// ---------------------------------------------------------------------------
// S10 - Sparkline
// ---------------------------------------------------------------------------

// S10.8 [view] Given a terminal too narrow for ticker, a 12-character name,
// last price, change value, percent, quote time and a 10-character
// sparkline, when the view is drawn, then no row has a sparkline. (D118)
func TestS10_8_Columns_SparklineGoesAfterLowAndHigh(t *testing.T) {
	for _, c := range colCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: that row is the layout without the day low and high
			s := measure(t, c, layNoSpark, series25)
			for _, width := range s.between(t, layNoLowHi) {
				// When
				f := s.at(t, width)

				// Then
				for _, tk := range c.tickers {
					if line := lines(f)[rowAt(t, f, tk)]; strings.ContainsAny(line, sparkBlocks) {
						t.Errorf("at %d columns row %s still has a sparkline: %q", width, tk, line)
					}
				}
			}
		})
	}
}

// S10.21 [view] Given a terminal too narrow for ticker, a 12-character name,
// last price, change value, percent, quote time and a 10-character
// sparkline, when the view is drawn, then the column header has no `TODAY`.
// (D107, D118)
func TestS10_21_Columns_NoTodayWithoutTheSparkline(t *testing.T) {
	for _, c := range colCases {
		t.Run(c.name, func(t *testing.T) {
			// Given
			s := measure(t, c, layNoSpark, series25)
			for _, width := range s.between(t, layNoLowHi) {
				// When
				f := s.at(t, width)

				// Then
				if h := lines(f)[columnHeaderAt(t, f)]; strings.Contains(h, "TODAY") {
					t.Errorf("at %d columns the column header still has TODAY: %q", width, h)
				}
			}
		})
	}
}

// S10.4 [view] Given a row whose series has more than 10 prices and a
// terminal wide enough for every column with a 10-character sparkline but
// not with a 20-character one, when the view is drawn, then its sparkline is
// 10 characters wide. (D50, D125)
func TestS10_4_Columns_SparklineGoesTo10First(t *testing.T) {
	for _, c := range colCases {
		t.Run(c.name, func(t *testing.T) {
			// Given
			s := measure(t, c, laySpark10, series25)
			for _, width := range between(t, s.widths[laySpark10], s.widths[layFull]) {
				// When
				f := s.at(t, width)

				// Then
				for _, tk := range c.tickers {
					if sp := sparkOfRow(t, f, tk); utf8.RuneCountInString(sp) != 10 {
						t.Errorf("at %d columns row %s, its series 25 prices, has a sparkline of %d characters, want 10: %q", width, tk, utf8.RuneCountInString(sp), lines(f)[rowAt(t, f, tk)])
					}
				}
			}
		})
	}
}

// S10.24 [view] Given a row whose series has more than 20 prices and a
// terminal wide enough for every column with a 24-character name and a
// 20-character sparkline, when the view is drawn, then its sparkline is 20
// characters wide. (D125)
func TestS10_24_Columns_LongSeriesIsTwentyWide(t *testing.T) {
	for _, c := range colCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: the width of every column with the 24-character name
			// and a 20-character sparkline, read at a terminal far wider
			s := measure(t, c, layFull, series25)
			for _, width := range []int{s.widths[layFull], wideStatus} {
				// When
				f := s.at(t, width)

				// Then
				for _, tk := range c.tickers {
					if sp := sparkOfRow(t, f, tk); utf8.RuneCountInString(sp) != 20 {
						t.Errorf("at %d columns row %s, its series 25 prices, has a sparkline of %d characters, want 20: %q", width, tk, utf8.RuneCountInString(sp), lines(f)[rowAt(t, f, tk)])
					}
				}
			}
		})
	}
}

// S10.25 [view] Given a row whose name has 24 characters and a terminal one
// cell too narrow for every column with a 20-character sparkline, when the
// view is drawn, then that name is shown whole. (D125)
func TestS10_25_Columns_NameStaysWholeWhenTheSparklineShrinks(t *testing.T) {
	for _, c := range colCases {
		t.Run(c.name, func(t *testing.T) {
			// Given
			s := measure(t, c, layFull, series25)

			// When
			f := s.at(t, s.widths[layFull]-1)

			// Then
			if got := nameShown(t, f, "PETR4", "R$"); got != name24 {
				t.Errorf("one cell under the full width the name shows as %q, want %q whole", got, name24)
			}
		})
	}
}

// S10.27 [view] Given a row whose series has 15 prices, when the view is
// drawn at full width, then its sparkline is 15 characters wide. (D104,
// D125)
func TestS10_27_Columns_FifteenPricesFifteenCharacters(t *testing.T) {
	for _, c := range colCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: every series of 15 prices, a terminal far wider than the
			// list
			w := newWorld(t, bothOpen, c.config)
			c.load(w.src, w.now)
			setAllSeries(w.src, seq(10, 0.5, 15)...)

			// When
			f := openSized(t, w, wideStatus, viewHeight).settled().text()
			t.Logf("frame:\n%s", f)
			if !hasWord(colHeader(t, f), "TODAY") {
				t.Fatalf("given not established: no TODAY column at %d columns", wideStatus)
			}

			// Then
			for _, tk := range c.tickers {
				if sp := sparkOfRow(t, f, tk); utf8.RuneCountInString(sp) != 15 {
					t.Errorf("row %s, its series 15 prices, has a sparkline of %d characters, want 15: %q", tk, utf8.RuneCountInString(sp), lines(f)[rowAt(t, f, tk)])
				}
			}
		})
	}
}
