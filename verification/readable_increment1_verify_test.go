//go:build verification && linux

// Slice 6 (readable list), increment 1: group headers and names, through the
// real build. The criteria S4.1, S4.5 to S4.8, S13.8, S13.25, S13.27, S13.29,
// S1.16, S1.33, S16.16, S16.17 and S16.29, on the view (a pseudo-terminal read
// through the terminal emulator, with each cell's colour and attributes) and on
// `print` (through a pipe, and on a pseudo-terminal). Written from docs/spec.md
// (6, 7, the criteria) and this folder only. See README.md.
//
// Where several criteria observe one run, each is a subtest named after it
// (crit, from surface_verify_test.go).
package verification

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/charmbracelet/x/vt"
)

// The emulator's cell attributes (ultraviolet's Attr bits, read as numbers so
// that no module is added to go.mod).
const (
	attrBold    = 1 << 0
	attrFaint   = 1 << 1
	attrReverse = 1 << 5
)

// ascreen is a screen with every cell's attributes.
type ascreen struct {
	screen
	attrs [][]uint8
}

// snapAttrs takes the screen and the cells' attributes at the same moment.
func (v *view) snapAttrs() ascreen {
	v.mu.Lock()
	defer v.mu.Unlock()
	return attrsOf(v.emu, v.snapLocked())
}

func attrsOf(emu *vt.Emulator, s screen) ascreen {
	w, h := emu.Width(), emu.Height()
	a := make([][]uint8, h)
	for y := 0; y < h; y++ {
		a[y] = make([]uint8, w)
		for x := 0; x < w; x++ {
			if c := emu.CellAt(x, y); c != nil {
				a[y][x] = c.Style.Attrs
			}
		}
	}
	return ascreen{s, a}
}

// span returns the cell columns of the first occurrence of tok in line y at
// or after byte offset from (nil when absent).
func (s ascreen) span(y, from int, tok string) []int {
	if y < 0 || y >= len(s.lines) || from > len(s.lines[y]) {
		return nil
	}
	i := strings.Index(s.lines[y][from:], tok)
	if i < 0 {
		return nil
	}
	i += from
	seen := map[int]bool{}
	var xs []int
	for b := i; b < i+len(tok); b++ {
		if x := s.xs[y][b]; !seen[x] {
			seen[x] = true
			xs = append(xs, x)
		}
	}
	return xs
}

func fmtAttrs(a uint8) string {
	var p []string
	if a&attrBold != 0 {
		p = append(p, "bold")
	}
	if a&attrFaint != 0 {
		p = append(p, "dim")
	}
	if a&attrReverse != 0 {
		p = append(p, "reverse")
	}
	if rest := a &^ (attrBold | attrFaint | attrReverse); rest != 0 {
		p = append(p, fmt.Sprintf("other(%#x)", rest))
	}
	if len(p) == 0 {
		return "plain"
	}
	return strings.Join(p, "+")
}

// cellsAt describes cells: content, foreground, background and attributes.
func (s ascreen) cellsAt(y int, xs []int) string {
	var p []string
	for _, x := range xs {
		c := s.cells[y][x]
		bg := ""
		if c.bg != nil {
			bg = " bg=" + fmtColor(c.bg)
		}
		p = append(p, fmt.Sprintf("%q fg=%s%s %s", c.content, fmtColor(c.fg), bg, fmtAttrs(s.attrs[y][x])))
	}
	return strings.Join(p, ", ")
}

// lineCells describes every cell of a line's text.
func (s ascreen) lineCells(y int) string {
	var xs []int
	seen := map[int]bool{}
	for _, x := range s.xs[y] {
		if !seen[x] {
			seen[x] = true
			xs = append(xs, x)
		}
	}
	return s.cellsAt(y, xs)
}

// ---------------------------------------------------------------------------
// Reading group headers and rows.
// ---------------------------------------------------------------------------

// The group header of 7.3: `Tech (14) · 9▲ 5▼`.
var groupHdrRE = regexp.MustCompile(`^(.+) \((\d+)\) · (\d+)▲ (\d+)▼$`)

type ghdr struct {
	text            string
	name            string
	n, up, down     int
	ok              bool // the text has the header's shape
	nameAt, countAt int  // byte offsets in the line: the name, the " (n)" after it
}

func parseHdr(text string) ghdr {
	h := ghdr{text: text}
	m := groupHdrRE.FindStringSubmatch(text)
	if m == nil {
		return h
	}
	h.ok, h.name = true, m[1]
	h.n, _ = strconv.Atoi(m[2])
	h.up, _ = strconv.Atoi(m[3])
	h.down, _ = strconv.Atoi(m[4])
	return h
}

// unmark removes the margin and a cursor mark from a list line.
func unmark(l string) string {
	t := strings.TrimLeft(l, " ")
	t = strings.TrimPrefix(t, "▸")
	return strings.TrimLeft(t, " ")
}

// groupLine returns the index of the first line that is the header of the
// group: its text (margin removed) is the name alone or starts with the name
// and " (".
func groupLine(ls []string, name string) int {
	for i, l := range ls {
		t := strings.TrimSpace(l)
		if t == name || strings.HasPrefix(t, name+" (") {
			return i
		}
	}
	return -1
}

// tickerLine returns the index of the first line whose first word (margin and
// cursor mark removed) is the ticker.
func tickerLine(ls []string, tk string) int {
	for i, l := range ls {
		if f := strings.Fields(unmark(l)); len(f) > 0 && f[0] == tk {
			return i
		}
	}
	return -1
}

// colHeaderLine returns the index of the column header (first word TICKER).
func colHeaderLine(ls []string) int {
	for i, l := range ls {
		if f := strings.Fields(l); len(f) > 0 && f[0] == "TICKER" {
			return i
		}
	}
	return -1
}

// nameOf is the text between the ticker and the price in a row line.
func nameOf(l, tk string) (string, bool) {
	p, ok := parseRow(unmark(l), tk)
	return p.name, ok
}

// listReady: every ticker in want has a line holding its text, and every
// group a header line.
func listReady(want map[string]string, groups []string) func(s screen) bool {
	return func(s screen) bool {
		for tk, w := range want {
			i := tickerLine(s.lines, tk)
			if i < 0 || !strings.Contains(s.lines[i], w) {
				return false
			}
		}
		for _, g := range groups {
			if groupLine(s.lines, g) < 0 {
				return false
			}
		}
		return true
	}
}

// ---------------------------------------------------------------------------
// The configs.
// ---------------------------------------------------------------------------

// A name of 30 characters, and what S1.16 wants of it: 23 characters and `…`.
const (
	longName  = "Companhia Exemplo de Testes SA"
	longShown = "Companhia Exemplo de Te…"
)

// Groups first: "Tech" (14 rows: 9 up, 5 down) and "Mix" (PETR4 up, VALE3 a
// change of exactly zero, XXXX9 not found). File order Tech, Mix is not the
// alphabetical order.
var (
	techUp   = []string{"GOOG", "AMZN", "NVDA", "META", "TSLA", "NFLX", "ORCL", "INTC", "KO"}
	techDown = []string{"PEP", "JPM", "BBDC4", "ABEV3", "WEGE3"}
	techAll  = append(append([]string(nil), techUp...), techDown...)
	mixAll   = []string{"PETR4", "VALE3", "XXXX9"}
)

func groupsFirstConfig() string {
	return cfgSpec{groups: []groupSpec{{"Tech", techAll}, {"Mix", mixAll}}}.String()
}

// techQuotes sets every Tech row to the price 100.00 and a previous close of
// 99.00 (up, +1.01%) or 101.00 (down, -0.99%).
func techQuotes() map[string]override {
	q := map[string]override{}
	for _, tk := range techUp {
		q[symOf(tk)] = override{Price: fp(100), PrevClose: fp(99), Low: fp(98), High: fp(101)}
	}
	for _, tk := range techDown {
		q[symOf(tk)] = override{Price: fp(100), PrevClose: fp(101), Low: fp(99), High: fp(102)}
	}
	return q
}

func groupsFirstSource(e *env) {
	e.setSource(state{Quotes: techQuotes(), SymbolStatus: map[string]int{"XXXX9.SA": 404}},
		"Tech: 9 up, 5 down at 100.00; XXXX9 answered 404")
}

func groupsFirstReady() func(s screen) bool {
	want := map[string]string{"XXXX9": "not found"}
	for _, tk := range append(append([]string(nil), techAll...), "PETR4", "VALE3") {
		want[tk] = "$ "
	}
	return listReady(want, []string{"Tech", "Mix"})
}

// Rows first: PETR4 and AAPL outside groups, then "Brasil" (VALE3 zero, ITUB4
// down, LONG3 with a name of 30 characters, up) and "US" (MSFT up).
var (
	topFirstTickers = []string{"PETR4", "AAPL", "VALE3", "ITUB4", "LONG3", "MSFT"}
)

func topFirstConfig() string {
	return cfgSpec{top: []string{"PETR4", "AAPL"},
		groups: []groupSpec{{"Brasil", []string{"VALE3", "ITUB4", "LONG3"}}, {"US", []string{"MSFT"}}}}.String()
}

func topFirstSource(e *env) {
	e.setSource(state{Quotes: map[string]override{"LONG3.SA": {Name: sp(longName)}}},
		"LONG3 named "+strconv.Quote(longName)+" (30 characters)")
}

// ---------------------------------------------------------------------------
// `print` on a pseudo-terminal.
// ---------------------------------------------------------------------------

// ttyPrint runs the binary with stdin and stdout on a pseudo-terminal of
// cols x rows (stderr to a pipe), feeds what the terminal received into an
// emulator of the same size, and returns the raw output and the emulated
// screen with its attributes.
func (e *env) ttyPrint(cols, rows int, extra []string, args ...string) (result, string, ascreen) {
	e.t.Helper()
	p, err := openPTY(cols, rows)
	if err != nil {
		e.t.Fatalf("pseudo-terminal: %v", err)
	}
	defer p.close()
	emu := vt.NewEmulator(cols, rows)
	defer emu.Close()
	go func() {
		buf := make([]byte, 4096)
		for {
			if _, err := emu.Read(buf); err != nil {
				return
			}
		}
	}()
	var mu sync.Mutex
	var raw bytes.Buffer
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := p.master.Read(buf)
			if n > 0 {
				mu.Lock()
				raw.Write(buf[:n])
				mu.Unlock()
			}
			if err != nil {
				return
			}
		}
	}()
	cmd := exec.Command(binPath, args...)
	cmd.Env = append(append(e.environ(), "TERM=xterm-256color"), extra...)
	cmd.Dir = e.root
	var se bytes.Buffer
	cmd.Stdin, cmd.Stdout, cmd.Stderr = p.slave, p.slave, &se
	cmd.SysProcAttr = ttyAttr()
	before := len(e.src.requests())
	sum := fileSum(e.cfgPath)
	start := time.Now()
	r := result{}
	done := make(chan error, 1)
	if err := cmd.Start(); err != nil {
		e.t.Fatalf("start: %v", err)
	}
	go func() { done <- cmd.Wait() }()
	var werr error
	select {
	case werr = <-done:
	case <-time.After(20 * time.Second):
		cmd.Process.Kill()
		werr = <-done
		e.failf("print on a terminal did not exit within 20 s; killed")
	}
	r.dur = time.Since(start)
	var ee *exec.ExitError
	switch {
	case werr == nil:
	case errors.As(werr, &ee):
		r.exit = ee.ExitCode()
	default:
		r.exit = -999
	}
	// Let the last bytes arrive: until the master has been quiet for 150 ms.
	last, since := -1, time.Now()
	for t := time.Now().Add(2 * time.Second); time.Now().Before(t); time.Sleep(20 * time.Millisecond) {
		mu.Lock()
		n := raw.Len()
		mu.Unlock()
		if n != last {
			last, since = n, time.Now()
		} else if time.Since(since) > 150*time.Millisecond {
			break
		}
	}
	mu.Lock()
	out := raw.String()
	mu.Unlock()
	emu.Write([]byte(out))
	s := attrsOf(emu, snapEmu(emu))
	r.stdout = strings.ReplaceAll(escRE.ReplaceAllString(out, ""), "\r", "")
	r.stderr = se.String()
	if all := e.src.requests(); len(all) >= before {
		r.reqs = all[before:]
	}
	e.logf("\n$ brl-stocks %s   (stdin and stdout on a pseudo-terminal %s, %dx%d; stderr a pipe)\nENV        %s TERM=xterm-256color %s\nEXIT       %d   (wall time %s)\nRAW OUTPUT (%d bytes, quoted)\n%s\nSCREEN OF THE EMULATOR\n%s\nSTDERR\n%s\nREQUESTS RECEIVED BY THE STAND-IN DURING THIS RUN: %d   per symbol: %s\n",
		strings.Join(args, " "), p.name, cols, rows, strings.Join(e.environ()[1:], " "), strings.Join(extra, " "),
		r.exit, r.dur.Round(time.Millisecond), len(out), indent(quoteLines(out)), framed(s.screen), indent(r.stderr),
		len(r.reqs), fmtCounts(bySymbol(r.reqs)))
	if fileSum(e.cfgPath) != sum {
		e.failf("QR7: the config file changed during the run")
	}
	return r, out, s
}

// snapEmu reads an emulator that no view owns.
func snapEmu(emu *vt.Emulator) screen {
	v := &view{emu: emu}
	return v.snapLocked()
}

func quoteLines(raw string) string {
	var b strings.Builder
	for _, l := range strings.Split(strings.TrimRight(raw, "\r\n"), "\n") {
		b.WriteString(strconv.Quote(strings.TrimRight(l, "\r")))
		b.WriteString("\n")
	}
	return b.String()
}

// sgrColours returns the SGR sequences of a string that set a colour.
func sgrColours(raw string) []string {
	var got []string
	for _, m := range sgrRE.FindAllStringSubmatch(raw, -1) {
		for _, p := range strings.FieldsFunc(m[1], func(r rune) bool { return r == ';' || r == ':' }) {
			n, _ := strconv.Atoi(p)
			if (n >= 30 && n <= 38) || (n >= 40 && n <= 48) || (n >= 90 && n <= 97) || (n >= 100 && n <= 107) {
				got = append(got, strconv.Quote(m[0]))
				break
			}
		}
	}
	return got
}

// ---------------------------------------------------------------------------
// Shared assertions on the text of a list (view or table).
// ---------------------------------------------------------------------------

// wantHeader asserts that a group's header line reads exactly want.
func wantHeader(c *ck, ls []string, name, want string) int {
	c.t.Helper()
	i := groupLine(ls, name)
	if i < 0 {
		c.failf("no header line for the group %q", name)
		return -1
	}
	got := strings.TrimSpace(ls[i])
	c.notef("header of %q: %q", name, got)
	if got != want {
		c.failf("header of %q: want %q, got %q", name, want, got)
	}
	return i
}

// wantBlankAbove asserts a blank line right above a group's header.
func wantBlankAbove(c *ck, ls []string, name string) {
	c.t.Helper()
	i := groupLine(ls, name)
	switch {
	case i < 0:
		c.failf("no header line for the group %q", name)
	case i == 0 || strings.TrimSpace(ls[i-1]) != "":
		prev := "(none)"
		if i > 0 {
			prev = strconv.Quote(ls[i-1])
		}
		c.failf("the line above the header of %q is not blank: %s", name, prev)
	default:
		c.notef("line %d blank, header of %q at line %d", i-1, name, i)
	}
}

// wantHeaderAbove asserts that each group's header is on a line of its own,
// starts with the name, and stands above its rows, below the previous group's
// rows, in file order.
func wantHeaderAbove(c *ck, ls []string, groups []groupSpec) {
	c.t.Helper()
	prevEnd := -1
	for _, g := range groups {
		h := groupLine(ls, g.name)
		if h < 0 {
			c.failf("no line starts with the group name %q", g.name)
			continue
		}
		if t := strings.TrimSpace(ls[h]); !strings.HasPrefix(t, g.name) {
			c.failf("header line %q does not start with %q", t, g.name)
		}
		if f := strings.Fields(unmark(ls[h])); len(f) > 0 {
			for _, tk := range topFirstTickers {
				if f[0] == tk {
					c.failf("the header of %q shares its line with row %s", g.name, tk)
				}
			}
		}
		if h <= prevEnd {
			c.failf("the header of %q (line %d) is not below the rows of the previous group (last at line %d)", g.name, h, prevEnd)
		}
		for _, tk := range g.tickers {
			i := tickerLine(ls, tk)
			if i <= h {
				c.failf("row %s (group %q) at line %d is not below its header (line %d)", tk, g.name, i, h)
			}
			if i > prevEnd {
				prevEnd = i
			}
		}
		c.notef("header %q at line %d: %q", g.name, h, strings.TrimSpace(ls[h]))
	}
}

// ---------------------------------------------------------------------------
// The view, groups first.
// ---------------------------------------------------------------------------

// S4.5 [view, print] Given a group "Tech" of 14 rows, of which 9 show a
// positive day change and 5 a negative one, when the view is drawn, then its
// header reads `Tech (14) · 9▲ 5▼`. (D115, D127)
// S4.6 [view, print] Given a group whose header is not the first line under
// the column header, when the view is drawn, then a blank line stands above
// its header. (D115, D127)
// S4.7 [view, print] Given a config whose first tickers are in a group, when
// the view is drawn, then that group's header follows the column header with
// no blank line between. (D115, D127)
// S4.8 [view, print] Given a group "Mix" of one row up, one row whose change
// shows as zero and one not-found row, when the view is drawn, then its header
// reads `Mix (3) · 1▲ 0▼`. (D127, D130)
// S16.16 [view] Given a config with a group, when the view is drawn on a
// terminal, then the group's name in its header is bold. (D127, D136)
// S16.17 [view] Given a group with 9 rows up and 5 down, when the view is drawn
// on a terminal, then `9▲` is green and `5▼` is red. (D127, D130)
// S16.29 [view] Given a config with a group, when the view is drawn on a
// terminal, then the number of rows and the digest in its header are not
// bold. (D136)
func TestVerifyReadable_View_GroupsFirst(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "S4.5, S4.6, S4.7, S4.8, S16.16, S16.17, S16.29 (view)", groupsFirstConfig())
	groupsFirstSource(e)
	v := e.openView(nil)
	v.waitStable("every row and both headers", 15*time.Second, 400*time.Millisecond, groupsFirstReady())
	s := v.snapAttrs()
	v.logScreen("SCREEN BEFORE QUITTING", s.screen, nil)
	for _, g := range []string{"Tech", "Mix"} {
		if y := groupLine(s.lines, g); y >= 0 {
			e.logf("CELLS      header %q (line %d): %s\n", g, y, s.lineCells(y))
		}
	}
	r := v.quit([]byte("q"), "q")
	e.wantExit(result{exit: r.exit}, 0)
	ls := s.lines

	crit(e, "S4.5", "header of Tech reads `Tech (14) · 9▲ 5▼`", func(c *ck) {
		wantHeader(c, ls, "Tech", "Tech (14) · 9▲ 5▼")
	})
	crit(e, "S4.6", "a blank line above a header that is not the first line under the column header (Mix)", func(c *ck) {
		wantBlankAbove(c, ls, "Mix")
	})
	crit(e, "S4.7", "the first group's header follows the column header with no blank line", func(c *ck) {
		ch, h := colHeaderLine(ls), groupLine(ls, "Tech")
		if ch < 0 || h < 0 {
			c.failf("column header at %d, Tech header at %d", ch, h)
			return
		}
		if h != ch+1 {
			c.failf("Tech header at line %d, column header at line %d: want the header right below it; between: %q", h, ch, ls[ch+1:h])
		}
	})
	crit(e, "S4.8", "header of Mix reads `Mix (3) · 1▲ 0▼`", func(c *ck) {
		for _, tk := range mixAll {
			if i := tickerLine(ls, tk); i >= 0 {
				c.notef("row: %q", ls[i])
			}
		}
		wantHeader(c, ls, "Mix", "Mix (3) · 1▲ 0▼")
	})
	crit(e, "S16.16", "the group's name in its header is bold", func(c *ck) {
		for _, g := range []string{"Tech", "Mix"} {
			y := groupLine(ls, g)
			xs := s.span(y, 0, g)
			if len(xs) != len(g) {
				c.failf("the name %q not found in its header line", g)
				continue
			}
			c.notef("%s: %s", g, s.cellsAt(y, xs))
			for _, x := range xs {
				if s.attrs[y][x]&attrBold == 0 {
					c.failf("%s: cell %q of the name is not bold (%s)", g, s.cells[y][x].content, fmtAttrs(s.attrs[y][x]))
				}
			}
		}
	})
	crit(e, "S16.29", "the number of rows and the digest in the header are not bold", func(c *ck) {
		for _, g := range []string{"Tech", "Mix"} {
			y := groupLine(ls, g)
			if y < 0 {
				c.failf("no header for %q", g)
				continue
			}
			from := strings.Index(ls[y], g) + len(g)
			rest := strings.TrimSpace(ls[y][from:])
			xs := s.span(y, from, rest)
			if len(xs) == 0 {
				c.failf("%s: no count or digest after the name", g)
				continue
			}
			c.notef("%s %q: %s", g, rest, s.cellsAt(y, xs))
			for _, x := range xs {
				if s.attrs[y][x]&attrBold != 0 {
					c.failf("%s: cell %q of %q is bold", g, s.cells[y][x].content, rest)
				}
			}
		}
	})
	crit(e, "S16.17", "`9▲` is green and `5▼` is red", func(c *ck) {
		y := groupLine(ls, "Tech")
		if y < 0 {
			c.failf("no Tech header")
			return
		}
		from := strings.Index(ls[y], "·")
		up, down := s.span(y, from, "9▲"), s.span(y, from, "5▼")
		if len(up) != 2 || len(down) != 2 {
			c.failf("`9▲` or `5▼` not found in %q", ls[y])
			return
		}
		c.notef("9▲: %s", s.cellsAt(y, up))
		c.notef("5▼: %s", s.cellsAt(y, down))
		for _, x := range up {
			if i, ok := paletteIndex(s.cells[y][x].fg); !ok || (i != 2 && i != 10) {
				c.failf("cell %q of `9▲` is %s, want the palette's green", s.cells[y][x].content, fmtColor(s.cells[y][x].fg))
			}
		}
		for _, x := range down {
			if i, ok := paletteIndex(s.cells[y][x].fg); !ok || (i != 1 && i != 9) {
				c.failf("cell %q of `5▼` is %s, want the palette's red", s.cells[y][x].content, fmtColor(s.cells[y][x].fg))
			}
		}
	})
}

// ---------------------------------------------------------------------------
// The view, rows outside groups first.
// ---------------------------------------------------------------------------

// S4.1 [view, print] Given a config with the groups "Brasil" and "US" in that
// order, when the view is drawn, then each name starts a header line above its
// rows, in that order. (D16, D50)
// S4.6 (above), here for Brasil, below the rows outside groups, and US.
// S1.16 [view, print] Given a row whose name has 30 characters, when the row is
// drawn at full width, then the name shown has 24 characters and the last of
// them is `…`. (D127, D130)
// S1.33 [view, print] Given a row whose name is `Apple Inc.`, when the row is
// drawn at full width, then the name reads `Apple Inc.`. (D127)
// S16.16 and S16.29 (above), here for Brasil and US.
// "Full width": 120 columns.
func TestVerifyReadable_View_RowsFirst(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "S4.1, S4.6, S1.16, S1.33, S16.16, S16.29 (view)", topFirstConfig())
	topFirstSource(e)
	v := e.openView(nil)
	want := map[string]string{}
	for _, tk := range topFirstTickers {
		want[tk] = "$ "
	}
	v.waitStable("every row and both headers", 15*time.Second, 400*time.Millisecond, listReady(want, []string{"Brasil", "US"}))
	s := v.snapAttrs()
	v.logScreen("SCREEN BEFORE QUITTING", s.screen, nil)
	r := v.quit([]byte("q"), "q")
	e.wantExit(result{exit: r.exit}, 0)
	ls := s.lines
	groups := []groupSpec{{"Brasil", []string{"VALE3", "ITUB4", "LONG3"}}, {"US", []string{"MSFT"}}}

	crit(e, "S4.1", "Brasil then US, each name starting a header line above its rows", func(c *ck) {
		wantHeaderAbove(c, ls, groups)
	})
	crit(e, "S4.6", "a blank line above the headers of Brasil and US", func(c *ck) {
		wantBlankAbove(c, ls, "Brasil")
		wantBlankAbove(c, ls, "US")
	})
	crit(e, "S1.16", "a name of 30 characters shows as 24, the last `…`", func(c *ck) {
		i := tickerLine(ls, "LONG3")
		if i < 0 {
			c.failf("no row LONG3")
			return
		}
		n, ok := nameOf(ls[i], "LONG3")
		c.notef("row %q; name %q (%d characters)", ls[i], n, runeLen(n))
		if !ok || n != longShown {
			c.failf("name: want %q (24 characters, last `…`), got %q (%d)", longShown, n, runeLen(n))
		}
	})
	crit(e, "S1.33", "the name `Apple Inc.` reads `Apple Inc.`", func(c *ck) {
		i := tickerLine(ls, "AAPL")
		if i < 0 {
			c.failf("no row AAPL")
			return
		}
		n, ok := nameOf(ls[i], "AAPL")
		c.notef("row %q; name %q", ls[i], n)
		if !ok || n != "Apple Inc." {
			c.failf("name: want %q, got %q", "Apple Inc.", n)
		}
	})
	crit(e, "S16.16", "the names Brasil and US are bold in their headers", func(c *ck) {
		for _, g := range []string{"Brasil", "US"} {
			y := groupLine(ls, g)
			xs := s.span(y, 0, g)
			if len(xs) != len(g) {
				c.failf("the name %q not found in its header line", g)
				continue
			}
			c.notef("%s: %s", g, s.cellsAt(y, xs))
			for _, x := range xs {
				if s.attrs[y][x]&attrBold == 0 {
					c.failf("%s: cell %q is not bold", g, s.cells[y][x].content)
				}
			}
		}
	})
	crit(e, "S16.29", "the count and digest of Brasil and US are not bold", func(c *ck) {
		for _, g := range []string{"Brasil", "US"} {
			y := groupLine(ls, g)
			if y < 0 {
				c.failf("no header for %q", g)
				continue
			}
			from := strings.Index(ls[y], g) + len(g)
			rest := strings.TrimSpace(ls[y][from:])
			xs := s.span(y, from, rest)
			c.notef("%s %q: %s", g, rest, s.cellsAt(y, xs))
			if len(xs) == 0 {
				c.failf("%s: nothing after the name", g)
			}
			for _, x := range xs {
				if s.attrs[y][x]&attrBold != 0 {
					c.failf("%s: cell %q of %q is bold", g, s.cells[y][x].content, rest)
				}
			}
		}
	})
}

// ---------------------------------------------------------------------------
// `print`, through a pipe and on a terminal.
// ---------------------------------------------------------------------------

// S4.5, S4.6, S4.7, S4.8 on `print` (as section 8's reading table says), and:
// S13.27 [print] Given a group "Tech" of 14 rows, 9 up and 5 down, when
// `brl-stocks print` is run, then a line of the output reads
// `Tech (14) · 9▲ 5▼`. (D115, D127)
// S13.8 [print] Given a config with groups, when `brl-stocks print` is run,
// then each group's header is on a line of its own above its rows and starts
// with the group's name. (D16, D50, D127)
// S13.29 [print] Given a terminal and a config with groups, when `brl-stocks
// print` is run, then no group header line has colour. (D115)
func TestVerifyReadable_Print_GroupsFirst(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "S4.5, S4.6, S4.7, S4.8, S13.8, S13.27, S13.29 (print)", groupsFirstConfig())
	groupsFirstSource(e)
	r := e.run("print")
	e.wantExit(r, 0)
	ls := lines(r.stdout)
	rt, raw, ts := e.ttyPrint(120, 60, nil, "print")
	e.wantExit(rt, 0)

	crit(e, "S4.5", "header of Tech reads `Tech (14) · 9▲ 5▼` (pipe)", func(c *ck) {
		wantHeader(c, ls, "Tech", "Tech (14) · 9▲ 5▼")
	})
	crit(e, "S13.27", "a line of the output reads `Tech (14) · 9▲ 5▼` (pipe and terminal)", func(c *ck) {
		for what, out := range map[string]string{"pipe": r.stdout, "terminal": rt.stdout} {
			found := false
			for _, l := range lines(out) {
				if l == "Tech (14) · 9▲ 5▼" {
					found = true
				}
			}
			if !found {
				c.failf("%s: no line reads exactly `Tech (14) · 9▲ 5▼`; header line: %q", what, lineAt(lines(out), groupLine(lines(out), "Tech")))
			}
		}
	})
	crit(e, "S4.6", "a blank line above the Mix header (pipe)", func(c *ck) {
		wantBlankAbove(c, ls, "Mix")
	})
	crit(e, "S4.7", "the Tech header right below the column header (pipe)", func(c *ck) {
		ch, h := colHeaderLine(ls), groupLine(ls, "Tech")
		if ch < 0 || h != ch+1 {
			c.failf("column header at line %d, Tech header at %d; want the header right below it", ch, h)
		}
	})
	crit(e, "S4.8", "header of Mix reads `Mix (3) · 1▲ 0▼` (pipe)", func(c *ck) {
		wantHeader(c, ls, "Mix", "Mix (3) · 1▲ 0▼")
	})
	crit(e, "S13.8", "each header on a line of its own, above its rows, starting with the name (pipe)", func(c *ck) {
		wantHeaderAbove(c, ls, []groupSpec{{"Tech", techAll}, {"Mix", mixAll}})
	})
	crit(e, "S13.29", "on a terminal, no group header line has colour", func(c *ck) {
		rawLines := strings.Split(raw, "\n")
		checked := 0
		for _, g := range []string{"Tech", "Mix"} {
			// The raw line (escape sequences kept) and the emulated cells.
			for _, rl := range rawLines {
				if t := strings.TrimSpace(strings.ReplaceAll(escRE.ReplaceAllString(rl, ""), "\r", "")); strings.HasPrefix(t, g+" (") {
					c.notef("raw header line %q", rl)
					if col := sgrColours(rl); len(col) > 0 {
						c.failf("header of %q carries colour codes %v", g, col)
					}
				}
			}
			y := groupLine(ts.lines, g)
			if y < 0 {
				c.failf("no header for %q on the terminal", g)
				continue
			}
			checked++
			c.notef("cells of %q: %s", g, ts.lineCells(y))
			for _, x := range ts.span(y, 0, strings.TrimSpace(ts.lines[y])) {
				if ts.cells[y][x].fg != nil || ts.cells[y][x].bg != nil {
					c.failf("header of %q: cell %q has colour fg=%s bg=%s", g, ts.cells[y][x].content, fmtColor(ts.cells[y][x].fg), fmtColor(ts.cells[y][x].bg))
				}
			}
		}
		// Control: on the same terminal the day change has colour, so the
		// check could see colour if a header had it.
		y := tickerLine(ts.lines, "PETR4")
		if y < 0 {
			c.failf("control: no PETR4 row on the terminal")
			return
		}
		xs := ts.span(y, 0, "+0,81%")
		c.notef("control, PETR4 percent on the terminal: %s", ts.cellsAt(y, xs))
		if len(xs) == 0 || ts.cells[y][xs[0]].fg == nil {
			c.failf("control: PETR4's percent has no colour on the terminal, so this run cannot show colour")
		}
	})
}

func lineAt(ls []string, i int) string {
	if i < 0 || i >= len(ls) {
		return "(none)"
	}
	return ls[i]
}

// S4.1, S4.6, S1.16, S1.33 on `print`, and:
// S13.8 (above).
// S13.25 [print] Given a row whose name has 30 characters, when `brl-stocks
// print` is run, then the name shown has 24 characters and the last of them is
// `…`. (D115, D130)
// S13.29 (above), here with rows outside groups first.
func TestVerifyReadable_Print_RowsFirst(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "S4.1, S4.6, S1.16, S1.33, S13.8, S13.25, S13.29 (print)", topFirstConfig())
	topFirstSource(e)
	r := e.run("print")
	e.wantExit(r, 0)
	ls := lines(r.stdout)
	rt, raw, ts := e.ttyPrint(120, 40, nil, "print")
	e.wantExit(rt, 0)
	groups := []groupSpec{{"Brasil", []string{"VALE3", "ITUB4", "LONG3"}}, {"US", []string{"MSFT"}}}

	crit(e, "S4.1", "Brasil then US, each name starting a header line above its rows (pipe)", func(c *ck) {
		wantHeaderAbove(c, ls, groups)
	})
	crit(e, "S13.8", "each header on a line of its own above its rows, starting with the name (pipe and terminal)", func(c *ck) {
		wantHeaderAbove(c, ls, groups)
		wantHeaderAbove(c, lines(rt.stdout), groups)
	})
	crit(e, "S4.6", "a blank line above the headers of Brasil and US (pipe)", func(c *ck) {
		wantBlankAbove(c, ls, "Brasil")
		wantBlankAbove(c, ls, "US")
	})
	for _, id := range []string{"S1.16", "S13.25"} {
		crit(e, id, "a name of 30 characters shows as 24, the last `…` (pipe and terminal)", func(c *ck) {
			for what, out := range map[string]string{"pipe": r.stdout, "terminal": rt.stdout} {
				l := lineAt(lines(out), tickerLine(lines(out), "LONG3"))
				n, ok := nameOf(l, "LONG3")
				c.notef("%s: row %q; name %q (%d characters)", what, l, n, runeLen(n))
				if !ok || n != longShown {
					c.failf("%s: name: want %q (24 characters, last `…`), got %q (%d)", what, longShown, n, runeLen(n))
				}
			}
		})
	}
	crit(e, "S1.33", "the name `Apple Inc.` reads `Apple Inc.` (pipe)", func(c *ck) {
		l := lineAt(ls, tickerLine(ls, "AAPL"))
		n, ok := nameOf(l, "AAPL")
		c.notef("row %q; name %q", l, n)
		if !ok || n != "Apple Inc." {
			c.failf("name: want %q, got %q", "Apple Inc.", n)
		}
	})
	crit(e, "S13.29", "on a terminal, no group header line has colour", func(c *ck) {
		for _, g := range []string{"Brasil", "US"} {
			for _, rl := range strings.Split(raw, "\n") {
				if t := strings.TrimSpace(strings.ReplaceAll(escRE.ReplaceAllString(rl, ""), "\r", "")); strings.HasPrefix(t, g+" (") {
					c.notef("raw header line %q", rl)
					if col := sgrColours(rl); len(col) > 0 {
						c.failf("header of %q carries colour codes %v", g, col)
					}
				}
			}
			y := groupLine(ts.lines, g)
			if y < 0 {
				c.failf("no header for %q on the terminal", g)
				continue
			}
			for _, x := range ts.span(y, 0, strings.TrimSpace(ts.lines[y])) {
				if ts.cells[y][x].fg != nil || ts.cells[y][x].bg != nil {
					c.failf("header of %q: cell %q has colour", g, ts.cells[y][x].content)
				}
			}
		}
	})
}

// ---------------------------------------------------------------------------
// Outside the criteria: observations.
// ---------------------------------------------------------------------------

// Twenty tickers in three groups: every header's count equals its rows and its
// digest the rows shown up and down; view at 120 x 40 and `print`.
func TestVerifyReadable_TwentyTickers(t *testing.T) {
	t.Parallel()
	groups := []groupSpec{
		{"Brasil", []string{"PETR4", "VALE3", "ITUB4", "BBDC4", "ABEV3", "WEGE3", "BBAS3"}},
		{"Mais Brasil", []string{"MGLU3", "SUZB3", "RENT3", "CSAN3", "RADL3", "GGBR4"}},
		{"US", []string{"AAPL", "MSFT", "GOOG", "AMZN", "NVDA", "META", "TSLA"}},
	}
	cfg := cfgSpec{groups: groups}
	e := newEnv(t, "outside the criteria: 20 tickers in three groups", cfg.String())
	v := e.openView(nil)
	want := map[string]string{}
	for _, tk := range cfg.all() {
		want[tk] = "$ "
	}
	s, _ := v.waitStable("all 20 rows and the headers", 15*time.Second, 400*time.Millisecond, listReady(want, []string{"Brasil", "Mais Brasil", "US"}))
	v.logScreen("SCREEN (20 tickers)", s, nil)
	r := v.quit([]byte("q"), "q")
	e.wantExit(result{exit: r.exit}, 0)
	p := e.run("print")
	e.wantExit(p, 0)
	for what, ls := range map[string][]string{"view": s.lines, "print": lines(p.stdout)} {
		crit(e, "20 tickers "+what, "each header's count and digest follow its rows", func(c *ck) {
			for _, g := range groups {
				h := parseHdr(strings.TrimSpace(lineAt(ls, groupLine(ls, g.name))))
				up, down := 0, 0
				for _, tk := range g.tickers {
					pr, ok := parseRow(unmark(lineAt(ls, tickerLine(ls, tk))), tk)
					if ok && len(pr.rest) > 0 {
						switch {
						case strings.HasPrefix(pr.rest[0], "+") && strings.Trim(pr.rest[0], "+0,.") != "":
							up++
						case strings.HasPrefix(pr.rest[0], "-") && strings.Trim(pr.rest[0], "-0,.") != "":
							down++
						}
					}
				}
				c.notef("%q: header %q; counted from the rows: %d rows, %d up, %d down", g.name, h.text, len(g.tickers), up, down)
				if !h.ok || h.name != g.name || h.n != len(g.tickers) || h.up != up || h.down != down {
					c.failf("%q: header %q, want `%s (%d) · %d▲ %d▼`", g.name, h.text, g.name, len(g.tickers), up, down)
				}
			}
		})
	}
}

// Outside the criteria: a group with no rows, a very long group name, changes
// that round to zero, NO_COLOR, a narrow terminal, and a group header as the
// last list line of a short screen. Mostly recorded, not asserted.
func TestVerifyReadable_Edges_Observations(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("Muito Longo ", 13) + "Fim" // 159 characters
	cfgText := "tickers = [\"PETR4\"]\n\n[[group]]\nname = \"Vazio\"\ntickers = []\n\n[[group]]\nname = " + strconv.Quote(long) +
		"\ntickers = [\"VALE3\"]\n\n[[group]]\nname = \"Quase\"\ntickers = [\"ABEV3\", \"WEGE3\"]\n"
	e := newEnv(t, "outside the criteria: empty group, long group name, near-zero changes, NO_COLOR, narrow, short screen", cfgText)
	// ABEV3 +0.004 (shows +0,00), WEGE3 -0.004 (shows as zero, with which sign?)
	e.setSource(state{Quotes: map[string]override{
		"ABEV3.SA": {Price: fp(10.004), PrevClose: fp(10), Low: fp(9.9), High: fp(10.1)},
		"WEGE3.SA": {Price: fp(9.996), PrevClose: fp(10), Low: fp(9.9), High: fp(10.1)},
	}}, "ABEV3 +0.004, WEGE3 -0.004")
	// find: the first line that starts with the name (a cut header included).
	find := func(ls []string, g string) int {
		for i, l := range ls {
			if strings.HasPrefix(strings.TrimSpace(l), g) {
				return i
			}
		}
		return -1
	}
	var colourText string
	ready := listReady(map[string]string{"PETR4": "$ ", "VALE3": "$ ", "ABEV3": "$ ", "WEGE3": "$ "}, []string{"Quase"})

	crit(e, "edges view", "120 x 40, then narrow, then short screens (recorded)", func(c *ck) {
		v := e.openView(nil)
		s, ok := v.waitStable("every row", 15*time.Second, 400*time.Millisecond, ready)
		if !ok {
			return
		}
		as := v.snapAttrs()
		colourText = as.text()
		v.logScreen("SCREEN 120x40", s, nil)
		for _, tk := range []string{"ABEV3", "WEGE3"} {
			if y := tickerLine(as.lines, tk); y >= 0 {
				c.notef("%s row cells: %s", tk, as.lineCells(y))
			}
		}
		c.notef("empty group header line: %q", lineAt(s.lines, find(s.lines, "Vazio")))
		lh := find(s.lines, "Muito Longo")
		c.notef("long-name header line (%d cells): %q; next line %q", runeLen(lineAt(s.lines, lh)), lineAt(s.lines, lh), lineAt(s.lines, lh+1))
		c.notef("Quase header %q; ABEV3 %q; WEGE3 %q", lineAt(s.lines, find(s.lines, "Quase")),
			lineAt(s.lines, tickerLine(s.lines, "ABEV3")), lineAt(s.lines, tickerLine(s.lines, "WEGE3")))
		if y := find(s.lines, "Quase"); y >= 0 {
			c.notef("Quase header cells: %s", as.lineCells(y))
		}
		if y := find(s.lines, "Vazio"); y >= 0 {
			c.notef("Vazio header cells: %s", as.lineCells(y))
		}
		for _, w := range []int{60, 40, 30, 20} {
			ns := v.resizeAndSettle(w, 40)
			v.logScreen(fmt.Sprintf("SCREEN %dx40", w), ns, nil)
			for _, g := range []string{"Vazio", "Muito Longo", "Quase"} {
				c.notef("at %d columns, header %q: %q", w, g, lineAt(ns.lines, find(ns.lines, g)))
			}
		}
		for _, h := range []int{6, 7, 8, 9, 10, 11, 12} {
			ns := v.resizeAndSettle(120, h)
			v.logScreen(fmt.Sprintf("SCREEN 120x%d", h), ns, nil)
			body := []string{}
			for _, l := range ns.lines {
				if strings.TrimSpace(l) != "" {
					body = append(body, strings.TrimSpace(l))
				}
			}
			if len(body) >= 2 {
				c.notef("at 120x%d the last list line is %q; status %q", h, body[len(body)-2], body[len(body)-1])
			}
		}
		v.resizeAndSettle(120, 40)
		r := v.quit([]byte("q"), "q")
		c.notef("exit %d", r.exit)
		if r.exit != 0 {
			c.failf("exit status %d", r.exit)
		}
	})
	crit(e, "edges print", "print of the same config (recorded)", func(c *ck) {
		p := e.run("print")
		c.notef("exit %d; stdout:\n%s", p.exit, indent(p.stdout))
	})
	crit(e, "NO_COLOR view", "with NO_COLOR, the headers have no colour, bold or dim and read the same", func(c *ck) {
		v := e.openView([]string{"NO_COLOR=1"})
		_, ok := v.waitStable("every row", 15*time.Second, 400*time.Millisecond, ready)
		if !ok {
			return
		}
		as := v.snapAttrs()
		v.logScreen("SCREEN 120x40 NO_COLOR", as.screen, nil)
		for _, g := range []string{"Vazio", "Muito Longo", "Quase"} {
			y := find(as.lines, g)
			if y < 0 {
				c.failf("no header %q", g)
				continue
			}
			c.notef("header %q cells: %s", g, as.lineCells(y))
			for _, x := range as.span(y, 0, strings.TrimSpace(as.lines[y])) {
				if as.cells[y][x].fg != nil || as.attrs[y][x] != 0 {
					c.failf("NO_COLOR: header %q cell %q has fg=%s %s", g, as.cells[y][x].content, fmtColor(as.cells[y][x].fg), fmtAttrs(as.attrs[y][x]))
				}
			}
		}
		if colourText != "" && as.text() != colourText {
			c.failf("NO_COLOR: the screen does not read the same as with colour")
		}
		if cc := v.colourCodes(); len(cc) > 0 {
			c.failf("NO_COLOR: colour codes in the output: %v", cc[:min(len(cc), 5)])
		}
		v.quit([]byte("q"), "q")
	})
	crit(e, "NO_COLOR print", "print on a terminal with NO_COLOR: no colour codes", func(c *ck) {
		_, raw, _ := e.ttyPrint(120, 40, []string{"NO_COLOR=1"}, "print")
		if cc := sgrColours(raw); len(cc) > 0 {
			c.failf("NO_COLOR: colour codes in print's output: %v", cc)
		}
	})
}
