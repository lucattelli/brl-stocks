package app_test

// Acceptance tests of slice 7 (movers), increment 2: the size of the day
// change, and the price flash (spec 7.3 "Day change" and "Price flash").
// Written from docs/spec.md and the view's test boundary before the
// implementation; they reuse the helpers of the earlier acceptance tests
// (styledLines, cellsOf, cellsAfter, rowCells, styleCodes, hasCode,
// clockWorld, openOnClock).
//
// A refresh that changes a price is made as the design's boundary section
// ("Styling", "The price flash") says: the view opens on a clock, 5 seconds
// pass, the stand-in source changes its answer, and `r` is pressed.

import (
	"strings"
	"testing"
	"time"

	"github.com/lucattelli/brl-stocks/internal/market"
)

// ---------------------------------------------------------------------------
// Helpers of this increment
// ---------------------------------------------------------------------------

// changeCase: a watchlist where one row is given a day change of its own,
// the criterion's and one of 20 tickers (QR1), both markets open.
type changeCase struct {
	name, config string
	load         func(src *fakeSource, now time.Time)
}

var changeCases = []changeCase{
	{"criterion", plainConfig, func(src *fakeSource, now time.Time) { loadQuotes(src, now, true) }},
	{"20 tickers", twentyConfig(), func(src *fakeSource, now time.Time) { loadTwenty(src, now) }},
}

// viewWithChange opens the view with the row of in at price after a close
// of prev, and returns the idle frame.
func viewWithChange(t *testing.T, c changeCase, in market.Instrument, price, prev float64) drawn {
	t.Helper()
	w := newWorld(t, bothOpen, c.config)
	c.load(w.src, w.now)
	editQuote(w, in, func(q *market.Quote) {
		q.Price, q.PrevClose = price, prev
		q.Low, q.High = min(price, prev)*0.99, max(price, prev)*1.01
	})
	d := openView(t, w, viewOpts{}).settled()
	t.Logf("frame:\n%s", d.text())
	onATerminal(t, d)
	return d
}

// assertCodeOn: every cell of text in the row carries code, or none does,
// as want says.
func assertCodeOn(t *testing.T, d drawn, ticker, text, code string, want bool, what string) {
	t.Helper()
	cs := rowCells(t, d, ticker)
	raw := d.f.Lines[rowAt(t, d.text(), ticker)]
	for _, c := range cellsOf(t, cs, text) {
		if c.r != ' ' && c.codes[code] != want {
			t.Errorf("%q of row %s: %s is %v for %q, want %v, in %q", text, ticker, what, !want, string(c.r), want, raw)
			return
		}
	}
}

// flashCase: a watchlist on a clock whose PETR4 shows 38,42 from the fetch
// at start.
var flashCases = []changeCase{
	{"criterion", plainConfig, func(src *fakeSource, now time.Time) { loadQuotes(src, now, true) }},
	{"20 tickers", twentyConfig(), func(src *fakeSource, now time.Time) { loadTwenty(src, now) }},
}

// priceCells are the cells of the price number of the row (the text after
// its currency symbol).
func priceCells(t *testing.T, d drawn, ticker, symbol, number string) []cell {
	t.Helper()
	return cellsAfter(t, rowCells(t, d, ticker), symbol, number)
}

func reversed(cs []cell) (all, any bool) {
	all = true
	for _, c := range cs {
		if c.r == ' ' {
			continue
		}
		all = all && c.codes["7"]
		any = any || c.codes["7"]
	}
	return all, any
}

// refreshedTo opens the view on a clock, lets 5 seconds pass, makes the
// source answer PETR4 at price and presses `r`. It returns the run, the
// idle frame after the view opened and the idle frame right after `r`.
func refreshedTo(t *testing.T, c changeCase, price float64, env map[string]string) (*clockRun, *world, drawn, drawn) {
	t.Helper()
	w := clockWorld(t, bothOpen, c.config)
	c.load(w.src, w.now)
	for k, v := range env {
		w.env[k] = v
	}
	v := openOnClock(t, w)
	opened := v.settled(viewGuard)
	if line := lines(opened.text())[rowAt(t, opened.text(), "PETR4")]; !strings.Contains(line, "R$ 38,42") {
		t.Fatalf("given not established: PETR4 does not show 38,42 from the fetch at start: %q", line)
	}
	v.elapse(5 * time.Second)
	w.src.setPrice(petr4, price)
	at, after := v.press("r")
	if v.src.requestedFrom(petr4, at, at) == 0 {
		t.Fatalf("given not established: r did not request PETR4 at once (requests at %v)", v.src.times(petr4))
	}
	t.Logf("frame after r:\n%s", after.text())
	return v, w, opened, after
}

// ---------------------------------------------------------------------------
// S16 - The size of the day change
// ---------------------------------------------------------------------------

// S16.7 [view] Given a B3 row whose day change is +3.00 percent, when it is
// drawn on a terminal, then its change value and its percent are bold.
// (D123, D130)
func TestS16_7_View_ChangeOfThreePercentIsBold(t *testing.T) {
	for _, c := range changeCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: PETR4 at 103,00 after a close of 100,00
			d := viewWithChange(t, c, petr4, 103, 100)

			// Then
			assertCodeOn(t, d, "PETR4", "+3,00", "1", true, "bold")
			assertCodeOn(t, d, "PETR4", "+3,00%", "1", true, "bold")
		})
	}
}

// S16.8 [view] Given a US row whose day change is -0.24 percent, when it is
// drawn on a terminal, then its change value and its percent are dim.
// (D123, D130)
func TestS16_8_View_ChangeUnderAQuarterPercentIsDim(t *testing.T) {
	for _, c := range changeCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: AAPL at 99.76 after a close of 100.00
			d := viewWithChange(t, c, aapl, 99.76, 100)

			// Then
			assertCodeOn(t, d, "AAPL", "-0.24", "2", true, "dim")
			assertCodeOn(t, d, "AAPL", "-0.24%", "2", true, "dim")
		})
	}
}

// S16.9 [view] Given a row whose day change is +0.25 percent, when it is
// drawn on a terminal, then its change value and its percent are neither
// bold nor dim. (D123, D130)
func TestS16_9_View_ChangeOfAQuarterPercentIsPlain(t *testing.T) {
	for _, c := range changeCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: PETR4 at 100,25 after a close of 100,00; beside it, as a
			// control, VALE3 at +5,00% and ITUB4 at -0,10%
			ctl := changeCase{c.name, c.config, func(src *fakeSource, now time.Time) {
				c.load(src, now)
				for in, p := range map[market.Instrument][2]float64{vale3: {105, 100}, itub4: {99.90, 100}} {
					q := src.quotes[in]
					q.Price, q.PrevClose = p[0], p[1]
					q.Low, q.High = min(p[0], p[1])*0.99, max(p[0], p[1])*1.01
					src.answer(in, q)
				}
			}}
			if c.name == "criterion" {
				ctl.config = `tickers = ["PETR4", "VALE3", "ITUB4", "AAPL"]` + "\n"
			}
			d := viewWithChange(t, ctl, petr4, 100.25, 100)

			// Given established: the change is drawn in colour, and the view
			// does make a change bold or dim by its size, so the absence
			// below means something
			assertCodeOn(t, d, "PETR4", "+0,25%", "32", true, "green")
			if !t.Failed() {
				assertCodeOn(t, d, "VALE3", "+5,00%", "1", true, "bold (control, +5,00%)")
				assertCodeOn(t, d, "ITUB4", "-0,10%", "2", true, "dim (control, -0,10%)")
			}
			if t.Failed() {
				t.FailNow()
			}

			// Then
			for _, text := range []string{"+0,25", "+0,25%"} {
				assertCodeOn(t, d, "PETR4", text, "1", false, "bold")
				assertCodeOn(t, d, "PETR4", text, "2", false, "dim")
			}
		})
	}
}

// S16.27 [view] Given a B3 row whose day change is +2.996 percent, when it
// is drawn on a terminal, then its percent reads `+3,00%` and is bold.
// (D130)
func TestS16_27_View_PercentRoundedToThreeIsBold(t *testing.T) {
	for _, c := range changeCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: PETR4 at 102,996 after a close of 100,00
			d := viewWithChange(t, c, petr4, 102.996, 100)

			// Then
			if line := lines(d.text())[rowAt(t, d.text(), "PETR4")]; !strings.Contains(line, "+3,00%") {
				t.Fatalf("the percent of PETR4 does not read +3,00%%: %q", line)
			}
			assertCodeOn(t, d, "PETR4", "+3,00%", "1", true, "bold")
		})
	}
}

// ---------------------------------------------------------------------------
// S13 - One-shot table
// ---------------------------------------------------------------------------

// S13.28 [print] Given a terminal and rows with day changes of +5 percent and
// +0.10 percent, when `brl-stocks print` is run, then the output has no bold,
// dim or reverse text. (D115)
func TestS13_28_Print_NoBoldDimOrReverseOnATerminal(t *testing.T) {
	for _, c := range changeCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: PETR4 +5,00%, AAPL +0.10%
			w := newWorld(t, bothOpen, c.config)
			c.load(w.src, w.now)
			editQuote(w, petr4, func(q *market.Quote) { q.Price, q.PrevClose = 105, 100 })
			editQuote(w, aapl, func(q *market.Quote) { q.Price, q.PrevClose = 100.10, 100 })

			// When
			r := w.runTerminal(true, nil, "print")
			t.Logf("table:\n%s", r.stdout)

			// Given established: a terminal, where the table is in colour,
			// and the two changes
			if !colourCode(r.stdout) {
				t.Fatalf("given not established: the table on a terminal has no colour:\n%q", r.stdout)
			}
			out := plain(r.stdout)
			if l := rowLine(t, out, "PETR4"); !strings.Contains(l, "+5,00%") {
				t.Fatalf("given not established: PETR4 does not show +5,00%%: %q", l)
			}
			if l := rowLine(t, out, "AAPL"); !strings.Contains(l, "+0.10%") {
				t.Fatalf("given not established: AAPL does not show +0.10%%: %q", l)
			}

			// Then
			for _, code := range []string{"1", "2", "7"} {
				if hasCode(r.stdout, code) {
					t.Errorf("the table holds SGR %s (bold 1, dim 2, reverse 7):\n%q", code, r.stdout)
				}
			}
		})
	}
}

// ---------------------------------------------------------------------------
// S1 - The price flash
// ---------------------------------------------------------------------------

// S1.26 [view] Given the view open on a terminal and a row that shows the
// price 38,42 from a refresh of this run, when the next refresh brings the
// price 38,50, then the row's price is in reverse video. (D127, D130)
func TestS1_26_View_ChangedPriceFlashes(t *testing.T) {
	for _, c := range flashCases {
		t.Run(c.name, func(t *testing.T) {
			// Given and when
			_, _, _, after := refreshedTo(t, c, 38.50, nil)

			// Then
			cs := priceCells(t, after, "PETR4", "R$", "38,50")
			if all, _ := reversed(cs); !all {
				t.Errorf("the price 38,50 of PETR4 is not all in reverse video after the refresh: %q", after.f.Lines[rowAt(t, after.text(), "PETR4")])
			}
		})
	}
}

// S1.27 [view] Given a price shown in reverse video after a refresh changed
// it, when 2 seconds have passed since that refresh, then the price is no
// longer in reverse video. (D127)
func TestS1_27_View_FlashEndsAfterTwoSeconds(t *testing.T) {
	for _, c := range flashCases {
		t.Run(c.name, func(t *testing.T) {
			// Given
			v, _, _, after := refreshedTo(t, c, 38.50, nil)
			if all, _ := reversed(priceCells(t, after, "PETR4", "R$", "38,50")); !all {
				t.Fatalf("given not established: the price 38,50 is not in reverse video after the refresh: %q", after.f.Lines[rowAt(t, after.text(), "PETR4")])
			}
			requests := v.src.total()

			// When
			d := v.elapse(2 * time.Second)

			// Then
			if n := v.src.total() - requests; n != 0 {
				t.Fatalf("given not established: %d requests in the 2 seconds, a new refresh", n)
			}
			if _, any := reversed(priceCells(t, d, "PETR4", "R$", "38,50")); any {
				t.Errorf("2 seconds after the refresh the price 38,50 is still in reverse video: %q", d.f.Lines[rowAt(t, d.text(), "PETR4")])
			}
		})
	}
}

// S1.28 [view] Given no cache, when the view starts and a row's first quote
// arrives, then the row's price is not in reverse video. (D127)
func TestS1_28_View_FirstQuoteDoesNotFlash(t *testing.T) {
	for _, c := range flashCases {
		t.Run(c.name, func(t *testing.T) {
			// Given and when: no cache; the first quote, 38,42, arrives at
			// start
			v, _, opened, _ := refreshedTo(t, c, 38.50, nil)

			// Then
			if _, any := reversed(priceCells(t, opened, "PETR4", "R$", "38,42")); any {
				t.Errorf("the first quote's price 38,42 is in reverse video: %q", opened.f.Lines[rowAt(t, opened.text(), "PETR4")])
			}

			// Given established: the view does flash a price a later refresh
			// changes, so the absence above means something
			last, _ := v.latestFrame()
			if all, _ := reversed(priceCells(t, last, "PETR4", "R$", "38,50")); !all {
				t.Fatalf("given not established: the view flashes no changed price either (38,50 after r): %q", last.f.Lines[rowAt(t, last.text(), "PETR4")])
			}
		})
	}
}

// S1.37 [view] Given a cache that holds the price 38,42 for a row, when the
// view starts on a terminal and the source's first answer brings the price
// 38,50, then the row's price is not in reverse video. (D127, D131)
func TestS1_37_View_FirstAnswerOverACachedPriceDoesNotFlash(t *testing.T) {
	for _, c := range flashCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: a print fills the cache with 38,42; two minutes later
			// the source answers 38,50
			w := clockWorld(t, bothOpen, c.config)
			c.load(w.src, w.now)
			if out := w.prime(petr4).stdout; !strings.Contains(rowLine(t, out, "PETR4"), "R$ 38,42") {
				t.Fatalf("given not established: the print did not show 38,42: %q", rowLine(t, out, "PETR4"))
			}
			w.advance(2 * time.Minute)
			w.src.setPrice(petr4, 38.50)

			// When
			v := openOnClock(t, w)
			d := v.settled(viewGuard)
			t.Logf("frame:\n%s", d.text())
			if len(v.src.times(petr4)) == 0 {
				t.Fatalf("given not established: the view did not ask the source for PETR4")
			}

			// Then
			cs := priceCells(t, d, "PETR4", "R$", "38,50")
			if _, any := reversed(cs); any {
				t.Errorf("the first answer's price 38,50, over the cached 38,42, is in reverse video: %q", d.f.Lines[rowAt(t, d.text(), "PETR4")])
			}

			// Given established: a later change does flash
			v.elapse(5 * time.Second)
			w.src.setPrice(petr4, 38.60)
			_, after := v.press("r")
			if all, _ := reversed(priceCells(t, after, "PETR4", "R$", "38,60")); !all {
				t.Fatalf("given not established: the view flashes no changed price either (38,60 after r): %q", after.f.Lines[rowAt(t, after.text(), "PETR4")])
			}
		})
	}
}

// S1.38 [view] Given the view open on a terminal and a row that shows the
// price 38,42 from a refresh of this run, when the next refresh brings the
// price 38,50, then the row's currency symbol is not in reverse video.
// (D137)
func TestS1_38_View_FlashLeavesTheCurrencySymbol(t *testing.T) {
	for _, c := range flashCases {
		t.Run(c.name, func(t *testing.T) {
			// Given and when
			_, _, _, after := refreshedTo(t, c, 38.50, nil)
			raw := after.f.Lines[rowAt(t, after.text(), "PETR4")]
			if all, _ := reversed(priceCells(t, after, "PETR4", "R$", "38,50")); !all {
				t.Fatalf("given not established: the price 38,50 does not flash after the refresh: %q", raw)
			}

			// Then
			if _, any := reversed(cellsOf(t, rowCells(t, after, "PETR4"), "R$")); any {
				t.Errorf("the currency symbol R$ is in reverse video: %q", raw)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// S2 - Summary line
// ---------------------------------------------------------------------------

// S2.11 [view] Given the view open on a terminal and a summary entry with a
// value, when a refresh brings a different value, then the entry is not in
// reverse video. (D130)
func TestS2_11_View_SummaryEntryDoesNotFlash(t *testing.T) {
	for _, c := range flashCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: the Ibovespa at 158.432; the refresh brings 160.000, and
			// PETR4 38,50 in the same refresh
			w := clockWorld(t, bothOpen, c.config)
			c.load(w.src, w.now)
			v := openOnClock(t, w)
			opened := v.settled(viewGuard)
			if !strings.Contains(opened.text(), "IBOV 158.432") {
				t.Fatalf("given not established: the summary line does not show IBOV 158.432:\n%s", opened.text())
			}
			v.elapse(5 * time.Second)
			w.src.setPrice(ibov, 160000.00)
			w.src.setPrice(petr4, 38.50)

			// When
			_, d := v.press("r")
			t.Logf("frame after r:\n%s", d.text())

			// Given established: the entry changed, and the view flashes the
			// row whose price changed in the same refresh
			i := -1
			for j, l := range lines(d.text()) {
				if strings.Contains(l, "IBOV 160.000") {
					i = j
					break
				}
			}
			if i < 0 {
				t.Fatalf("given not established: the summary line does not show IBOV 160.000 after the refresh:\n%s", d.text())
			}
			if all, _ := reversed(priceCells(t, d, "PETR4", "R$", "38,50")); !all {
				t.Fatalf("given not established: the view flashes no changed price either (PETR4 38,50): %q", d.f.Lines[rowAt(t, d.text(), "PETR4")])
			}

			// Then
			entry := cellsOf(t, lineCells(d, i), "IBOV 160.000")
			if _, any := reversed(entry); any {
				t.Errorf("the summary entry IBOV is in reverse video after its value changed: %q", d.f.Lines[i])
			}
		})
	}
}

// ---------------------------------------------------------------------------
// S16.3 again, with the movers
// ---------------------------------------------------------------------------

// S16.3 [view, print] Given `NO_COLOR` is set, when the view or the one-shot
// output is drawn, then it contains no colour codes and no bold, dim or
// reverse text. (D25, D116)
// Shown with a row over the bold threshold (+5%) and a flashing price.
func TestS16_3_Movers_NoColorMeansNoBoldOrFlash(t *testing.T) {
	for _, c := range flashCases {
		t.Run(c.name, func(t *testing.T) {
			bigMover := changeCase{c.name, c.config, func(src *fakeSource, now time.Time) {
				c.load(src, now)
				q := src.quotes[vale3]
				q.Price, q.PrevClose = 64.12, 61.07 // +4,99%
				src.answer(vale3, q)
			}}

			// Given established: without NO_COLOR, the same run draws bold
			// (the big mover) and reverse video (the flash)
			_, _, opened, after := refreshedTo(t, bigMover, 38.50, nil)
			on := opened.raw() + "\n" + after.raw()
			if !hasCode(on, "1") || !hasCode(on, "7") || !colourCode(on) {
				t.Fatalf("given not established: without NO_COLOR the view lacks bold, reverse video or colour (codes %v):\n%q", styleCodes(on), on)
			}

			// When: NO_COLOR set
			v, _, opened, after := refreshedTo(t, bigMover, 38.50, map[string]string{"NO_COLOR": "1"})
			if l := lines(opened.text())[rowAt(t, opened.text(), "VALE3")]; !strings.Contains(l, "+4,99%") {
				t.Fatalf("given not established: VALE3 does not show +4,99%%: %q", l)
			}

			// Then
			for i, d := range []drawn{opened, after} {
				if codes := styleCodes(d.raw()); len(codes) > 0 {
					t.Errorf("frame %d holds the codes %v with NO_COLOR set:\n%q", i, codes, d.raw())
				}
			}
			if codes := styleCodes(v.stdout.String() + v.stderr.String()); len(codes) > 0 {
				t.Errorf("the output streams hold the codes %v with NO_COLOR set", codes)
			}
		})
	}
}
