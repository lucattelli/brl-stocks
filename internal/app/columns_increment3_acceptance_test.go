package app_test

// Acceptance tests of slice 8 (columns and width), increment 3: the
// sparkline's colour per character, and the stale mark (spec 7.3
// "Sparkline", "Styling"). Written from docs/spec.md and the view's test
// boundary before the implementation; they reuse the helpers of the earlier
// acceptance tests (sparkColours, setSeries, primeThenFail, cellsOf).

import (
	"strings"
	"testing"
	"time"

	"github.com/lucattelli/brl-stocks/internal/market"
	"github.com/lucattelli/brl-stocks/internal/provider"
)

// sparkCase is a watchlist, the criterion's and one of 20 tickers (QR1),
// both markets open, at a terminal far wider than the list ("at full
// width").
var sparkCases = colCases

// sparkRow opens the view with the row of in given the previous close prev
// and the series vals, and returns the idle frame and the colours of its
// sparkline's characters.
func sparkRow(t *testing.T, c colCase, in market.Instrument, prev float64, vals ...float64) (drawn, []string) {
	t.Helper()
	w := newWorld(t, bothOpen, c.config)
	c.load(w.src, w.now)
	editQuote(w, in, func(q *market.Quote) { q.PrevClose = prev })
	setSeries(w.src, in, vals...)
	d := openSized(t, w, wideStatus, viewHeight).settled()
	t.Logf("frame:\n%s", d.text())
	onATerminal(t, d)
	cs := sparkColours(t, d, in.Symbol)
	if len(cs) != len(vals) {
		t.Fatalf("given not established: row %s, its series %d prices, has a sparkline of %d characters: %q", in.Symbol, len(vals), len(cs), rowLine(t, d.text(), in.Symbol))
	}
	return d, cs
}

// assertSparkColours: the characters of the row's sparkline are in the
// colours want ("" none, "31" red, "32" green).
func assertSparkColours(t *testing.T, d drawn, ticker string, got, want []string) {
	t.Helper()
	names := map[string]string{"": "no colour", "31": "red", "32": "green"}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("character %d of %s's sparkline has colour %q, want %s: %q", i+1, ticker, got[i], names[want[i]], rowOnTerminal(t, d.raw(), ticker))
		}
	}
}

func repeat(s string, n int) []string {
	var r []string
	for i := 0; i < n; i++ {
		r = append(r, s)
	}
	return r
}

// ---------------------------------------------------------------------------
// S10 - Sparkline colour
// ---------------------------------------------------------------------------

// S10.5 [view] Given a row whose prices of the day are all above its
// previous close, when it is drawn on a terminal at full width, then every
// character of its sparkline is in the terminal palette's green. (D25, D117)
func TestS10_5_Columns_PricesAboveTheCloseAreGreen(t *testing.T) {
	for _, c := range sparkCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: AAPL, previous close 200, its series all above
			d, cs := sparkRow(t, c, aapl, 200, 210, 230, 220, 240, 229.87)

			// Then
			assertSparkColours(t, d, "AAPL", cs, repeat("32", 5))
		})
	}
}

// S10.6 [view] Given a row whose prices of the day are all below its
// previous close, when it is drawn on a terminal at full width, then every
// character of its sparkline is in the terminal palette's red. (D25, D117)
func TestS10_6_Columns_PricesBelowTheCloseAreRed(t *testing.T) {
	for _, c := range sparkCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: PETR4 with a previous close of 40, its series all below
			d, cs := sparkRow(t, c, petr4, 40, 37, 39, 36, 38.42)

			// Then
			assertSparkColours(t, d, "PETR4", cs, repeat("31", 4))
		})
	}
}

// S10.7 [view] Given a row whose series holds a price equal to its previous
// close, when it is drawn on a terminal at full width, then that price's
// character has no colour. (D117)
func TestS10_7_Columns_PriceAtTheCloseHasNoColour(t *testing.T) {
	for _, c := range sparkCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: PETR4, previous close 38.11; its second price is 38.11
			d, cs := sparkRow(t, c, petr4, 38.11, 37, 38.11, 39, 38.42)

			// Given established: the prices beside it are coloured
			if cs[0] == "" && cs[2] == "" {
				t.Fatalf("given not established: no character of the sparkline is in colour (%v): %q", cs, rowOnTerminal(t, d.raw(), "PETR4"))
			}

			// Then
			if cs[1] != "" {
				t.Errorf("the character of the price equal to the previous close has colour %q, want none: %q", cs[1], rowOnTerminal(t, d.raw(), "PETR4"))
			}
		})
	}
}

// S10.26 [view] Given a row with previous close 10 whose series is the prices
// 9, 9, 11, 11, when it is drawn on a terminal at full width, then the first
// two characters of its sparkline are red and the last two green. (D117)
func TestS10_26_Columns_EachCharacterHasItsOwnColour(t *testing.T) {
	for _, c := range sparkCases {
		t.Run(c.name, func(t *testing.T) {
			// Given
			w := newWorld(t, bothOpen, c.config)
			c.load(w.src, w.now)
			editQuote(w, petr4, func(q *market.Quote) { q.PrevClose, q.Price, q.Low, q.High = 10, 11, 9, 11 })
			setSeries(w.src, petr4, 9, 9, 11, 11)
			d := openSized(t, w, wideStatus, viewHeight).settled()
			t.Logf("frame:\n%s", d.text())
			cs := sparkColours(t, d, "PETR4")
			if len(cs) != 4 {
				t.Fatalf("given not established: the sparkline of 4 prices has %d characters: %q", len(cs), rowLine(t, d.text(), "PETR4"))
			}

			// Then
			assertSparkColours(t, d, "PETR4", cs, []string{"31", "31", "32", "32"})
		})
	}
}

// ---------------------------------------------------------------------------
// S16 - The stale mark
// ---------------------------------------------------------------------------

// staleView: a cache from a print 12 minutes ago; every fetch of PETR4 fails
// from then on, so the view shows it stale, `!12m`.
func staleView(t *testing.T, c failureCase) (drawn, []cell, string) {
	t.Helper()
	w := newWorld(t, bothOpen, c.config)
	c.prices(w)
	primeThenFail(w, 12*time.Minute, instruments(c.tickers...), func(src *fakeSource) { src.fail(petr4, provider.Unavailable) })
	d := openView(t, w, viewOpts{}).settled()
	t.Logf("frame:\n%s", d.text())
	onATerminal(t, d)
	line := lines(d.text())[rowAt(t, d.text(), "PETR4")]
	mark := viewStaleMark.FindString(line)
	if mark == "" {
		t.Fatalf("given not established: PETR4, whose fetch failed, carries no stale mark: %q", line)
	}
	if !strings.Contains(line, "R$ 38,42") {
		t.Fatalf("given not established: PETR4 does not keep its last price: %q", line)
	}
	return d, cellsAfter(t, rowCells(t, d, "PETR4"), "R$", mark), d.f.Lines[rowAt(t, d.text(), "PETR4")]
}

// S16.6 [view] Given a stale row, when it is drawn on a terminal, then its
// stale mark is in the terminal palette's yellow. (D126)
func TestS16_6_View_StaleMarkIsYellow(t *testing.T) {
	for _, c := range failureCases() {
		t.Run(c.name, func(t *testing.T) {
			_, mark, raw := staleView(t, c)
			for _, cl := range mark {
				if cl.colour() != "33" {
					t.Errorf("the stale mark is not all yellow (SGR 33): %q has colour %q, in %q", string(cl.r), cl.colour(), raw)
					break
				}
			}
		})
	}
}

// S16.22 [view] Given a stale row, when it is drawn on a terminal, then its
// stale mark is not dim. (D126)
func TestS16_22_View_StaleMarkIsNotDim(t *testing.T) {
	for _, c := range failureCases() {
		t.Run(c.name, func(t *testing.T) {
			_, mark, raw := staleView(t, c)
			for _, cl := range mark {
				if cl.codes["2"] {
					t.Errorf("the stale mark is dim: %q is, in %q", string(cl.r), raw)
					break
				}
			}
		})
	}
}
