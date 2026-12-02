package render

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lucattelli/brl-stocks/internal/config"
	"github.com/lucattelli/brl-stocks/internal/market"
)

// View is everything the output is drawn from.
type View struct {
	Cfg    config.Config
	Snap   market.Snapshot
	Health market.Health
	Now    time.Time
	Zone   *time.Location // for quote times; the machine's zone
	Colour bool           // colour the day change: a terminal, and NO_COLOR not set (D25)
	Sort   Sort           // the order of the rows inside each group; the table keeps file order
	Width  int            // the screen's width, to drop columns from; 0: no limit (the table)
	// Sparkline adds the TODAY column: the view has it, print does not (7.3, 7.4).
	Sparkline bool
	// Emphasis is the view's styling beyond the day change's colour: the
	// group name bold and the digest's counts coloured (D127, D136). The
	// table has none (D115). It counts only with Colour.
	Emphasis bool
	// NoGroups draws every row of the file as one list, without group
	// headers, in the current sort; a ticker in two groups is two rows
	// (the view's `g`, D122, D130).
	NoGroups bool
	// Flash holds the rows whose last price a refresh just changed: in the
	// view the number is in reverse video, not its currency symbol (D127,
	// D137).
	Flash map[market.Instrument]bool
	// Margin starts the column header and every line of the list after two
	// cells, and marks the cursor row: `▸` in the first cell of its margin,
	// its ticker bold (the view, D121, D130). The table has neither (D115).
	Margin bool
	// Cursor is the cursor row's place among the rows of the list, from 0;
	// only with Margin.
	Cursor int

	memo *memo // what one drawing computes once, not per row; set by prepared
}

// memo holds the wanted rows and the state of each market for one drawing.
type memo struct {
	want []market.Instrument
	open map[market.Market][2]bool // open, known
}

// prepared returns v with its memo, made once per drawing.
func (v View) prepared() View {
	if v.memo == nil {
		v.memo = &memo{want: v.Cfg.Want(), open: map[market.Market][2]bool{}}
	}
	return v
}

// marketOpen is market.MarketOpen for v, computed once per market.
func (v View) marketOpen(m market.Market) (open, known bool) {
	if v.memo == nil {
		return market.MarketOpen(m, v.want(), v.Snap, v.Now)
	}
	if r, ok := v.memo.open[m]; ok {
		return r[0], r[1]
	}
	open, known = market.MarketOpen(m, v.memo.want, v.Snap, v.Now)
	v.memo.open[m] = [2]bool{open, known}
	return open, known
}

// Sort is the order of the rows inside each group (D31, D50).
type Sort int

const (
	FileOrder Sort = iota // as in the file
	ByChange              // day change percent, highest first
	ByTicker              // ticker, A to Z
)

// String names the order as the status line gives it.
func (s Sort) String() string {
	switch s {
	case ByChange:
		return "day change"
	case ByTicker:
		return "ticker"
	}
	return "file order"
}

// sorted orders one group's rows by v.Sort; rows without a quote go last,
// in file order (D50).
func (v View) sorted(tickers []market.Instrument) []market.Instrument {
	out := append([]market.Instrument{}, tickers...)
	if v.Sort == FileOrder {
		return out
	}
	sort.SliceStable(out, func(i, j int) bool {
		_, qi := v.dayChange(out[i])
		_, qj := v.dayChange(out[j])
		if qi != qj {
			return qi
		}
		if !qi {
			return false
		}
		if v.Sort == ByTicker {
			return out[i].Symbol < out[j].Symbol
		}
		_, pi := change(v.Snap[out[i]].Quote)
		_, pj := change(v.Snap[out[j]].Quote)
		return pi > pj
	})
	return out
}

// Colours of the terminal's own palette (D25, spec 7.3).
const (
	green = "\x1b[32m"
	red   = "\x1b[31m"
	bold  = "\x1b[1m"
	dim   = "\x1b[2m"
	// reverse is reverse video, for the price flash (D127).
	reverse = "\x1b[7m"
	yellow  = "\x1b[33m"
	reset   = "\x1b[0m"
)

// Yellow is the error line of the view in the palette's yellow (D127); s
// as it is when the view's styling is off (NO_COLOR, D116).
func Yellow(v View, s string) string { return v.styled(yellow, s) }

// dimCell dims a row's cell in the view (D127): the name, the currency
// symbol of the last price, and the quote time without its stale mark,
// which is not dim (D126). Other cells are returned as they are.
//
// A row of a closed market, while another market is open, also has its
// ticker, last price, day low, range bar and day high dim; its change and
// sparkline keep their own styling, and the cursor row's ticker is not dim
// (D120, D129, D131). Dim text is dim once, whatever its causes (D129).
func (v View) dimCell(in market.Instrument, i int, c string, closed bool) string {
	switch i {
	case 0, 5, 6, 7:
		if closed {
			return v.styled(dim, c)
		}
	case 1:
		return v.styled(dim, c)
	case 2:
		for _, sym := range []string{"R$ ", "US$ "} {
			if strings.HasPrefix(c, sym) {
				price := c[len(sym):]
				switch {
				case v.Flash[in] && closed:
					price = v.styled("\x1b[2;7m", price)
				case v.Flash[in]:
					price = v.styled(reverse, price) // the price flash (D127, D137)
				case closed:
					price = v.styled(dim, price)
				}
				return v.styled(dim, strings.TrimSuffix(sym, " ")) + " " + price
			}
		}
		if closed {
			return v.styled(dim, c)
		}
	case 8:
		// The stale mark is in the palette's yellow, not dim (D126).
		if t, mark, ok := strings.Cut(c, " "); ok {
			return v.styled(dim, t) + " " + v.styled(yellow, mark)
		}
		return v.styled(dim, c)
	}
	return c
}

// changeCell styles a row's change value or percent: green or red by the
// sign of the change as shown (D25, D50), and in the view bold when the
// percent as shown is 3.00 or more either way, dim when it is under 0.25
// (D123, D130).
func (v View) changeCell(c string, val, pct float64) string {
	if !v.Colour {
		return c
	}
	var codes []string
	switch shownSign(val, 2) {
	case 1:
		codes = append(codes, "32")
	case -1:
		codes = append(codes, "31")
	}
	if v.Emphasis {
		switch hundredths := math.Abs(math.Round(pct * 100)); {
		case hundredths >= 300:
			codes = append(codes, "1")
		case hundredths < 25:
			codes = append(codes, "2")
		}
	}
	if len(codes) == 0 {
		return c
	}
	return "\x1b[" + strings.Join(codes, ";") + "m" + c + reset
}

// PriceShown is a quote's last price as a row shows it, without its
// currency symbol: what the price flash compares (D130).
func PriceShown(in market.Instrument, q *market.Quote) string {
	return number(q.Price, 2, brazilian(in))
}

// styled wraps s in code when the view's emphasis is on.
func (v View) styled(code, s string) string {
	if !v.Colour || !v.Emphasis {
		return s
	}
	return code + s + reset
}

// shownSign is the sign of a day change as it is shown with the given
// decimals: 0 when it shows as zero (D50, D130).
func shownSign(change float64, decimals int) int {
	r := math.Round(change * math.Pow(10, float64(decimals)))
	switch {
	case r > 0:
		return 1
	case r < 0:
		return -1
	}
	return 0
}

// groupHeader is a group's header line: its name, then a digest of the
// number of rows, the rows up and the rows down, by the day change as shown;
// a change shown as zero, a not-found row and a row with no data count in
// the number only (7.3, D127, D130). In the view the name is bold and the
// two counts are green and red, a count of zero uncoloured (D136).
func (v View) groupHeader(name string, rows []market.Instrument) string {
	up, down := 0, 0
	for _, in := range rows {
		if val, ok := v.dayChange(in); ok {
			switch shownSign(val, 2) {
			case 1:
				up++
			case -1:
				down++
			}
		}
	}
	// A count of zero has no colour, as a change shown as zero has none (D50).
	count := func(n int, mark, colour string) string {
		s := fmt.Sprintf("%d%s", n, mark)
		if n == 0 {
			return s
		}
		return v.styled(colour, s)
	}
	return fmt.Sprintf("%s (%d) · %s %s", v.styled(bold, name), len(rows), count(up, "▲", green), count(down, "▼", red))
}

// paint colours s by the sign of a day change as it is shown with the given
// decimals; a change that shows as zero stays uncoloured (D50).
func (v View) paint(s string, change float64, decimals int) string {
	switch sign := shownSign(change, decimals); {
	case !v.Colour || sign == 0:
		return s
	case sign > 0:
		return green + s + reset
	}
	return red + s + reset
}

// dayChange is the change value of a row with a quote to show, for colour.
func (v View) dayChange(in market.Instrument) (float64, bool) {
	switch st, _ := v.state(in); st {
	case market.NotFound, market.NoData:
		return 0, false
	}
	val, _ := change(v.Snap[in].Quote)
	return val, true
}

const dash = "—"

var labels = map[string]string{"IBOV": "IBOV", "SP500": "S&P 500", "USDBRL": "USD/BRL"}
var names = map[string]string{"IBOV": "Ibovespa", "SP500": "S&P 500", "USDBRL": "USD/BRL"}

func (v View) want() []market.Instrument {
	if v.memo != nil {
		return v.memo.want
	}
	return v.Cfg.Want()
}

func (v View) state(in market.Instrument) (market.State, time.Duration) {
	open, _ := v.marketOpen(in.Hours())
	return market.Classify(v.Snap[in], open, v.Cfg.Interval, v.Now)
}

// brazilian reports whether an instrument's numbers use the R$ format.
func brazilian(in market.Instrument) bool {
	return in.Market == market.B3 || in.Symbol == "IBOV" || in.Market == market.FX
}

func change(q *market.Quote) (value, percent float64) {
	value = q.Price - q.PrevClose
	if q.PrevClose != 0 {
		percent = value / q.PrevClose * 100
	}
	return value, percent
}

func (v View) quoteTime(t time.Time) string {
	zone := v.Zone
	if zone == nil {
		zone = time.Local
	}
	lt, ln := t.In(zone), v.Now.In(zone)
	if lt.Year() == ln.Year() && lt.YearDay() == ln.YearDay() {
		return lt.Format("15:04")
	}
	return lt.Format("02/01")
}

func age(d time.Duration) string {
	switch {
	case d < time.Minute:
		return fmt.Sprintf("!%ds", int(d/time.Second))
	case d < time.Hour:
		return fmt.Sprintf("!%dm", int(d/time.Minute))
	case d < 24*time.Hour:
		return fmt.Sprintf("!%dh", int(d/time.Hour))
	}
	return fmt.Sprintf("!%dd", int(d/(24*time.Hour)))
}

// marketLine is the last line of the table: the state of each market (D47).
func (v View) marketLine() string {
	word := func(m market.Market) string {
		open, known := v.marketOpen(m)
		switch {
		case !known:
			return "unknown"
		case open:
			return "open"
		}
		return "closed"
	}
	return "B3 " + word(market.B3) + " · US " + word(market.US)
}

// summaryEntry is one entry of the summary line: its label and value, and
// its percent (coloured), which a narrow screen leaves out first.
type summaryEntry struct {
	base    string
	percent string // "" when the entry has no quote
	cells   int    // the terminal cells of the percent, without colour
}

func (v View) summaryEntries() []summaryEntry {
	var out []summaryEntry
	for _, in := range v.Cfg.Summary {
		label := labels[in.Symbol]
		e := v.Snap[in]
		if e.Quote == nil {
			out = append(out, summaryEntry{base: label + " " + dash})
			continue
		}
		decimals := 2
		switch in.Symbol {
		case "IBOV":
			decimals = 0
		case "USDBRL":
			decimals = 4
		}
		_, pct := change(e.Quote)
		br := brazilian(in)
		p := signed(pct, 2, br) + "%"
		out = append(out, summaryEntry{base: label + " " + number(e.Quote.Price, decimals, br), percent: v.paint(p, pct, 2), cells: utf8.RuneCountInString(p)})
	}
	return out
}

const summarySep = "    "

// summaryLine joins the entries. With a width set (the view), a line too
// wide leaves out every entry's percent first, then whole entries from the
// right; an entry is never cut (D96).
func (v View) summaryLine() string {
	entries := v.summaryEntries()
	join := func(n int, percents bool) (string, int) {
		var parts []string
		cells := 0
		for i, e := range entries[:n] {
			s, c := e.base, utf8.RuneCountInString(e.base)
			if percents && e.percent != "" {
				s, c = s+" "+e.percent, c+1+e.cells
			}
			if i > 0 {
				c += len(summarySep)
			}
			parts, cells = append(parts, s), cells+c
		}
		return strings.Join(parts, summarySep), cells
	}
	line, cells := join(len(entries), true)
	if v.Width <= 0 || cells <= v.Width {
		return line
	}
	for n := len(entries); n > 0; n-- {
		if line, cells = join(n, false); cells <= v.Width {
			return line
		}
	}
	return ""
}

// SummaryLine is the line of summary entries (spec 7.3, 7.4), or "" when
// the config hides it.
func SummaryLine(v View) string {
	v = v.prepared()
	if len(v.Cfg.Summary) == 0 {
		return ""
	}
	return v.summaryLine()
}

// MarketLine gives the state of each market: the last line of the table
// (D47, D74).
func MarketLine(v View) string { return v.prepared().marketLine() }

// MarketStates is the start of the view's status line: each market's state
// after a dot, `●` in green for an open market, `○` with no colour and not
// dim otherwise, an unknown market's included (7.3, D127, D130, D131).
func MarketStates(v View) string {
	v = v.prepared()
	state := func(m market.Market) string {
		open, known := v.marketOpen(m)
		switch {
		case !known:
			return "○ " + string(m) + " unknown"
		case open:
			return v.styled(green, "●") + " " + string(m) + " open"
		}
		return "○ " + string(m) + " closed"
	}
	return state(market.B3) + " · " + state(market.US)
}

// Updated is the status line's `updated HH:MM`: the most recent successful
// fetch among rows and summary entries, one read from the cache included, in
// the machine's zone, as `DD/MM` when it is not from today; "" while there
// is none (7.3, D127, D130).
func Updated(v View) string {
	v = v.prepared()
	var last time.Time
	for _, in := range v.want() {
		if e := v.Snap[in]; e.Quote != nil && e.FetchedAt.After(last) {
			last = e.FetchedAt
		}
	}
	if last.IsZero() {
		return ""
	}
	return "updated " + v.quoteTime(last)
}

// NextAttempt is the status line's part during a block: when the next
// attempt is, as `next attempt HH:MM` in the machine's zone; "" when the
// source is not blocked (7.3, D38, D79).
func NextAttempt(v View) string {
	v = v.prepared()
	until, _ := market.EffectiveBlock(v.Health, v.want(), v.Snap)
	if !v.Now.Before(until) {
		return ""
	}
	zone := v.Zone
	if zone == nil {
		zone = time.Local
	}
	return "next attempt " + until.In(zone).Format("15:04")
}

// Lines are the column header and the rows under their group names, aligned
// as one table (D18, D71). The change value and percent are coloured when
// v.Colour is set. Both surfaces draw their rows with it.
func Lines(v View) []string {
	out, _ := LinesAndRows(v)
	return out
}

// LinesAndRows is Lines, with whether each line is a row: not the column
// header, a group header or a blank line. The status line's row range counts
// rows only (D127).
func LinesAndRows(v View) (out []string, isRow []bool) {
	v = v.prepared()
	// Column 6 is the range bar, which has no heading (D130).
	header := []string{"TICKER", "NAME", "LAST", "CHANGE", "", "LOW", "", "HIGH", "TIME", "TODAY"}
	rightAligned := []bool{false, false, true, true, true, true, false, true, false, false}
	// The sorted column carries a mark; none in file order (D127).
	switch v.Sort {
	case ByChange:
		header[3] += " ▼"
	case ByTicker:
		header[0] += " ▲"
	}
	if !v.Sparkline {
		header, rightAligned = header[:9], rightAligned[:9]
	}
	type line = listLine
	rows := v.listLines() // the lines under the column header, at a layout's widths
	// The layouts, widest first. As the width shrinks, the sparkline goes
	// from 20 characters to 10 (D125), the name column to 12 in one step
	// (D118, D131), then the range bar (D124), the day low and high, the
	// sparkline, the name and the change value are dropped, in that order;
	// ticker, last price,
	// percent and quote time always remain (D118). The table has no width
	// and keeps the first (7.4, D115).
	type layout struct {
		name, spark int
		drop        []int
	}
	layouts := []layout{{nameWidth, 20, nil}, {nameWidth, 10, nil}, {12, 10, nil}, {12, 10, []int{6}},
		{12, 10, []int{6, 5, 7}}, {12, 10, []int{6, 5, 7, 9}}, {12, 10, []int{6, 5, 7, 9, 1}},
		{12, 10, []int{6, 5, 7, 9, 1, 3}}}
	if !v.Sparkline {
		layouts = []layout{{nameWidth, 0, nil}, {12, 0, nil}, {12, 0, []int{6}}, {12, 0, []int{6, 5, 7}},
			{12, 0, []int{6, 5, 7, 1}}, {12, 0, []int{6, 5, 7, 1, 3}}}
	}
	var width []int
	var shown []bool
	for _, lay := range layouts {
		for i := range rows {
			if rows[i].in.Symbol != "" {
				rows[i].cells = v.row(rows[i].in, lay.name, lay.spark)
			}
		}
		width = make([]int, len(header))
		for _, l := range append([]line{{cells: header}}, rows...) {
			for i, c := range l.cells {
				if n := utf8.RuneCountInString(c); n > width[i] {
					width[i] = n
				}
			}
		}
		shown = make([]bool, len(header))
		for i := range shown {
			shown[i] = true
		}
		for _, i := range lay.drop {
			shown[i] = false
		}
		n, cols := 0, 0
		for i, w := range width {
			if shown[i] {
				n += w
				cols++
			}
		}
		if v.Margin {
			n += margin
		}
		if v.Width <= 0 || n+2*(cols-1) <= v.Width {
			break
		}
	}
	lines := append([]line{{cells: header}}, rows...)
	if !shown[3] {
		header[4] = header[3]
		if n := utf8.RuneCountInString(header[4]); n > width[4] {
			width[4] = n
		}
	}
	out = make([]string, 0, len(lines))
	isRow = make([]bool, 0, len(lines))
	row := -1 // the place of the line among the rows
	for n, l := range lines {
		isRow = append(isRow, n > 0 && l.cells != nil)
		lead := ""
		if v.Margin {
			lead = strings.Repeat(" ", margin)
		}
		if l.cells == nil {
			if l.text != "" {
				l.text = lead + l.text
			}
			out = append(out, l.text)
			continue
		}
		cursor, closed := false, false
		if n > 0 {
			row++
			cursor = v.Margin && row == v.Cursor
			closed = v.closedWhileAnotherOpen(l.in)
		}
		if cursor {
			lead = "▸ "
		}
		var b strings.Builder
		first := true
		for i, c := range l.cells {
			if !shown[i] {
				continue
			}
			pad := strings.Repeat(" ", width[i]-utf8.RuneCountInString(c))
			if !first {
				b.WriteString("  ")
			}
			first = false
			// The change value and percent (columns 3 and 4) are coloured after
			// padding, so that colour codes do not change the alignment.
			if val, ok := v.dayChange(l.in); ok && l.in.Symbol != "" {
				switch i {
				case 3, 4:
					_, pct := change(v.Snap[l.in].Quote)
					c = v.changeCell(c, val, pct)
				case 9:
					c = v.sparkCell(v.Snap[l.in].Quote, c)
				}
			}
			if n > 0 {
				c = v.dimCell(l.in, i, c, closed && !(cursor && i == 0))
			}
			if cursor && i == 0 {
				c = v.styled(bold, c) // the cursor row's ticker (D121)
			}
			if rightAligned[i] {
				b.WriteString(pad + c)
			} else {
				b.WriteString(c + pad)
			}
		}
		text := strings.TrimRight(b.String(), " ")
		if n == 0 {
			text = v.styled(dim, text) // the column header (D127)
		}
		out = append(out, lead+text)
	}
	return out, isRow
}

// Table writes the one-shot table (spec 7.4).
func Table(w io.Writer, v View) {
	v = v.prepared()
	if s := SummaryLine(v); s != "" {
		fmt.Fprintln(w, s)
		fmt.Fprintln(w)
	}
	for _, l := range Lines(v) {
		fmt.Fprintln(w, l)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, v.marketLine())
}

func (v View) row(in market.Instrument, nameMax, sparkW int) []string {
	e := v.Snap[in]
	st, old := v.state(in)
	switch st {
	case market.NotFound:
		return v.cells(in.Symbol, dash, "not found", dash, dash, dash, "", dash, dash, "")
	case market.NoData:
		return v.cells(in.Symbol, dash, dash, dash, dash, dash, "", dash, dash, "")
	}
	q := e.Quote
	br := brazilian(in)
	symbol := "US$ "
	if br {
		symbol = "R$ "
	}
	// A name longer than the column is cut to its width, the last character
	// `…`; no suffix is removed (7.3, 7.4, D127, D130).
	name := q.Name
	if r := []rune(name); len(r) > nameMax {
		name = string(r[:nameMax-1]) + "…"
	}
	val, pct := change(q)
	when := v.quoteTime(q.Time)
	if st == market.Stale {
		when += " " + age(old)
	}
	return v.cells(
		in.Symbol, name, symbol+number(q.Price, 2, br),
		signed(val, 2, br), signed(pct, 2, br)+"%",
		number(q.Low, 2, br), rangeBar(q.Price, q.Low, q.High), number(q.High, 2, br), when, Sparkline(q, sparkW),
	)
}

// nameWidth is the widest the name column gets (D130).
const nameWidth = 24

// cells is a row's cells, with the sparkline only when v has the column.
func (v View) cells(c ...string) []string {
	if !v.Sparkline {
		return c[:9]
	}
	return c
}

// closedWhileAnotherOpen reports whether the row's market is closed while
// another market is open: its row is then dim in the view; when all markets
// are closed no row is dimmed for it (D120).
func (v View) closedWhileAnotherOpen(in market.Instrument) bool {
	if in.Symbol == "" {
		return false
	}
	m := in.Hours()
	if open, known := v.marketOpen(m); open || !known {
		return false
	}
	for _, other := range []market.Market{market.B3, market.US} {
		if other == m {
			continue
		}
		if open, _ := v.marketOpen(other); open {
			return true
		}
	}
	return false
}

// margin is the cells before the column header and each line of the list
// in the view (D130).
const margin = 2

// listLine is a line of the list: a row, a group header or a blank line.
type listLine struct {
	cells []string // nil: a group header or a blank line, in text
	text  string
	in    market.Instrument
}

// listLines are the lines of the list in their order: the groups in the
// file's order, each with a blank line above its header unless it is the
// first line, its rows in the current sort; with groups off, every row of
// the file in one list (D16, D122, D127, D130).
func (v View) listLines() []listLine {
	lines := []listLine{}
	groups := v.Cfg.Groups
	if v.NoGroups {
		var all []market.Instrument
		for _, g := range groups {
			all = append(all, g.Tickers...)
		}
		groups = []config.Group{{Tickers: all}}
	}
	for _, g := range groups {
		members := v.sorted(g.Tickers)
		if g.Name != "" {
			if len(lines) > 0 {
				lines = append(lines, listLine{})
			}
			lines = append(lines, listLine{text: v.groupHeader(g.Name, members)})
		}
		for _, in := range members {
			lines = append(lines, listLine{in: in})
		}
	}
	return lines
}

// ListRows are the rows of the list in the order they are drawn, a ticker in
// two groups twice: what the cursor moves over (D121, D128).
func ListRows(v View) []market.Instrument {
	v = v.prepared()
	var out []market.Instrument
	for _, l := range v.listLines() {
		if l.in.Symbol != "" {
			out = append(out, l.in)
		}
	}
	return out
}

// rangeBar is the day's range between the low and the high: `├`, six
// positions, `┤`, with `●` at the position nearest the last price and `─`
// at the others. The positions are evenly spaced from the low to the high;
// halfway between two takes the higher; a price outside the range takes the
// nearest end; low equal to high puts `●` at the third (D119, D124, D130).
func rangeBar(price, low, high float64) string {
	const positions = 6
	at := 2
	if high > low {
		k := (price - low) / (high - low) * (positions - 1)
		at = int(math.Floor(k + 0.5 + 1e-9))
		at = max(0, min(positions-1, at))
	}
	bar := []rune(strings.Repeat("─", positions))
	bar[at] = '●'
	return "├" + string(bar) + "┤"
}

var blocks = []rune("▁▂▃▄▅▆▇█")

// Sparkline draws a quote's prices of its regular session (7.3, D104,
// D105): sampled evenly into width characters (20, or 10 on a narrower
// terminal, D125), keeping the first and the latest, fewer prices one
// character each; each price at the nearest of
// eight evenly spaced levels between the lowest and the highest drawn, a
// flat line all `▄`. "" when the series has no prices in the session.
func Sparkline(q *market.Quote, width int) string {
	pts := sparkPoints(q, width)
	if len(pts) == 0 {
		return ""
	}
	lo, hi := pts[0].V, pts[0].V
	for _, p := range pts {
		lo, hi = math.Min(lo, p.V), math.Max(hi, p.V)
	}
	out := make([]rune, len(pts))
	for i, p := range pts {
		level := 3 // a flat line
		if hi > lo {
			level = int(math.Round((p.V - lo) / (hi - lo) * float64(len(blocks)-1)))
		}
		out[i] = blocks[level]
	}
	return string(out)
}

// sparkPoints are the prices a sparkline of width characters draws, one per
// character: the regular session's, sampled evenly (D104, D125).
func sparkPoints(q *market.Quote, width int) []market.Point {
	var pts []market.Point
	s := q.Session
	for _, p := range q.Series {
		if !s.Start.IsZero() && (p.T.Before(s.Start) || (!s.End.IsZero() && p.T.After(s.End))) {
			continue // outside the regular session (S10.9)
		}
		pts = append(pts, p)
	}
	return market.Downsample(pts, width)
}

// sparkCell colours a sparkline drawn as c, character by character: green
// when its price is above the previous close, red when below, none when
// equal (D25, D117).
func (v View) sparkCell(q *market.Quote, c string) string {
	if !v.Colour || c == "" {
		return c
	}
	chars := []rune(c)
	pts := sparkPoints(q, len(chars))
	if len(pts) != len(chars) {
		return c
	}
	var b strings.Builder
	for i, r := range chars {
		switch {
		case pts[i].V > q.PrevClose:
			b.WriteString(green + string(r) + reset)
		case pts[i].V < q.PrevClose:
			b.WriteString(red + string(r) + reset)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Cause gives the one line that says why rows were not updated, or "" when
// nothing is wrong (D19, D38, D50, D71).
func Cause(v View) string {
	v = v.prepared()
	want := v.want()
	summary := map[market.Instrument]bool{}
	for _, in := range v.Cfg.Summary {
		summary[in] = true
	}
	// Rows are lines of the watchlist (D9); summary entries are counted
	// apart and named only when no row failed (D81).
	failed, failedSummary := 0, 0
	var kind string
	var next time.Time
	for _, in := range want {
		e := v.Snap[in]
		if e.Fail == nil || e.Fail.Unknown() {
			continue
		}
		if summary[in] {
			failedSummary++
		} else {
			failed++
		}
		if kind == "" {
			kind = e.Fail.Kind
		}
		if t := e.LastAttempt.Add(market.FailureWait(v.Cfg.Interval, e.Failures)); next.IsZero() || t.Before(next) {
			next = t
		}
	}
	until, blockKind := market.EffectiveBlock(v.Health, want, v.Snap)
	blocked := v.Now.Before(until)
	if blocked {
		kind, next = blockKind, until
	}
	if failed == 0 && failedSummary == 0 && !blocked {
		return ""
	}
	phrase := "source unreachable"
	switch kind {
	case "rate_limited":
		phrase = "source is rate-limiting"
	case "blocked":
		phrase = "source refused access"
	case "bad_response":
		phrase = "source answer not understood"
	}
	what := fmt.Sprintf("%d rows", failed)
	switch {
	case failed == 1:
		what = "1 row"
	case failed == 0 && failedSummary > 0:
		what = "summary"
	}
	zone := v.Zone
	if zone == nil {
		zone = time.Local
	}
	return fmt.Sprintf("%s: %s not updated · next attempt %s", phrase, what, next.In(zone).Format("15:04"))
}

// The JSON document of spec 7.5 (D43).
type document struct {
	SchemaVersion int        `json:"schema_version"`
	State         string     `json:"state"`
	GeneratedAt   time.Time  `json:"generated_at"`
	Error         *string    `json:"error"`
	Summary       []jsonItem `json:"summary"`
	Groups        []jsonGrp  `json:"groups"`
}

type jsonGrp struct {
	Name *string   `json:"name"`
	Rows []jsonRow `json:"rows"`
}

type jsonItem struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	Value         *float64   `json:"value"`
	Change        *float64   `json:"change"`
	ChangePercent *float64   `json:"change_percent"`
	QuoteTime     *time.Time `json:"quote_time"`
	MarketState   *string    `json:"market_state"`
	Status        string     `json:"status"`
	FetchedAt     *time.Time `json:"fetched_at"`
}

type jsonRow struct {
	Ticker        string     `json:"ticker"`
	Market        string     `json:"market"`
	Name          *string    `json:"name"`
	Currency      string     `json:"currency"`
	Price         *float64   `json:"price"`
	Change        *float64   `json:"change"`
	ChangePercent *float64   `json:"change_percent"`
	DayLow        *float64   `json:"day_low"`
	DayHigh       *float64   `json:"day_high"`
	QuoteTime     *time.Time `json:"quote_time"`
	MarketState   *string    `json:"market_state"`
	Status        string     `json:"status"`
	FetchedAt     *time.Time `json:"fetched_at"`
}

func (v View) marketState(in market.Instrument) *string {
	open, known := v.marketOpen(in.Hours())
	if !known {
		return nil
	}
	s := "closed"
	if open {
		s = "open"
	}
	return &s
}

// JSON writes the one-shot JSON document. Numbers are neither rounded nor
// formatted (D66).
func JSON(w io.Writer, v View) error {
	v = v.prepared()
	doc := document{SchemaVersion: 1, GeneratedAt: v.Now.UTC(), Summary: []jsonItem{}, Groups: []jsonGrp{}}
	fresh, withQuote, failed, total := 0, 0, 0, 0
	count := func(in market.Instrument) market.State {
		st, _ := v.state(in)
		e := v.Snap[in]
		total++
		if st == market.Fresh {
			fresh++
		}
		if e.Quote != nil {
			withQuote++
		}
		if e.Fail != nil && !e.Fail.Unknown() {
			failed++
		}
		return st
	}
	for _, in := range v.Cfg.Summary {
		st := count(in)
		item := jsonItem{ID: in.Symbol, Name: names[in.Symbol], Status: string(st), MarketState: v.marketState(in)}
		if e := v.Snap[in]; e.Quote != nil && st != market.NotFound {
			val, pct := change(e.Quote)
			price, qt, ft := e.Quote.Price, e.Quote.Time.UTC(), e.FetchedAt.UTC()
			item.Value, item.Change, item.ChangePercent, item.QuoteTime, item.FetchedAt = &price, &val, &pct, &qt, &ft
		}
		doc.Summary = append(doc.Summary, item)
	}
	for _, g := range v.Cfg.Groups {
		grp := jsonGrp{Rows: []jsonRow{}}
		if g.Name != "" {
			name := g.Name
			grp.Name = &name
		}
		for _, in := range g.Tickers {
			st := count(in)
			currency := "USD"
			if in.Market == market.B3 {
				currency = "BRL"
			}
			row := jsonRow{Ticker: in.Symbol, Market: string(in.Market), Currency: currency, Status: string(st), MarketState: v.marketState(in)}
			if e := v.Snap[in]; e.Quote != nil && st != market.NotFound {
				q := e.Quote
				val, pct := change(q)
				name, price, low, high, qt, ft := q.Name, q.Price, q.Low, q.High, q.Time.UTC(), e.FetchedAt.UTC()
				row.Name, row.Price, row.Change, row.ChangePercent = &name, &price, &val, &pct
				row.DayLow, row.DayHigh, row.QuoteTime, row.FetchedAt = &low, &high, &qt, &ft
			}
			grp.Rows = append(grp.Rows, row)
		}
		doc.Groups = append(doc.Groups, grp)
	}
	// The state of the whole document (D44).
	switch {
	case total > 0 && fresh == total:
		doc.State = "ok"
	case withQuote == 0 && failed > 0:
		doc.State = "error"
		reason := Cause(v)
		doc.Error = &reason
	case fresh == 0 && withQuote > 0:
		doc.State = "stale"
	default:
		doc.State = "partial"
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(doc)
}

// ErrorDocument writes the document for a usage or config error (D44, D45).
func ErrorDocument(w io.Writer, now time.Time, reason string) {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	_ = enc.Encode(document{SchemaVersion: 1, State: "error", GeneratedAt: now.UTC(), Error: &reason, Summary: []jsonItem{}, Groups: []jsonGrp{}})
}
