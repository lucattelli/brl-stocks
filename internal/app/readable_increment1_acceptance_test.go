package app_test

// Acceptance tests of slice 6 (readable list), increment 1: group headers
// and names, on the view and on `print` (spec 7.3 "Group header" and "Name",
// 7.4). Written from docs/spec.md and the view's test boundary before the
// implementation; they reuse the helpers of the earlier acceptance tests.
//
// The tests read a list line by its first word, after the margin of 7.3 and
// the cursor mark `▸` when the line has them, so that they hold on the view
// of the later increments as well.

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/lucattelli/brl-stocks/internal/market"
)

// ---------------------------------------------------------------------------
// Reading the list
// ---------------------------------------------------------------------------

// isHeaderOf reports whether line, without SGR codes, is the header line of
// the group: it starts with the group's name, alone or followed by more.
func isHeaderOf(line, name string) bool {
	l := strings.TrimSpace(line)
	return l == name || strings.HasPrefix(l, name+" ")
}

// groupHeaderAt returns the index of the one line that is the header of the
// group.
func groupHeaderAt(t *testing.T, out, name string) int {
	t.Helper()
	found := -1
	for i, l := range lines(out) {
		if isHeaderOf(l, name) {
			if found >= 0 {
				t.Fatalf("more than one line starting with the group name %q in:\n%s", name, out)
			}
			found = i
		}
	}
	if found < 0 {
		t.Fatalf("no header line starting with the group name %q in:\n%s", name, out)
	}
	return found
}

// columnHeaderAt returns the index of the column header: the one line whose
// first word is TICKER.
func columnHeaderAt(t *testing.T, out string) int {
	t.Helper()
	found := -1
	for i, l := range lines(out) {
		if f := strings.Fields(l); len(f) > 0 && f[0] == "TICKER" {
			if found >= 0 {
				t.Fatalf("more than one column header in:\n%s", out)
			}
			found = i
		}
	}
	if found < 0 {
		t.Fatalf("no column header (a line starting with TICKER) in:\n%s", out)
	}
	return found
}

// rowAt returns the index of the one line of the list that is the row of the
// ticker: the ticker is its first word, or its second after the cursor mark.
func rowAt(t *testing.T, out, ticker string) int {
	t.Helper()
	found := -1
	for i, l := range lines(out) {
		f := strings.Fields(l)
		if len(f) > 1 && f[0] == "▸" {
			f = f[1:]
		}
		if len(f) > 0 && f[0] == ticker {
			if found >= 0 {
				t.Fatalf("more than one line for row %s in:\n%s", ticker, out)
			}
			found = i
		}
	}
	if found < 0 {
		t.Fatalf("no line for row %s in:\n%s", ticker, out)
	}
	return found
}

// nameShown returns the name a row shows: what stands between its ticker and
// the currency symbol of its last price.
func nameShown(t *testing.T, out, ticker, symbol string) string {
	t.Helper()
	line := lines(out)[rowAt(t, out, ticker)]
	rest := line[strings.Index(line, ticker)+len(ticker):]
	i := strings.Index(rest, symbol)
	if i < 0 {
		t.Fatalf("row %s shows no last price with %q after its name: %q", ticker, symbol, line)
	}
	return strings.TrimSpace(rest[:i])
}

// ---------------------------------------------------------------------------
// Reading styling (design: the view's test boundary, "Styling")
// ---------------------------------------------------------------------------

// cell is one character of the output with the SGR codes in force on it.
type cell struct {
	r     rune
	codes map[string]bool
}

func (c cell) colour() string {
	for code := range c.codes {
		if len(code) == 2 && (code[0] == '3' || code[0] == '9') && code[1] >= '0' && code[1] <= '7' {
			return code
		}
		if code == "38" {
			return code
		}
	}
	return ""
}

// styledLines reads out line by line: each character with the codes met
// since the last reset. With carry false the styling starts anew on every
// line, as a frame's lines are read; with carry true it runs on from the
// line before, as a terminal reads a stream.
func styledLines(out string, carry bool) [][]cell {
	var all [][]cell
	state := map[string]bool{}
	for _, line := range lines(out) {
		if !carry {
			state = map[string]bool{}
		}
		var cells []cell
		rest := line
		for len(rest) > 0 {
			if loc := sgr.FindStringSubmatchIndex(rest); loc != nil && loc[0] == 0 {
				for _, p := range strings.Split(rest[loc[2]:loc[3]], ";") {
					if p == "" || p == "0" {
						state = map[string]bool{}
						continue
					}
					next := map[string]bool{p: true}
					for k := range state {
						next[k] = true
					}
					state = next
				}
				rest = rest[loc[1]:]
				continue
			}
			r, size := utf8.DecodeRuneInString(rest)
			cells = append(cells, cell{r: r, codes: state})
			rest = rest[size:]
		}
		all = append(all, cells)
	}
	return all
}

func cellsText(cs []cell) string {
	var b strings.Builder
	for _, c := range cs {
		b.WriteRune(c.r)
	}
	return b.String()
}

// cellsOf returns the cells of text where it is first found in the line.
func cellsOf(t *testing.T, cs []cell, text string) []cell {
	t.Helper()
	line := cellsText(cs)
	i := strings.Index(line, text)
	if i < 0 {
		t.Fatalf("%q not found in line %q", text, line)
	}
	start := utf8.RuneCountInString(line[:i])
	return cs[start : start+utf8.RuneCountInString(text)]
}

// headerCells returns the styled cells of the group's header line in a
// frame of the view.
func headerCells(t *testing.T, d drawn, name string) []cell {
	t.Helper()
	return styledLines(d.raw(), false)[groupHeaderAt(t, d.text(), name)]
}

// onATerminal establishes "drawn on a terminal": the frame carries styling.
func onATerminal(t *testing.T, d drawn) {
	t.Helper()
	if !strings.Contains(d.raw(), "\x1b[") {
		t.Fatalf("given not established: the frame has no styling at all, as if NO_COLOR were set:\n%s", d.text())
	}
}

// ---------------------------------------------------------------------------
// Watchlists of this increment
// ---------------------------------------------------------------------------

// listCase is a watchlist a criterion is run with: its own, and one of 20
// tickers (QR1).
type listCase struct {
	name   string
	config string
	load   func(w *world)
}

func groupOf(name string, tickers ...string) string {
	return "[[group]]\nname = \"" + name + "\"\ntickers = [\"" + strings.Join(tickers, `", "`) + "\"]\n"
}

func loadPlain(w *world)      { loadQuotes(w.src, w.now, true) }
func loadTwentyRows(w *world) { loadTwenty(w.src, w.now) }
func (c listCase) world(t *testing.T) *world {
	t.Helper()
	w := newWorld(t, bothOpen, c.config)
	c.load(w)
	return w
}

// view is the idle frame of the view opened on the case's watchlist.
func (c listCase) view(t *testing.T) drawn {
	t.Helper()
	d := openView(t, c.world(t), viewOpts{}).settled()
	t.Logf("frame:\n%s", d.text())
	return d
}

// print is the table `brl-stocks print` writes for the case's watchlist,
// piped.
func (c listCase) print(t *testing.T) string {
	t.Helper()
	out := c.world(t).runOK("print").stdout
	t.Logf("table:\n%s", out)
	return out
}

// The group "Tech" of S4.5: 14 rows, 9 with a positive day change and 5 with
// a negative one, mixed.
var (
	techTickers = []string{"AAPL", "MSFT", "GOOG", "AMZN", "NVDA", "META", "TSLA", "JPM", "KO", "F", "PETR4", "VALE3", "ITUB4", "BBDC4"}
	techOthers  = []string{"ABEV3", "WEGE3", "BBAS3", "BBSE3", "RENT3", "SUZB3"}
)

const techHeader = "Tech (14) · 9▲ 5▼"

// loadTech makes the source answer the 14 tickers of Tech: about 1 percent
// down for the third, sixth, ninth, twelfth and fourteenth, about 1 percent
// up for the nine others.
func loadTech(w *world) {
	for i, in := range instruments(techTickers...) {
		price := float64(100 + i)
		prev := price - 1
		if i%3 == 2 || i == 13 {
			prev = price + 1
		}
		s, at, currency := usSession, w.now.Add(-time.Second), "USD"
		if in.Market == market.B3 {
			s, at, currency = b3Session, w.now.Add(-15*time.Minute), "BRL"
		}
		w.src.answer(in, quote(in.Symbol+" Tech", currency, price, prev, s, at))
	}
}

func techCases() []listCase {
	return []listCase{
		{"criterion", groupOf("Tech", techTickers...), func(w *world) { loadPlain(w); loadTech(w) }},
		{"20 tickers", `tickers = ["` + strings.Join(techOthers, `", "`) + "\"]\n\n" + groupOf("Tech", techTickers...),
			func(w *world) { loadTwentyRows(w); loadTech(w) }},
	}
}

// The group "Mix" of S4.8: PETR4 is up (38,42 after 38,11), VALE3 shows a
// change of zero (61,07 after 61,07) and the source does not know XXXX9.
const mixHeader = "Mix (3) · 1▲ 0▼"

func mixCases() []listCase {
	others := append(append([]string{}, twentyB3[2:]...), twentyUS...)[:17]
	return []listCase{
		{"criterion", groupOf("Mix", "PETR4", "VALE3", "XXXX9"), loadPlain},
		{"20 tickers", `tickers = ["` + strings.Join(others, `", "`) + "\"]\n\n" + groupOf("Mix", "PETR4", "VALE3", "XXXX9"), loadTwentyRows},
	}
}

// twoGroupCases: the groups "Brasil" and "US" in that order, with nothing
// outside them.
type twoGroups struct {
	listCase
	b3, us []string
}

func twoGroupCases() []twoGroups {
	return []twoGroups{
		{listCase{"criterion", groupOf("Brasil", "PETR4", "VALE3") + "\n" + groupOf("US", "AAPL", "MSFT"), loadPlain},
			[]string{"PETR4", "VALE3"}, []string{"AAPL", "MSFT"}},
		{listCase{"20 tickers", groupedConfig(), loadTwentyRows}, twentyB3, twentyUS},
	}
}

// longName has 30 characters.
const longName = "Petroleo Brasileiro Holding SA"

// longNameCases: PETR4 carries a name of 30 characters.
func longNameCases(t *testing.T) []listCase {
	t.Helper()
	if n := utf8.RuneCountInString(longName); n != 30 {
		t.Fatalf("given not established: the name %q has %d characters, want 30", longName, n)
	}
	rename := func(w *world) { editQuote(w, petr4, func(q *market.Quote) { q.Name = longName }) }
	return []listCase{
		{"criterion", `tickers = ["PETR4", "AAPL"]` + "\n", func(w *world) { loadPlain(w); rename(w) }},
		{"20 tickers", twentyConfig(), func(w *world) { loadTwentyRows(w); rename(w) }},
	}
}

func plainNameCases() []listCase {
	return []listCase{
		{"criterion", `tickers = ["PETR4", "AAPL"]` + "\n", loadPlain},
		{"20 tickers", twentyConfig(), loadTwentyRows},
	}
}

// ---------------------------------------------------------------------------
// The assertions shared by the two surfaces
// ---------------------------------------------------------------------------

// assertHeadersInOrder: Brasil starts a header line above its rows, then US
// starts one above its rows.
func assertHeadersInOrder(t *testing.T, out string, b3, us []string) {
	t.Helper()
	brasil, usAt := groupHeaderAt(t, out, "Brasil"), groupHeaderAt(t, out, "US")
	if brasil >= usAt {
		t.Errorf("the header Brasil (line %d) is not above the header US (line %d):\n%s", brasil, usAt, out)
	}
	for _, tk := range b3 {
		if i := rowAt(t, out, tk); i <= brasil || i >= usAt {
			t.Errorf("row %s (line %d) is not under the header Brasil (line %d) and above the header US (line %d):\n%s", tk, i, brasil, usAt, out)
		}
	}
	for _, tk := range us {
		if i := rowAt(t, out, tk); i <= usAt {
			t.Errorf("row %s (line %d) is not under the header US (line %d):\n%s", tk, i, usAt, out)
		}
	}
}

// assertHeaderReads: the group's header line reads want. On the view the
// line starts after the margin (7.3); the table has none (7.4).
func assertHeaderReads(t *testing.T, out, name, want string, margin bool) {
	t.Helper()
	got := lines(out)[groupHeaderAt(t, out, name)]
	if margin {
		got = strings.TrimLeft(got, " ")
	}
	if got != want {
		t.Errorf("the header of %s reads %q, want %q:\n%s", name, got, want, out)
	}
}

// assertBlankAbove: the group's header is not the first line under the
// column header, and a blank line stands above it.
func assertBlankAbove(t *testing.T, out, name string) {
	t.Helper()
	h, col := groupHeaderAt(t, out, name), columnHeaderAt(t, out)
	if h <= col+1 {
		t.Fatalf("given not established: the header of %s (line %d) is the first line under the column header (line %d):\n%s", name, h, col, out)
	}
	if above := lines(out)[h-1]; strings.TrimSpace(above) != "" {
		t.Errorf("above the header of %s stands %q, want a blank line:\n%s", name, above, out)
	}
}

// assertHeaderFollowsColumns: the group's header is the line right under the
// column header.
func assertHeaderFollowsColumns(t *testing.T, out, name string) {
	t.Helper()
	h, col := groupHeaderAt(t, out, name), columnHeaderAt(t, out)
	if h != col+1 {
		t.Errorf("the header of %s is on line %d, want line %d, right under the column header (line %d):\n%s", name, h, col+1, col, out)
	}
}

// assertCutTo24: the name PETR4 shows has 24 characters, the last one `…`.
func assertCutTo24(t *testing.T, out string) {
	t.Helper()
	got := nameShown(t, out, "PETR4", "R$")
	if n := utf8.RuneCountInString(got); n != 24 {
		t.Errorf("the name shown, %q, has %d characters, want 24:\n%s", got, n, out)
	}
	if !strings.HasSuffix(got, "…") {
		t.Errorf("the name shown, %q, does not end with …:\n%s", got, out)
	}
}

// blankAboveCases: a group after tickers outside groups and a second group
// (criterion), and the second of two groups of ten (20 tickers).
var blankAboveCases = []struct {
	listCase
	headers []string
}{
	{listCase{"criterion", `tickers = ["PETR4"]` + "\n\n" + groupOf("Brasil", "VALE3", "ITUB4") + "\n" + groupOf("US", "AAPL", "MSFT"), loadPlain},
		[]string{"Brasil", "US"}},
	{listCase{"20 tickers", groupedConfig(), loadTwentyRows}, []string{"US"}},
}

// ---------------------------------------------------------------------------
// S4 - Groups
// ---------------------------------------------------------------------------

// S4.1 [view, print] Given a config with the groups "Brasil" and "US" in that
// order, when the view is drawn, then each name starts a header line above
// its rows, in that order. (D16, D50)
func TestS4_1_View_EachNameStartsAHeaderLineAboveItsRows(t *testing.T) {
	for _, c := range twoGroupCases() {
		t.Run(c.name, func(t *testing.T) {
			assertHeadersInOrder(t, c.view(t).text(), c.b3, c.us)
		})
	}
}

// S4.1 [view, print] Given a config with the groups "Brasil" and "US" in that
// order, when the view is drawn, then each name starts a header line above
// its rows, in that order. (D16, D50)
// On print: `brl-stocks print` is run, and the table shows the result.
func TestS4_1_Print_EachNameStartsAHeaderLineAboveItsRows(t *testing.T) {
	for _, c := range twoGroupCases() {
		t.Run(c.name, func(t *testing.T) {
			assertHeadersInOrder(t, c.print(t), c.b3, c.us)
		})
	}
}

// S4.5 [view, print] Given a group "Tech" of 14 rows, of which 9 show a
// positive day change and 5 a negative one, when the view is drawn, then its
// header reads `Tech (14) · 9▲ 5▼`. (D115, D127)
func TestS4_5_View_HeaderReadsNameRowsUpAndDown(t *testing.T) {
	for _, c := range techCases() {
		t.Run(c.name, func(t *testing.T) {
			assertHeaderReads(t, c.view(t).text(), "Tech", techHeader, true)
		})
	}
}

// S4.5 [view, print] Given a group "Tech" of 14 rows, of which 9 show a
// positive day change and 5 a negative one, when the view is drawn, then its
// header reads `Tech (14) · 9▲ 5▼`. (D115, D127)
// On print: `brl-stocks print` is run, and the table shows the result.
func TestS4_5_Print_HeaderReadsNameRowsUpAndDown(t *testing.T) {
	for _, c := range techCases() {
		t.Run(c.name, func(t *testing.T) {
			assertHeaderReads(t, c.print(t), "Tech", techHeader, false)
		})
	}
}

// S4.6 [view, print] Given a group whose header is not the first line under
// the column header, when the view is drawn, then a blank line stands above
// its header. (D115, D127)
func TestS4_6_View_BlankLineAboveAHeaderThatIsNotFirst(t *testing.T) {
	for _, c := range blankAboveCases {
		t.Run(c.name, func(t *testing.T) {
			f := c.view(t).text()
			for _, name := range c.headers {
				assertBlankAbove(t, f, name)
			}
		})
	}
}

// S4.6 [view, print] Given a group whose header is not the first line under
// the column header, when the view is drawn, then a blank line stands above
// its header. (D115, D127)
// On print: `brl-stocks print` is run, and the table shows the result.
func TestS4_6_Print_BlankLineAboveAHeaderThatIsNotFirst(t *testing.T) {
	for _, c := range blankAboveCases {
		t.Run(c.name, func(t *testing.T) {
			out := c.print(t)
			for _, name := range c.headers {
				assertBlankAbove(t, out, name)
			}
		})
	}
}

// S4.7 [view, print] Given a config whose first tickers are in a group, when
// the view is drawn, then that group's header follows the column header with
// no blank line between. (D115, D127)
func TestS4_7_View_FirstHeaderFollowsTheColumnHeader(t *testing.T) {
	for _, c := range twoGroupCases() {
		t.Run(c.name, func(t *testing.T) {
			assertHeaderFollowsColumns(t, c.view(t).text(), "Brasil")
		})
	}
}

// S4.7 [view, print] Given a config whose first tickers are in a group, when
// the view is drawn, then that group's header follows the column header with
// no blank line between. (D115, D127)
// On print: `brl-stocks print` is run, and the table shows the result.
func TestS4_7_Print_FirstHeaderFollowsTheColumnHeader(t *testing.T) {
	for _, c := range twoGroupCases() {
		t.Run(c.name, func(t *testing.T) {
			assertHeaderFollowsColumns(t, c.print(t), "Brasil")
		})
	}
}

// S4.8 [view, print] Given a group "Mix" of one row up, one row whose change
// shows as zero and one not-found row, when the view is drawn, then its
// header reads `Mix (3) · 1▲ 0▼`. (D127, D130)
func TestS4_8_View_ZeroAndNotFoundCountInTheRowsOnly(t *testing.T) {
	for _, c := range mixCases() {
		t.Run(c.name, func(t *testing.T) {
			assertHeaderReads(t, c.view(t).text(), "Mix", mixHeader, true)
		})
	}
}

// S4.8 [view, print] Given a group "Mix" of one row up, one row whose change
// shows as zero and one not-found row, when the view is drawn, then its
// header reads `Mix (3) · 1▲ 0▼`. (D127, D130)
// On print: `brl-stocks print` is run, and the table shows the result.
func TestS4_8_Print_ZeroAndNotFoundCountInTheRowsOnly(t *testing.T) {
	for _, c := range mixCases() {
		t.Run(c.name, func(t *testing.T) {
			assertHeaderReads(t, c.print(t), "Mix", mixHeader, false)
		})
	}
}

// ---------------------------------------------------------------------------
// S1 - Names
// ---------------------------------------------------------------------------

// S1.16 [view, print] Given a row whose name has 30 characters, when the row
// is drawn at full width, then the name shown has 24 characters and the last
// of them is `…`. (D127, D130)
func TestS1_16_View_LongNameIsCutTo24WithAnEllipsis(t *testing.T) {
	for _, c := range longNameCases(t) {
		t.Run(c.name, func(t *testing.T) {
			assertCutTo24(t, c.view(t).text())
		})
	}
}

// S1.16 [view, print] Given a row whose name has 30 characters, when the row
// is drawn at full width, then the name shown has 24 characters and the last
// of them is `…`. (D127, D130)
// On print: `brl-stocks print` is run, and the table shows the result; "at
// full width" is always.
func TestS1_16_Print_LongNameIsCutTo24WithAnEllipsis(t *testing.T) {
	for _, c := range longNameCases(t) {
		t.Run(c.name, func(t *testing.T) {
			assertCutTo24(t, c.print(t))
		})
	}
}

// S1.33 [view, print] Given a row whose name is `Apple Inc.`, when the row is
// drawn at full width, then the name reads `Apple Inc.`. (D127)
func TestS1_33_View_NameKeepsItsSuffix(t *testing.T) {
	for _, c := range plainNameCases() {
		t.Run(c.name, func(t *testing.T) {
			f := c.view(t).text()
			if got := nameShown(t, f, "AAPL", "US$"); got != "Apple Inc." {
				t.Errorf("the name shown is %q, want %q:\n%s", got, "Apple Inc.", f)
			}
		})
	}
}

// S1.33 [view, print] Given a row whose name is `Apple Inc.`, when the row is
// drawn at full width, then the name reads `Apple Inc.`. (D127)
// On print: `brl-stocks print` is run, and the table shows the result; "at
// full width" is always.
func TestS1_33_Print_NameKeepsItsSuffix(t *testing.T) {
	for _, c := range plainNameCases() {
		t.Run(c.name, func(t *testing.T) {
			out := c.print(t)
			if got := nameShown(t, out, "AAPL", "US$"); got != "Apple Inc." {
				t.Errorf("the name shown is %q, want %q:\n%s", got, "Apple Inc.", out)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// S13 - One-shot table
// ---------------------------------------------------------------------------

// S13.8 [print] Given a config with groups, when `brl-stocks print` is run,
// then each group's header is on a line of its own above its rows and starts
// with the group's name. (D16, D50, D127)
func TestS13_8_Print_GroupHeadersOnTheirOwnLinesStartWithTheName(t *testing.T) {
	cases := []struct {
		listCase
		outside         []string
		first, second   string
		firstR, secondR []string
	}{
		{listCase{"criterion", `tickers = ["PETR4"]` + "\n\n" + groupOf("Brasil", "VALE3", "ITUB4") + "\n" + groupOf("Tech", "AAPL", "MSFT"), loadPlain},
			[]string{"PETR4"}, "Brasil", "Tech", []string{"VALE3", "ITUB4"}, []string{"AAPL", "MSFT"}},
		{listCase{"20 tickers", groupedConfig(), loadTwentyRows}, nil, "Brasil", "US", twentyB3, twentyUS},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// When
			out := c.print(t)

			// Then: a line that starts with the name (groupHeaderAt), holding
			// no row, above the group's rows and below the rows before it
			first, second := groupHeaderAt(t, out, c.first), groupHeaderAt(t, out, c.second)
			for _, tk := range c.outside {
				if i := rowAt(t, out, tk); i >= first {
					t.Errorf("row %s (line %d), outside groups, is not above the header of %s (line %d):\n%s", tk, i, c.first, first, out)
				}
			}
			for _, tk := range c.firstR {
				if i := rowAt(t, out, tk); i <= first || i >= second {
					t.Errorf("row %s (line %d) is not under the header of %s (line %d) and above the header of %s (line %d):\n%s", tk, i, c.first, first, c.second, second, out)
				}
			}
			for _, tk := range c.secondR {
				if i := rowAt(t, out, tk); i <= second {
					t.Errorf("row %s (line %d) is not under the header of %s (line %d):\n%s", tk, i, c.second, second, out)
				}
			}
		})
	}
}

// S13.25 [print] Given a row whose name has 30 characters, when `brl-stocks
// print` is run, then the name shown has 24 characters and the last of them
// is `…`. (D115, D130)
func TestS13_25_Print_LongNameIsCutTo24WithAnEllipsis(t *testing.T) {
	for _, c := range longNameCases(t) {
		t.Run(c.name, func(t *testing.T) {
			assertCutTo24(t, c.print(t))
		})
	}
}

// S13.27 [print] Given a group "Tech" of 14 rows, 9 up and 5 down, when
// `brl-stocks print` is run, then a line of the output reads
// `Tech (14) · 9▲ 5▼`. (D115, D127)
func TestS13_27_Print_ALineReadsTheHeaderWithItsDigest(t *testing.T) {
	for _, c := range techCases() {
		t.Run(c.name, func(t *testing.T) {
			out := c.print(t)
			n := 0
			for _, l := range lines(out) {
				if l == techHeader {
					n++
				}
			}
			if n != 1 {
				t.Errorf("%d lines of the output read %q, want one:\n%s", n, techHeader, out)
			}
		})
	}
}

// S13.29 [print] Given a terminal and a config with groups, when `brl-stocks
// print` is run, then no group header line has colour. (D115)
func TestS13_29_Print_NoGroupHeaderLineHasColour(t *testing.T) {
	cases := []struct {
		listCase
		headers []string
	}{
		{techCases()[0], []string{"Tech"}},
		{techCases()[1], []string{"Tech"}},
		{listCase{"two groups", groupOf("Brasil", "PETR4", "VALE3", "ITUB4") + "\n" + groupOf("US", "AAPL", "MSFT"), loadPlain}, []string{"Brasil", "US"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// Given: a terminal, where the table has colour (the day changes)
			out := c.world(t).runTerminal(true, nil, "print").stdout
			t.Logf("table:\n%q", out)
			if !colourCode(out) {
				t.Fatalf("given not established: on a terminal the table has no colour at all:\n%q", out)
			}

			// Then: no character of a group header line is coloured, read
			// as a terminal reads the stream
			styled := styledLines(out, true)
			for _, name := range c.headers {
				h := groupHeaderAt(t, plain(out), name)
				if esc := lines(out)[h]; colourCode(esc) {
					t.Errorf("the header line of %s sets a colour: %q", name, esc)
				}
				for _, cl := range styled[h] {
					if cl.r != ' ' && cl.colour() != "" {
						t.Errorf("the header line of %s has %q in colour (SGR %s): %q", name, string(cl.r), cl.colour(), lines(out)[h])
						break
					}
				}
			}
		})
	}
}

// ---------------------------------------------------------------------------
// S16 - Colour and emphasis
// ---------------------------------------------------------------------------

// S16.16 [view] Given a config with a group, when the view is drawn on a
// terminal, then the group's name in its header is bold. (D127, D136)
func TestS16_16_View_GroupNameIsBold(t *testing.T) {
	for _, c := range twoGroupCases() {
		t.Run(c.name, func(t *testing.T) {
			// Given
			d := c.view(t)
			onATerminal(t, d)

			// Then
			for _, name := range []string{"Brasil", "US"} {
				for _, cl := range cellsOf(t, headerCells(t, d, name), name) {
					if !cl.codes["1"] {
						t.Errorf("the group name %s is not all bold: %q is not, in %q", name, string(cl.r), d.f.Lines[groupHeaderAt(t, d.text(), name)])
						break
					}
				}
			}
		})
	}
}

// S16.17 [view] Given a group with 9 rows up and 5 down, when the view is
// drawn on a terminal, then `9▲` is green and `5▼` is red. (D127, D130)
func TestS16_17_View_UpCountIsGreenAndDownCountIsRed(t *testing.T) {
	for _, c := range techCases() {
		t.Run(c.name, func(t *testing.T) {
			// Given
			d := c.view(t)
			onATerminal(t, d)
			header := headerCells(t, d, "Tech")
			raw := d.f.Lines[groupHeaderAt(t, d.text(), "Tech")]

			// Then
			for _, want := range []struct{ text, colour, code string }{{"9▲", "green", "32"}, {"5▼", "red", "31"}} {
				if !strings.Contains(cellsText(header), want.text) {
					t.Errorf("the header of Tech does not show %s: %q", want.text, raw)
					continue
				}
				for _, cl := range cellsOf(t, header, want.text) {
					if cl.colour() != want.code {
						t.Errorf("%s is not all %s (SGR %s): %q has colour %q, in %q", want.text, want.colour, want.code, string(cl.r), cl.colour(), raw)
						break
					}
				}
			}
		})
	}
}

// S16.29 [view] Given a config with a group, when the view is drawn on a
// terminal, then the number of rows and the digest in its header are not
// bold. (D136)
func TestS16_29_View_RowCountAndDigestAreNotBold(t *testing.T) {
	cases := []struct {
		listCase
		name, after string // the group, and its header after the name
	}{
		{listCase{"criterion", groupOf("Brasil", "PETR4", "VALE3", "ITUB4"), loadPlain}, "Brasil", " (3) · 1▲ 1▼"},
		{techCases()[1], "Tech", " (14) · 9▲ 5▼"},
	}
	for _, c := range cases {
		t.Run(c.listCase.name, func(t *testing.T) {
			// Given: a terminal, and the header with its number of rows and
			// its digest
			d := c.view(t)
			onATerminal(t, d)
			header := headerCells(t, d, c.name)
			raw := d.f.Lines[groupHeaderAt(t, d.text(), c.name)]
			if !strings.Contains(cellsText(header), c.name+c.after) {
				t.Fatalf("given not established: the header of %s does not show its number of rows and its digest, %q: %q", c.name, c.after, raw)
			}

			// Then
			for _, cl := range cellsOf(t, header, c.after) {
				if cl.r != ' ' && cl.codes["1"] {
					t.Errorf("%q, after the group name, is bold in %q", string(cl.r), raw)
					break
				}
			}
		})
	}
}
