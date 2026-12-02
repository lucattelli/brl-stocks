package app_test

// Acceptance tests of slice 6 (readable list), increment 2: dim text,
// yellow, the dots before the market states, and no styling with NO_COLOR
// (spec 7.3 "Styling", "Closed market", "Error line"). Written from
// docs/spec.md and the view's test boundary before the implementation; they
// reuse the helpers of the earlier acceptance tests, those of increment 1
// (styledLines, cellsOf, rowAt, columnHeaderAt, onATerminal) above all.

import (
	"strings"
	"testing"
	"time"

	"github.com/lucattelli/brl-stocks/internal/provider"
)

// ---------------------------------------------------------------------------
// Reading styling
// ---------------------------------------------------------------------------

// lineCells returns the styled cells of line i of a frame of the view.
func lineCells(d drawn, i int) []cell {
	return styledLines(d.raw(), false)[i]
}

// rowCells returns the styled cells of the row of the ticker.
func rowCells(t *testing.T, d drawn, ticker string) []cell {
	t.Helper()
	return lineCells(d, rowAt(t, d.text(), ticker))
}

// cellsAfter returns the cells of text where it is first found in the line
// after the first occurrence of after.
func cellsAfter(t *testing.T, cs []cell, after, text string) []cell {
	t.Helper()
	from := cellsOf(t, cs, after)
	start := 0
	for i := range cs {
		if &cs[i] == &from[0] {
			start = i + len(from)
			break
		}
	}
	return cellsOf(t, cs[start:], text)
}

// assertDim: every cell of cs that holds something other than a space is
// dim (SGR 2).
func assertDim(t *testing.T, cs []cell, what, raw string) {
	t.Helper()
	for _, c := range cs {
		if c.r != ' ' && !c.codes["2"] {
			t.Errorf("%s is not all dim: %q is not, in %q", what, string(c.r), raw)
			return
		}
	}
}

// styleCodes lists the codes of out that are a colour, bold (1), dim (2) or
// reverse video (7), each once.
func styleCodes(out string) []string {
	seen := map[string]bool{}
	var found []string
	for _, m := range sgr.FindAllStringSubmatch(out, -1) {
		for _, p := range strings.Split(m[1], ";") {
			if p == "1" || p == "2" || p == "7" || colourCode("\x1b["+p+"m") || p == "38" || p == "48" {
				if !seen[p] {
					seen[p] = true
					found = append(found, p)
				}
			}
		}
	}
	return found
}

// hasCode reports whether out holds an SGR sequence with the code.
func hasCode(out, code string) bool {
	for _, m := range sgr.FindAllStringSubmatch(out, -1) {
		for _, p := range strings.Split(m[1], ";") {
			if p == code {
				return true
			}
		}
	}
	return false
}

// currencyOf is the currency symbol a row of the ticker shows.
func currencyOf(ticker string) string {
	for _, b := range twentyB3 {
		if b == ticker {
			return "R$"
		}
	}
	return "US$"
}

// ---------------------------------------------------------------------------
// Watchlists of this increment
// ---------------------------------------------------------------------------

// rowsCase is a watchlist with every row holding a quote, both markets open:
// the criterion's own and one of 20 tickers (QR1).
type rowsCase struct {
	listCase
	tickers []string
}

func rowsCases() []rowsCase {
	return []rowsCase{
		{plainNameCases()[0], []string{"PETR4", "AAPL"}},
		{plainNameCases()[1], twentyTickers()},
	}
}

// marketsCase is a watchlist at Monday 13:30 UTC, B3 open and the US market
// closed (the source reports Friday's US session).
type marketsCase struct {
	name, config string
	load         func(src *fakeSource, now time.Time)
	tickers      []string
}

func usClosedCases() []marketsCase {
	return []marketsCase{
		{"criterion", plainConfig, func(src *fakeSource, now time.Time) { loadQuotes(src, now, false) }, []string{"PETR4", "VALE3", "AAPL"}},
		{"20 tickers", twentyConfig(), loadTwentyUSClosed, twentyTickers()},
	}
}

// usClosedView is the idle frame of the view with B3 open and the US market
// closed, established from the status line.
func usClosedView(t *testing.T, c marketsCase) (drawn, int) {
	t.Helper()
	w := newWorld(t, onlyB3Open, c.config)
	c.load(w.src, w.now)
	d := openView(t, w, viewOpts{}).settled()
	t.Logf("frame:\n%s", d.text())
	i, st := statusLine(t, d.text())
	if !strings.Contains(st, "B3 open") || !strings.Contains(st, "US closed") {
		t.Fatalf("given not established: the status line does not show B3 open and the US market closed: %q", st)
	}
	return d, i
}

// noColorCase is a watchlist for S16.3 that gives the view every kind of
// styling: tickers outside groups, groups (bold names, coloured counts), rows
// up and down (colour), a closed market while the other is open (dim rows),
// a stale row and an error line (yellow), the cursor (bold), and, after a
// refresh that changes PETR4's price, its flash (reverse video).
type noColorCase struct {
	name, config string
	load         func(src *fakeSource, now time.Time)
	groups       []string
	tickers      []string
}

func noColorCases() []noColorCase {
	return []noColorCase{
		{"criterion", `tickers = ["PETR4", "AAPL"]` + "\n\n" + groupOf("Brasil", "VALE3", "ITUB4") + "\n" + groupOf("US", "MSFT"),
			func(src *fakeSource, now time.Time) { loadQuotes(src, now, false) },
			[]string{"Brasil", "US"}, []string{"PETR4", "AAPL", "VALE3", "ITUB4", "MSFT"}},
		{"20 tickers", groupedConfig(), loadTwentyUSClosed, []string{"Brasil", "US"}, twentyTickers()},
	}
}

// noColorWorld: Monday 13:30 UTC, B3 open and the US closed; a print has
// filled the cache; from then on every fetch of ITUB4 fails.
func (c noColorCase) world(t *testing.T, env map[string]string) *world {
	t.Helper()
	w := clockWorld(t, onlyB3Open, c.config)
	c.load(w.src, w.now)
	w.prime(petr4, itub4)
	w.src.fail(itub4, provider.Unavailable)
	for k, v := range env {
		w.env[k] = v
	}
	return w
}

// viewFrames opens the view on the case's world and returns the idle frame
// after it opens and the idle frame right after a refresh (r) that changes
// PETR4's last price, when its flash would be on screen.
func (c noColorCase) viewFrames(t *testing.T, env map[string]string) (*clockRun, []drawn) {
	t.Helper()
	w := c.world(t, env)
	v := openOnClock(t, w)
	opened := v.settled(viewGuard)
	v.elapse(5 * time.Second)
	w.src.setPrice(petr4, 39.00)
	_, refreshed := v.press("r")
	t.Logf("frame after r:\n%s", refreshed.text())
	return v, []drawn{opened, refreshed}
}

// ---------------------------------------------------------------------------
// S5 - Markets that are closed
// ---------------------------------------------------------------------------

// S5.5 [view] Given the US market is closed and B3 is open, when the view is
// drawn, then the status line starts with `● B3 open · ○ US closed`. On
// `print`: S13.14. (D15, D47, D127)
func TestS5_5_View_StatusLineStartsWithTheMarketsAfterTheirDots(t *testing.T) {
	for _, c := range usClosedCases() {
		t.Run(c.name, func(t *testing.T) {
			// Given and when
			d, _ := usClosedView(t, c)

			// Then
			const want = "● B3 open · ○ US closed"
			if _, st := statusLine(t, d.text()); !strings.HasPrefix(st, want) {
				t.Errorf("the status line reads %q, want it to start with %q", st, want)
			}
		})
	}
}

// S5.18 [view] Given no cache and a source that cannot be reached, when the
// view is drawn, then the status line starts with `○ B3 unknown · ○ US
// unknown`. (D74, D130)
func TestS5_18_View_NoQuoteAtAllMeansMarketsUnknown(t *testing.T) {
	for _, c := range failureCases() {
		t.Run(c.name, func(t *testing.T) {
			// Given: an empty cache folder, and every request fails as
			// unreachable
			w := newWorld(t, bothOpen, c.config)
			c.prices(w)
			w.src.failAll(provider.Unavailable)

			// When
			v := openView(t, w, viewOpts{})
			d := v.settled()
			t.Logf("frame:\n%s", d.text())
			if w.src.total() == 0 {
				t.Fatalf("given not established: the view sent no request to the source")
			}

			// Then
			const want = "○ B3 unknown · ○ US unknown"
			if _, st := statusLine(t, d.text()); !strings.HasPrefix(st, want) {
				t.Errorf("the status line reads %q, want it to start with %q", st, want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// S16 - Colour and emphasis
// ---------------------------------------------------------------------------

// S16.3 [view, print] Given `NO_COLOR` is set, when the view or the one-shot
// output is drawn, then it contains no colour codes and no bold, dim or
// reverse text. (D25, D116)
func TestS16_3_View_NoColorMeansNoColourBoldDimOrReverse(t *testing.T) {
	for _, c := range noColorCases() {
		t.Run(c.name, func(t *testing.T) {
			// Given established: without NO_COLOR the same view has colour
			// and bold, so their absence means something; dim and reverse
			// video are checked where the view draws them
			_, on := c.viewFrames(t, nil)
			all := on[0].raw() + "\n" + on[1].raw()
			if !colourCode(all) || !hasCode(all, "1") {
				t.Fatalf("given not established: without NO_COLOR the view lacks colour or bold (codes found: %v):\n%q", styleCodes(all), all)
			}
			for code, what := range map[string]string{"2": "dim text", "7": "reverse video (the flash)"} {
				if !hasCode(all, code) {
					t.Logf("without NO_COLOR the view draws no %s: this run does not show that NO_COLOR removes it", what)
				}
			}

			// When: NO_COLOR set
			v, frames := c.viewFrames(t, map[string]string{"NO_COLOR": "1"})

			// Given established: the frames hold what would be styled
			f := frames[1].text()
			for _, g := range c.groups {
				groupHeaderAt(t, f, g)
			}
			for _, tk := range c.tickers {
				rowAt(t, f, tk)
			}
			if line := lines(f)[rowAt(t, f, "PETR4")]; !strings.Contains(line, "39,00") {
				t.Fatalf("given not established: PETR4 does not show its new price R$ 39,00 after r: %q", line)
			}
			if line := lines(f)[rowAt(t, f, "ITUB4")]; !viewStaleMark.MatchString(line) {
				t.Fatalf("given not established: ITUB4, whose fetches fail, is not marked stale: %q", line)
			}

			// Then
			for i, d := range frames {
				if codes := styleCodes(d.raw()); len(codes) > 0 {
					t.Errorf("frame %d holds the codes %v with NO_COLOR set:\n%q", i, codes, d.raw())
				}
			}
			if codes := styleCodes(v.stdout.String() + v.stderr.String()); len(codes) > 0 {
				t.Errorf("the output streams hold the codes %v with NO_COLOR set: stdout %q, stderr %q", codes, v.stdout.String(), v.stderr.String())
			}
		})
	}
}

// S16.3 [view, print] Given `NO_COLOR` is set, when the view or the one-shot
// output is drawn, then it contains no colour codes and no bold, dim or
// reverse text. (D25, D116)
// On print: `brl-stocks print` is run on a terminal, and the table shows the
// result.
func TestS16_3_Print_NoColorMeansNoColourBoldDimOrReverse(t *testing.T) {
	for _, c := range noColorCases() {
		t.Run(c.name, func(t *testing.T) {
			// run: a print on a terminal two minutes after the cache was
			// filled, so that the B3 rows are fetched again and ITUB4 fails
			run := func(env map[string]string) result {
				w := newWorld(t, onlyB3Open, c.config)
				c.load(w.src, w.now)
				w.prime(petr4, itub4)
				w.src.fail(itub4, provider.Unavailable)
				w.advance(2 * time.Minute)
				return w.runTerminal(true, env, "print")
			}

			// Given established: without NO_COLOR the same table has colour
			if on := run(nil); !colourCode(on.stdout) {
				t.Fatalf("given not established: without NO_COLOR the table on a terminal has no colour either:\n%q", on.stdout)
			}

			// When
			r := run(map[string]string{"NO_COLOR": "1"})
			t.Logf("table:\n%s\nerror stream:\n%s", r.stdout, r.stderr)

			// Given established: the table holds the groups and the rows
			out := plain(r.stdout)
			for _, g := range c.groups {
				groupHeaderAt(t, out, g)
			}
			for _, tk := range c.tickers {
				rowAt(t, out, tk)
			}

			// Then
			if codes := styleCodes(r.stdout); len(codes) > 0 {
				t.Errorf("standard output holds the codes %v with NO_COLOR set:\n%q", codes, r.stdout)
			}
			if codes := styleCodes(r.stderr); len(codes) > 0 {
				t.Errorf("the error stream holds the codes %v with NO_COLOR set:\n%q", codes, r.stderr)
			}
		})
	}
}

// S16.5 [view] Given a watchlist with rows, when the view is drawn on a
// terminal, then the column header is dim. (D127)
func TestS16_5_View_ColumnHeaderIsDim(t *testing.T) {
	for _, c := range rowsCases() {
		t.Run(c.name, func(t *testing.T) {
			// Given
			d := c.view(t)
			onATerminal(t, d)
			for _, tk := range c.tickers {
				rowAt(t, d.text(), tk)
			}

			// Then
			i := columnHeaderAt(t, d.text())
			assertDim(t, lineCells(d, i), "the column header", d.f.Lines[i])
		})
	}
}

// S16.19 [view] Given a row with a quote, when it is drawn on a terminal,
// then its currency symbol is dim. (D127)
func TestS16_19_View_CurrencySymbolIsDim(t *testing.T) {
	for _, c := range rowsCases() {
		t.Run(c.name, func(t *testing.T) {
			// Given
			d := c.view(t)
			onATerminal(t, d)

			// Then
			for _, tk := range c.tickers {
				sym := currencyOf(tk)
				cs := rowCells(t, d, tk)
				assertDim(t, cellsAfter(t, cs, tk, sym+" "), "the currency symbol "+sym+" of row "+tk, d.f.Lines[rowAt(t, d.text(), tk)])
			}
		})
	}
}

// S16.20 [view] Given a row with a quote, when it is drawn on a terminal at
// full width, then its name is dim. (D127)
func TestS16_20_View_NameIsDim(t *testing.T) {
	for _, c := range rowsCases() {
		t.Run(c.name, func(t *testing.T) {
			// Given: at full width, every column is there, the sparkline's
			// included
			d := c.view(t)
			onATerminal(t, d)
			if h := lines(d.text())[columnHeaderAt(t, d.text())]; !strings.Contains(h, "NAME") || !strings.Contains(h, "TODAY") {
				t.Fatalf("given not established: the view is not at full width, its column header reads %q", h)
			}

			// Then
			for _, tk := range c.tickers {
				name := nameShown(t, d.text(), tk, currencyOf(tk))
				if name == "" {
					t.Fatalf("given not established: row %s shows no name: %q", tk, lines(d.text())[rowAt(t, d.text(), tk)])
				}
				assertDim(t, cellsAfter(t, rowCells(t, d, tk), tk, name), "the name of row "+tk, d.f.Lines[rowAt(t, d.text(), tk)])
			}
		})
	}
}

// S16.21 [view] Given a row with a quote that is not stale, when it is drawn
// on a terminal, then its quote time is dim. (D126, D127)
func TestS16_21_View_QuoteTimeIsDim(t *testing.T) {
	for _, c := range rowsCases() {
		t.Run(c.name, func(t *testing.T) {
			// Given: both markets open; B3 quotes from 15 minutes ago, US
			// quotes from a second ago, fetched now
			w := c.world(t)
			d := openView(t, w, viewOpts{}).settled()
			t.Logf("frame:\n%s", d.text())
			onATerminal(t, d)

			// Then
			for _, tk := range c.tickers {
				line := lines(d.text())[rowAt(t, d.text(), tk)]
				if viewStaleMark.MatchString(line) {
					t.Fatalf("given not established: row %s is stale: %q", tk, line)
				}
				at := w.now.Add(-time.Second)
				if currencyOf(tk) == "R$" {
					at = w.now.Add(-15 * time.Minute)
				}
				want := wantTime(at, w.now)
				assertDim(t, cellsAfter(t, rowCells(t, d, tk), currencyOf(tk), want), "the quote time "+want+" of row "+tk, d.f.Lines[rowAt(t, d.text(), tk)])
			}
		})
	}
}

// S16.14 [view] Given a failed refresh, when the view is drawn on a terminal,
// then the error line is in the terminal palette's yellow. (D127)
func TestS16_14_View_ErrorLineIsYellow(t *testing.T) {
	for _, c := range failureCases() {
		t.Run(c.name, func(t *testing.T) {
			// Given: every request fails as unreachable
			w := newWorld(t, bothOpen, c.config)
			c.prices(w)
			w.src.failAll(provider.Unavailable)

			// When
			d := openView(t, w, viewOpts{}).settled()
			t.Logf("frame:\n%s", d.text())
			text := theErrorLine(t, d.text(), c.tickers...)
			i := -1
			for j, l := range lines(d.text()) {
				if l == text {
					i = j
				}
			}

			// Then
			for _, cl := range lineCells(d, i) {
				if cl.r != ' ' && cl.colour() != "33" {
					t.Errorf("the error line is not all yellow (SGR 33): %q has colour %q, in %q", string(cl.r), cl.colour(), d.f.Lines[i])
					break
				}
			}
		})
	}
}

// S16.15 [view] Given B3 is open and the US market is closed, when the view
// is drawn on a terminal, then the `●` before `B3 open` is green. (D127)
func TestS16_15_View_DotBeforeAnOpenMarketIsGreen(t *testing.T) {
	for _, c := range usClosedCases() {
		t.Run(c.name, func(t *testing.T) {
			// Given and when
			d, i := usClosedView(t, c)
			onATerminal(t, d)

			// Then
			dot := cellsOf(t, lineCells(d, i), "● B3 open")[0]
			if dot.colour() != "32" {
				t.Errorf("the ● before B3 open has colour %q, want green (SGR 32): %q", dot.colour(), d.f.Lines[i])
			}
		})
	}
}

// S16.25 [view] Given B3 is open and the US market is closed, when the view
// is drawn on a terminal, then the `○` before `US closed` has no colour and is
// not dim. (D131)
func TestS16_25_View_CircleBeforeAClosedMarketIsPlain(t *testing.T) {
	for _, c := range usClosedCases() {
		t.Run(c.name, func(t *testing.T) {
			// Given and when
			d, i := usClosedView(t, c)
			onATerminal(t, d)

			// Then
			circle := cellsOf(t, lineCells(d, i), "○ US closed")[0]
			if circle.colour() != "" {
				t.Errorf("the ○ before US closed has colour %q, want none: %q", circle.colour(), d.f.Lines[i])
			}
			if circle.codes["2"] {
				t.Errorf("the ○ before US closed is dim: %q", d.f.Lines[i])
			}
		})
	}
}
