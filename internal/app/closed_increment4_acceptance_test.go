package app_test

// Acceptance tests of slice 9 (the cursor row and closed rows), increment 4:
// rows of a closed market dimmed (spec 7.3 "Closed market", "Styling").
// Written from docs/spec.md and the view's test boundary before the
// implementation; they reuse the helpers of the earlier acceptance tests.
//
// A market is open or closed by the trading period the stand-in returns and
// the clock: at Monday 13:30 UTC (onlyB3Open) B3 trades and the source
// reports Friday's US session; at Monday 23:00 UTC both of Monday's sessions
// have ended, B3's more than 100 minutes before.

import (
	"strings"
	"testing"
	"time"

	"github.com/lucattelli/brl-stocks/internal/deps"
	"github.com/lucattelli/brl-stocks/internal/market"
)

// closedCase is a watchlist with B3 and US rows: the criterion's and one of
// 20 tickers (QR1).
type closedCase struct {
	name, config string
	b3, us       []string
	rows         []string // in file order
	load         func(src *fakeSource, now time.Time, usOpen bool)
}

var closedCases = []closedCase{
	{"criterion", tickersConfig("PETR4", "VALE3", "AAPL", "MSFT"), []string{"PETR4", "VALE3"}, []string{"AAPL", "MSFT"},
		[]string{"PETR4", "VALE3", "AAPL", "MSFT"}, loadQuotes},
	{"20 tickers", twentyConfig(), twentyB3, twentyUS, twentyTickers(), func(src *fakeSource, now time.Time, usOpen bool) {
		if usOpen {
			loadTwenty(src, now)
		} else {
			loadTwentyUSClosed(src, now)
		}
	}},
}

// bothClosedAt: Monday 23:00 UTC.
var bothClosedAt = monday.Add(23 * time.Hour)

// open opens the view at now on the case, with edit applied to the source,
// and checks the market states the status line shows.
func (c closedCase) open(t *testing.T, now time.Time, env map[string]string, states []string, edit func(w *world)) (*viewRun, drawn) {
	t.Helper()
	w := newWorld(t, now, c.config)
	c.load(w.src, w.now, now.Equal(bothClosedAt))
	if edit != nil {
		edit(w)
	}
	v := openView(t, w, viewOpts{env: env})
	d := v.settled()
	t.Logf("frame:\n%s", d.text())
	_, st := statusLine(t, d.text())
	for _, s := range states {
		if !strings.Contains(st, s) {
			t.Fatalf("given not established: the status line does not show %q: %q", s, st)
		}
	}
	return v, d
}

func (c closedCase) usClosed(t *testing.T, edit func(w *world)) (*viewRun, drawn) {
	t.Helper()
	v, d := c.open(t, onlyB3Open, nil, []string{"B3 open", "US closed"}, edit)
	onATerminal(t, d)
	return v, d
}

// cellsIn are the cells of text in the row of ticker, after skip (the
// ticker, to find the price after it).
func cellsIn(t *testing.T, d drawn, ticker, skip, text string) ([]cell, string) {
	t.Helper()
	i := rowAt(t, d.text(), ticker)
	cs := styledLines(d.raw(), false)[i]
	if skip == "" {
		return cellsOf(t, cs, text), d.f.Lines[i]
	}
	return cellsAfter(t, cs, skip, text), d.f.Lines[i]
}

func allDim(cs []cell) bool {
	for _, c := range cs {
		if c.r != ' ' && !c.codes["2"] {
			return false
		}
	}
	return true
}

func anyDim(cs []cell) bool {
	for _, c := range cs {
		if c.r != ' ' && c.codes["2"] {
			return true
		}
	}
	return false
}

// priceText is the number of the row's last price as shown.
func priceText(t *testing.T, d drawn, ticker, symbol string) string {
	t.Helper()
	fs := strings.Fields(rowLine(t, d.text(), ticker))
	for i, f := range fs {
		if f == symbol && i+1 < len(fs) {
			return fs[i+1]
		}
	}
	t.Fatalf("row %s shows no price after %s: %q", ticker, symbol, rowLine(t, d.text(), ticker))
	return ""
}

// toCursor moves the cursor down to the ticker.
func toCursor(t *testing.T, v *viewRun, d drawn, ticker string, rows int) drawn {
	t.Helper()
	moveTo(t, d.text(), ticker, rows, func() drawn { return v.press(deps.KeyDown, 1) })
	return v.settled()
}

// S16.10 [view] Given B3 is open, the US market is closed and the cursor on a
// B3 row, when the view is drawn on a terminal, then the ticker and the last
// price of each US row are dim. (D120, D129)
func TestS16_10_View_ClosedMarketRowsAreDim(t *testing.T) {
	for _, c := range closedCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: the cursor on the first row, PETR4
			_, d := c.usClosed(t, nil)
			if got := cursorOn(t, d.text()); got != "PETR4" {
				t.Fatalf("given not established: the cursor is on %s, not on a B3 row", got)
			}

			// Then
			for _, tk := range c.us {
				cs, raw := cellsIn(t, d, tk, "", tk)
				if !allDim(cs) {
					t.Errorf("the ticker of the US row %s is not dim: %q", tk, raw)
				}
				cs, raw = cellsIn(t, d, tk, "US$", priceText(t, d, tk, "US$"))
				if !allDim(cs) {
					t.Errorf("the last price of the US row %s is not dim: %q", tk, raw)
				}
			}
		})
	}
}

// S16.11 [view] Given both markets are closed, when the view is drawn on a
// terminal, then no row's ticker is dim. (D120)
func TestS16_11_View_NoRowDimmedWhenAllMarketsAreClosed(t *testing.T) {
	for _, c := range closedCases {
		t.Run(c.name, func(t *testing.T) {
			// Given established: with B3 open and the US closed, the view
			// does dim the US rows, so the absence below means something
			_, ctl := c.usClosed(t, nil)
			if cs, raw := cellsIn(t, ctl, "MSFT", "", "MSFT"); !allDim(cs) {
				t.Fatalf("given not established: with only B3 open the closed US row MSFT is not dimmed either: %q", raw)
			}

			// Given
			_, d := c.open(t, bothClosedAt, nil, []string{"B3 closed", "US closed"}, nil)
			onATerminal(t, d)

			// Then
			for _, tk := range c.rows {
				if cs, raw := cellsIn(t, d, tk, "", tk); anyDim(cs) {
					t.Errorf("with both markets closed the ticker %s is dim: %q", tk, raw)
				}
			}
		})
	}
}

// aaplDownOne gives AAPL a day change of -1.00%: 99.00 after 100.00.
func aaplDownOne(w *world) {
	editQuote(w, aapl, func(q *market.Quote) { q.Price, q.PrevClose, q.Low, q.High = 99, 100, 98.5, 100.5 })
}

// S16.12 [view] Given B3 is open, the US market is closed and a US row whose
// day change is -1.00 percent, when the view is drawn on a terminal, then
// that row's percent is red. (D120, D129)
func TestS16_12_View_ClosedRowKeepsItsRedPercent(t *testing.T) {
	for _, c := range closedCases {
		t.Run(c.name, func(t *testing.T) {
			_, d := c.usClosed(t, aaplDownOne)

			// Given established: the row is dimmed, so its colour is kept
			// through the dimming
			if cs, raw := cellsIn(t, d, "AAPL", "", "AAPL"); !allDim(cs) {
				t.Fatalf("given not established: the closed US row AAPL is not dimmed (its ticker is not dim): %q", raw)
			}

			// Then
			cs, raw := cellsIn(t, d, "AAPL", "", "-1.00%")
			for _, cl := range cs {
				if cl.colour() != "31" {
					t.Errorf("the percent -1.00%% of the closed US row AAPL has colour %q, want red (SGR 31): %q", cl.colour(), raw)
					break
				}
			}
		})
	}
}

// S16.24 [view] Given B3 is open, the US market is closed and a US row whose
// day change is -1.00 percent, when the view is drawn on a terminal, then
// that row's percent is not dim. (D129)
func TestS16_24_View_ClosedRowPercentIsNotDim(t *testing.T) {
	for _, c := range closedCases {
		t.Run(c.name, func(t *testing.T) {
			_, d := c.usClosed(t, aaplDownOne)

			// Given established: the row is dimmed, so its percent is the
			// exception
			if cs, raw := cellsIn(t, d, "AAPL", "", "AAPL"); !allDim(cs) {
				t.Fatalf("given not established: the closed US row AAPL is not dimmed (its ticker is not dim): %q", raw)
			}

			// Then
			if cs, raw := cellsIn(t, d, "AAPL", "", "-1.00%"); anyDim(cs) {
				t.Errorf("the percent -1.00%% of the closed US row AAPL is dim: %q", raw)
			}
		})
	}
}

// S16.23 [view] Given B3 is open, the US market is closed and the cursor on a
// US row, when the view is drawn on a terminal, then no B3 row's ticker is
// dim. (D120)
func TestS16_23_View_OpenMarketRowsAreNotDim(t *testing.T) {
	for _, c := range closedCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: the cursor on AAPL; MSFT, another US row, is dimmed
			v, d := c.usClosed(t, nil)
			d = toCursor(t, v, d, "AAPL", len(c.rows))
			if cs, raw := cellsIn(t, d, "MSFT", "", "MSFT"); !allDim(cs) {
				t.Fatalf("given not established: the closed US row MSFT is not dimmed: %q", raw)
			}

			// Then
			for _, tk := range c.b3 {
				if cs, raw := cellsIn(t, d, tk, "", tk); anyDim(cs) {
					t.Errorf("the ticker of the B3 row %s is dim while B3 is open: %q", tk, raw)
				}
			}
		})
	}
}

// S16.28 [view] Given B3 is open, the US market is closed and the cursor on a
// US row, when the view is drawn on a terminal, then that row's ticker is not
// dim. (D131)
func TestS16_28_View_CursorTickerOfAClosedRowIsNotDim(t *testing.T) {
	for _, c := range closedCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: the cursor on AAPL; MSFT, another US row, is dimmed
			v, d := c.usClosed(t, nil)
			d = toCursor(t, v, d, "AAPL", len(c.rows))
			if cs, raw := cellsIn(t, d, "MSFT", "", "MSFT"); !allDim(cs) {
				t.Fatalf("given not established: the closed US row MSFT is not dimmed: %q", raw)
			}

			// Then
			if cs, raw := cellsIn(t, d, "AAPL", "▸", "AAPL"); anyDim(cs) {
				t.Errorf("the cursor row's ticker AAPL is dim: %q", raw)
			}
		})
	}
}

// S16.26 [view] Given B3 is open and the US market is closed, when the view
// is drawn on a terminal, then the S&P 500 entry of the summary line is not
// dim. (D120)
func TestS16_26_View_SummaryEntryOfAClosedMarketIsNotDim(t *testing.T) {
	for _, c := range closedCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: and the US rows dimmed
			_, d := c.usClosed(t, nil)
			if cs, raw := cellsIn(t, d, "MSFT", "", "MSFT"); !allDim(cs) {
				t.Fatalf("given not established: the closed US row MSFT is not dimmed: %q", raw)
			}

			// Then
			i := -1
			for j, l := range lines(d.text()) {
				if strings.Contains(l, "S&P 500 6,812.40") {
					i = j
					break
				}
			}
			if i < 0 {
				t.Fatalf("no summary entry S&P 500 6,812.40:\n%s", d.text())
			}
			if anyDim(cellsOf(t, styledLines(d.raw(), false)[i], "S&P 500 6,812.40 -0.11%")) {
				t.Errorf("the S&P 500 entry is dim: %q", d.f.Lines[i])
			}
		})
	}
}

// S16.3 [view, print] Given `NO_COLOR` is set, when the view or the one-shot
// output is drawn, then it contains no colour codes and no bold, dim or
// reverse text. (D25, D116)
// Shown with the rows of a closed market, which are dim on a terminal.
func TestS16_3_ClosedRows_NoColorMeansNoDimRows(t *testing.T) {
	for _, c := range closedCases {
		t.Run(c.name, func(t *testing.T) {
			// Given established: without NO_COLOR the US rows are dimmed
			_, on := c.usClosed(t, nil)
			if cs, raw := cellsIn(t, on, "MSFT", "", "MSFT"); !allDim(cs) {
				t.Fatalf("given not established: without NO_COLOR the closed US row MSFT is not dimmed: %q", raw)
			}

			// When
			_, d := c.open(t, onlyB3Open, map[string]string{"NO_COLOR": "1"}, []string{"B3 open", "US closed"}, nil)

			// Then
			if codes := styleCodes(d.raw()); len(codes) > 0 {
				t.Errorf("the frame holds the codes %v with NO_COLOR set:\n%q", codes, d.raw())
			}
		})
	}
}
