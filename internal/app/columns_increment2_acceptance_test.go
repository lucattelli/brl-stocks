package app_test

// Acceptance tests of slice 8 (columns and width), increment 2: the range
// bar, on the view and on `print` (spec 7.3 "Range bar", "Narrow terminal",
// 7.4). Written from docs/spec.md and the view's test boundary before the
// implementation; they reuse the helpers of the earlier acceptance tests,
// those of increment 1 (measure, colCases, the layouts) above all.

import (
	"strings"
	"testing"

	"github.com/lucattelli/brl-stocks/internal/market"
)

// ---------------------------------------------------------------------------
// Helpers of this increment
// ---------------------------------------------------------------------------

// barCase is a watchlist in which one row gets a day low, high and last
// price of its own: the criterion's and one of 20 tickers (QR1).
var barCases = colCases

// withRange makes the source answer in with the low, high and last price.
func withRange(w *world, in market.Instrument, low, high, price float64) {
	editQuote(w, in, func(q *market.Quote) {
		q.Low, q.High, q.Price = low, high, price
	})
}

// barOf is the range bar of a row line: the word that starts with `├`, or
// "".
func barOf(line string) string {
	for _, f := range strings.Fields(line) {
		if strings.HasPrefix(f, "├") {
			return f
		}
	}
	return ""
}

// barView is the view at a terminal far wider than the list ("at full
// width"), with the row of in given the range.
func barView(t *testing.T, c colCase, in market.Instrument, low, high, price float64) drawn {
	t.Helper()
	w := newWorld(t, bothOpen, c.config)
	c.load(w.src, w.now)
	withRange(w, in, low, high, price)
	d := openSized(t, w, wideStatus, viewHeight).settled()
	t.Logf("frame:\n%s", d.text())
	return d
}

// barPrint is the table of `brl-stocks print`, piped, with the row of in
// given the range.
func barPrint(t *testing.T, c colCase, in market.Instrument, low, high, price float64) string {
	t.Helper()
	w := newWorld(t, bothOpen, c.config)
	c.load(w.src, w.now)
	withRange(w, in, low, high, price)
	out := w.runOK("print").stdout
	t.Logf("table:\n%s", out)
	return out
}

// assertBarReads: the row of ticker has the range bar want.
func assertBarReads(t *testing.T, out, ticker, want string) {
	t.Helper()
	line := lines(out)[rowAt(t, out, ticker)]
	if got := barOf(line); got != want {
		t.Errorf("row %s has the range bar %q, want %q: %q", ticker, got, want, line)
	}
}

// assertBarBetween: in the row of ticker the range bar want stands right
// between the words low and high.
func assertBarBetween(t *testing.T, out, ticker, low, want, high string) {
	t.Helper()
	line := lines(out)[rowAt(t, out, ticker)]
	fs := strings.Fields(line)
	for i := 1; i+1 < len(fs); i++ {
		if fs[i] == want && fs[i-1] == low && fs[i+1] == high {
			return
		}
	}
	t.Errorf("row %s does not show %s %s %s: %q", ticker, low, want, high, line)
}

// rangeCriteria are the bars of S1.22, S1.23, S1.35 and S1.36: PETR4 with
// day low 10,00 and day high 20,00.
type rangeCriterion struct {
	price float64
	want  string
}

func (r rangeCriterion) view(t *testing.T) {
	t.Helper()
	for _, c := range barCases {
		t.Run(c.name, func(t *testing.T) {
			assertBarReads(t, barView(t, c, petr4, 10, 20, r.price).text(), "PETR4", r.want)
		})
	}
}

func (r rangeCriterion) print(t *testing.T) {
	t.Helper()
	for _, c := range barCases {
		t.Run(c.name, func(t *testing.T) {
			assertBarReads(t, barPrint(t, c, petr4, 10, 20, r.price), "PETR4", r.want)
		})
	}
}

// ---------------------------------------------------------------------------
// S1 - Range bar
// ---------------------------------------------------------------------------

// S1.22 [view, print] Given a row with day low 10.00, day high 20.00 and last
// price 20.00, when the row is drawn at full width, then `├─────●┤` stands
// between the low and the high. (D115, D119, D124)
func TestS1_22_View_BarAtTheHighStandsBetweenLowAndHigh(t *testing.T) {
	for _, c := range barCases {
		t.Run(c.name, func(t *testing.T) {
			d := barView(t, c, petr4, 10, 20, 20)
			assertBarBetween(t, d.text(), "PETR4", "10,00", "├─────●┤", "20,00")
		})
	}
}

// S1.22 [view, print] Given a row with day low 10.00, day high 20.00 and last
// price 20.00, when the row is drawn at full width, then `├─────●┤` stands
// between the low and the high. (D115, D119, D124)
// On print: `brl-stocks print` is run, and the table shows the result; "at
// full width" is always.
func TestS1_22_Print_BarAtTheHighStandsBetweenLowAndHigh(t *testing.T) {
	for _, c := range barCases {
		t.Run(c.name, func(t *testing.T) {
			out := barPrint(t, c, petr4, 10, 20, 20)
			assertBarBetween(t, out, "PETR4", "10,00", "├─────●┤", "20,00")
		})
	}
}

// S1.23 [view, print] Given a row with day low 10.00, day high 20.00 and last
// price 14.00, when the row is drawn at full width, then the range bar reads
// `├──●───┤`. (D124, D130)
func TestS1_23_View_BarOnTheThirdPosition(t *testing.T) {
	rangeCriterion{14, "├──●───┤"}.view(t)
}

// S1.23 [view, print] (as above) On print: `brl-stocks print` is run, and
// the table shows the result.
func TestS1_23_Print_BarOnTheThirdPosition(t *testing.T) {
	rangeCriterion{14, "├──●───┤"}.print(t)
}

// S1.35 [view, print] Given a row with day low 10.00, day high 20.00 and last
// price 11.00, when the row is drawn at full width, then the range bar reads
// `├─●────┤`. (D130)
func TestS1_35_View_HalfwayTakesTheHigherPosition(t *testing.T) {
	rangeCriterion{11, "├─●────┤"}.view(t)
}

// S1.35 [view, print] (as above) On print: `brl-stocks print` is run, and
// the table shows the result.
func TestS1_35_Print_HalfwayTakesTheHigherPosition(t *testing.T) {
	rangeCriterion{11, "├─●────┤"}.print(t)
}

// S1.36 [view, print] Given a row with day low 10.00, day high 20.00 and last
// price 21.00, when the row is drawn at full width, then the range bar reads
// `├─────●┤`. (D130)
func TestS1_36_View_PriceAboveTheRangeTakesTheEnd(t *testing.T) {
	rangeCriterion{21, "├─────●┤"}.view(t)
}

// S1.36 [view, print] (as above) On print: `brl-stocks print` is run, and
// the table shows the result.
func TestS1_36_Print_PriceAboveTheRangeTakesTheEnd(t *testing.T) {
	rangeCriterion{21, "├─────●┤"}.print(t)
}

// S1.24 [view, print] Given a row whose day low, day high and last price are
// all 10.00, when the row is drawn at full width, then the range bar reads
// `├──●───┤`. (D124)
func TestS1_24_View_FlatDayOnTheThirdPosition(t *testing.T) {
	for _, c := range barCases {
		t.Run(c.name, func(t *testing.T) {
			assertBarReads(t, barView(t, c, petr4, 10, 10, 10).text(), "PETR4", "├──●───┤")
		})
	}
}

// S1.24 [view, print] (as above) On print: `brl-stocks print` is run, and
// the table shows the result.
func TestS1_24_Print_FlatDayOnTheThirdPosition(t *testing.T) {
	for _, c := range barCases {
		t.Run(c.name, func(t *testing.T) {
			assertBarReads(t, barPrint(t, c, petr4, 10, 10, 10), "PETR4", "├──●───┤")
		})
	}
}

// notFoundConfigs: XXXX9, which the source does not know, among rows with a
// quote.
var notFoundConfigs = map[string]string{
	"criterion":  `tickers = ["PETR4", "XXXX9", "AAPL"]` + "\n",
	"20 tickers": `tickers = ["` + strings.Join(append(twentyTickers()[:19], "XXXX9"), `", "`) + "\"]\n",
}

// assertNotFoundHasNoBar: PETR4 has a bar (the given), XXXX9 none.
func assertNotFoundHasNoBar(t *testing.T, out string) {
	t.Helper()
	if l := lines(out)[rowAt(t, out, "PETR4")]; barOf(l) == "" {
		t.Fatalf("given not established: PETR4, which has a quote, has no range bar either: %q", l)
	}
	l := lines(out)[rowAt(t, out, "XXXX9")]
	if !strings.Contains(l, "not found") {
		t.Fatalf("given not established: XXXX9 is not a not-found row: %q", l)
	}
	if strings.ContainsAny(l, "├┤●") {
		t.Errorf("the not-found row XXXX9 has a range bar: %q", l)
	}
}

// S1.25 [view, print] Given a not-found row, when the row is drawn at full
// width, then it has no range bar. (D130)
func TestS1_25_View_NotFoundRowHasNoBar(t *testing.T) {
	for name, config := range notFoundConfigs {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t, bothOpen, config)
			loadTwenty(w.src, w.now)
			d := openSized(t, w, wideStatus, viewHeight).settled()
			t.Logf("frame:\n%s", d.text())
			assertNotFoundHasNoBar(t, d.text())
		})
	}
}

// S1.25 [view, print] (as above) On print: `brl-stocks print` is run, and
// the table shows the result.
func TestS1_25_Print_NotFoundRowHasNoBar(t *testing.T) {
	for name, config := range notFoundConfigs {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t, bothOpen, config)
			loadTwenty(w.src, w.now)
			out := w.runOK("print").stdout
			t.Logf("table:\n%s", out)
			assertNotFoundHasNoBar(t, out)
		})
	}
}

// S1.34 [view] Given a row with a quote, when it is drawn on a terminal at
// full width, then its range bar has no colour. (D124)
func TestS1_34_View_RangeBarHasNoColour(t *testing.T) {
	for _, c := range barCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: rows up, down and unchanged, drawn in colour
			w := newWorld(t, bothOpen, c.config)
			c.load(w.src, w.now)
			d := openSized(t, w, wideStatus, viewHeight).settled()
			t.Logf("frame:\n%s", d.text())
			onATerminal(t, d)

			// Then
			for _, tk := range c.tickers {
				line := lines(d.text())[rowAt(t, d.text(), tk)]
				bar := barOf(line)
				if bar == "" {
					t.Errorf("row %s has no range bar: %q", tk, line)
					continue
				}
				for _, cl := range cellsOf(t, rowCells(t, d, tk), bar) {
					if cl.colour() != "" {
						t.Errorf("the range bar of row %s has %q in colour (SGR %s): %q", tk, string(cl.r), cl.colour(), d.f.Lines[rowAt(t, d.text(), tk)])
						break
					}
				}
			}
		})
	}
}

// ---------------------------------------------------------------------------
// S13 - One-shot table
// ---------------------------------------------------------------------------

// S13.26 [print] Given a US row with day low 10.00, day high 20.00 and last
// price 10.00, when `brl-stocks print` is run, then the row shows `├●─────┤`
// between `10.00` and `20.00`. (D115, D119)
func TestS13_26_Print_BarAtTheLowBetweenLowAndHigh(t *testing.T) {
	for _, c := range barCases {
		t.Run(c.name, func(t *testing.T) {
			out := barPrint(t, c, aapl, 10, 20, 10)
			assertBarBetween(t, out, "AAPL", "10.00", "├●─────┤", "20.00")
		})
	}
}

// ---------------------------------------------------------------------------
// S1 - Narrow terminal, with the range bar
// ---------------------------------------------------------------------------

// S1.18 [view] Given a terminal too narrow for every column with a
// 12-character name, but wide enough without the range bar, when the view is
// drawn, then no row has a range bar. (D124)
func TestS1_18_View_RangeBarGoesFirst(t *testing.T) {
	for _, c := range colCases {
		t.Run(c.name, func(t *testing.T) {
			// Given
			s := measure(t, c, layNoBar, series25)
			for _, width := range s.between(t, layName12) {
				// When
				f := s.at(t, width)

				// Then
				for _, tk := range c.tickers {
					if line := lines(f)[rowAt(t, f, tk)]; strings.ContainsAny(line, "├┤") {
						t.Errorf("at %d columns row %s still has a range bar: %q", width, tk, line)
					}
				}
			}
		})
	}
}

// S1.19 [view] Given a terminal too narrow for every column with a
// 12-character name, but wide enough without the range bar, when the view is
// drawn, then the rows show the day low, the day high and the sparkline.
// (D124)
func TestS1_19_View_LowHighAndSparklineStayWhenTheBarGoes(t *testing.T) {
	for _, c := range colCases {
		t.Run(c.name, func(t *testing.T) {
			// Given
			s := measure(t, c, layNoBar, series25)
			for _, width := range s.between(t, layName12) {
				// When
				f := s.at(t, width)

				// Then
				for tk, vals := range map[string][]string{"PETR4": {"37,73", "38,80"}, "AAPL": {"227.57", "233.30"}} {
					line := lines(f)[rowAt(t, f, tk)]
					for _, v := range vals {
						if !hasWord(strings.Fields(line), v) {
							t.Errorf("at %d columns row %s does not show %s, its day low or high: %q", width, tk, v, line)
						}
					}
				}
				for _, tk := range c.tickers {
					if sparkOfRow(t, f, tk) == "" {
						t.Errorf("at %d columns row %s shows no sparkline: %q", width, tk, lines(f)[rowAt(t, f, tk)])
					}
				}
			}
		})
	}
}
