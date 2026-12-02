package app_test

// Acceptance tests of slice 6 (readable list), increment 3: the status
// line's new parts at full width (spec 7.3 "Status line"): the row range when
// the list does not fit, `updated HH:MM`, and `? help` at its end. Written
// from docs/spec.md and the view's test boundary before the implementation;
// they reuse the helpers of the earlier acceptance tests.

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/lucattelli/brl-stocks/internal/app"
	"github.com/lucattelli/brl-stocks/internal/deps"
	"github.com/lucattelli/brl-stocks/internal/provider"
)

// ---------------------------------------------------------------------------
// Helpers of this increment
// ---------------------------------------------------------------------------

// openSized is openView with the terminal at width by height when the view
// opens, and no command line.
func openSized(t *testing.T, w *world, width, height int) *viewRun {
	t.Helper()
	guardConfig(t, w.configPath)
	src := newViewSource(w.src)
	env := map[string]string{}
	for k, v := range w.env {
		env[k] = v
	}
	now := w.now
	ctx, cancel := context.WithCancel(context.Background())
	r := &viewRun{
		t: t, src: src,
		in:     make(chan deps.Input, 64),
		stdout: &lockedBuffer{}, stderr: &lockedBuffer{},
		cancel: cancel,
		done:   make(chan struct{}),
	}
	d := deps.Deps{
		Provider: src,
		Now:      func() time.Time { return now },
		After:    w.timer.After,
		LookupEnv: func(k string) (string, bool) {
			v, ok := env[k]
			return v, ok
		},
		Stdout: r.stdout,
		Stderr: r.stderr,
		IsTTY:  true,
		Terminal: &deps.Terminal{
			Width: width, Height: height,
			Input: r.in,
			Draw: func(f deps.Frame) {
				f.Lines = append([]string(nil), f.Lines...)
				r.mu.Lock()
				r.frames = append(r.frames, drawn{f: f})
				r.mu.Unlock()
			},
		},
	}
	go func() {
		defer close(r.done)
		code := app.Run(ctx, []string{}, d)
		r.mu.Lock()
		r.code = code
		r.mu.Unlock()
	}()
	t.Cleanup(func() {
		select {
		case <-r.done:
			return
		default:
		}
		select {
		case r.in <- deps.Input{Key: "q"}:
		default:
		}
		select {
		case <-r.done:
			return
		case <-time.After(2 * time.Second):
		}
		cancel()
		select {
		case <-r.done:
		case <-time.After(5 * time.Second):
			t.Logf("the view did not end after q and a cancelled context")
		}
	})
	return r
}

// rowRange is a row range of the status line, as 7.3 writes it.
var rowRange = regexp.MustCompile(`rows \d+–\d+ of \d+`)

// eighteen are 18 tickers of loadTwenty: the ten of B3 and eight of the US.
var eighteen = twentyTickers()[:18]

func eighteenConfig() string {
	return `tickers = ["` + strings.Join(eighteen, `", "`) + "\"]\n"
}

// threeGroupsConfig has the 18 tickers in three groups of six.
func threeGroupsConfig() string {
	return groupOf("Banks", eighteen[:6]...) + "\n" + groupOf("Industry", eighteen[6:12]...) + "\n" + groupOf("Tech", eighteen[12:]...)
}

// heightFor finds, from frames alone, a terminal height at which exactly n
// rows of the config's list are on screen: it opens the view at viewHeight
// and makes the terminal one line shorter at a time.
func heightFor(t *testing.T, config string, tickers []string, n int) int {
	t.Helper()
	w := newWorld(t, bothOpen, config)
	loadTwenty(w.src, w.now)
	v := openView(t, w, viewOpts{})
	v.settled()
	for h := viewHeight; h > 0; h-- {
		v.resize(viewWidth, h)
		f := v.settled().text()
		if got := len(rowTickers(f, tickers...)); got == n {
			return h
		} else if got < n {
			t.Fatalf("given not established: %d rows on a screen of %d lines and %d on one line more; no height holds exactly %d", got, h, n+1, n)
		}
	}
	t.Fatalf("given not established: no height holds exactly %d rows", n)
	return 0
}

// statusOf is the status line of the idle frame, with its trailing spaces
// taken off.
func statusOf(t *testing.T, d drawn) string {
	t.Helper()
	_, st := statusLine(t, d.text())
	return strings.TrimRight(st, " ")
}

// fullCases: the criterion's watchlist and one of 20 tickers (QR1), both
// markets open, every row answered.
var fullCases = []struct {
	name, config string
	tickers      []string
}{
	{"criterion", plainConfig, []string{"PETR4", "VALE3", "AAPL"}},
	{"20 tickers", twentyConfig(), twentyTickers()},
}

// atFullWidth establishes that every column is shown: the column header
// holds NAME and TODAY.
func atFullWidth(t *testing.T, f string) {
	t.Helper()
	if h := lines(f)[columnHeaderAt(t, f)]; !strings.Contains(h, "NAME") || !strings.Contains(h, "TODAY") {
		t.Fatalf("given not established: the view is not at full width, its column header reads %q", h)
	}
}

// ---------------------------------------------------------------------------
// S9 - The status line
// ---------------------------------------------------------------------------

// S9.18 [view] Given a config with 18 tickers and no group, on a screen with
// room for 16 of them, when the view starts, then the status line shows
// `rows 1–16 of 18 ↓`. (D127)
func TestS9_18_View_RowRangeAtStart(t *testing.T) {
	// Given
	h := heightFor(t, eighteenConfig(), eighteen, 16)
	w := newWorld(t, bothOpen, eighteenConfig())
	loadTwenty(w.src, w.now)

	// When
	d := openSized(t, w, viewWidth, h).settled()
	t.Logf("frame of %d lines:\n%s", h, d.text())
	if got := rowTickers(d.text(), eighteen...); strings.Join(got, " ") != strings.Join(eighteen[:16], " ") {
		t.Fatalf("given not established: at %d lines the view starts with the rows %v, want the first 16 of the file", h, got)
	}

	// Then
	const want = "rows 1–16 of 18 ↓"
	if st := statusOf(t, d); !strings.Contains(st, want) {
		t.Errorf("the status line reads %q, want it to show %q", st, want)
	}
}

// S9.19 [view] Given a list that fits the screen, when the view is drawn,
// then the status line shows no row range. (D127)
func TestS9_19_View_NoRowRangeWhenTheListFits(t *testing.T) {
	for _, c := range fullCases {
		t.Run(c.name, func(t *testing.T) {
			// Given
			w := newWorld(t, bothOpen, c.config)
			loadTwenty(w.src, w.now)

			// When
			d := openView(t, w, viewOpts{}).settled()
			t.Logf("frame:\n%s", d.text())
			if got := rowTickers(d.text(), c.tickers...); len(got) != len(c.tickers) {
				t.Fatalf("given not established: %d of %d rows on screen, the list does not fit", len(got), len(c.tickers))
			}

			// Then
			if st := statusOf(t, d); rowRange.MatchString(st) || strings.Contains(st, "rows ") {
				t.Errorf("the list fits, yet the status line shows a row range: %q", st)
			}
		})
	}
}

// S9.31 [view] Given a config with 18 tickers in 3 groups and a screen too
// short for the list, when the view is drawn, then the row range in the
// status line ends its count with `of 18`. (D127)
func TestS9_31_View_RowRangeCountsRowsNotHeaders(t *testing.T) {
	// Given
	h := heightFor(t, threeGroupsConfig(), eighteen, 10)
	w := newWorld(t, bothOpen, threeGroupsConfig())
	loadTwenty(w.src, w.now)

	// When
	d := openSized(t, w, viewWidth, h).settled()
	t.Logf("frame of %d lines:\n%s", h, d.text())
	groupHeaderAt(t, d.text(), "Banks")
	if got := rowTickers(d.text(), eighteen...); len(got) == 0 || len(got) >= 18 {
		t.Fatalf("given not established: %d of 18 rows on a screen of %d lines, want the list too long for it", len(got), h)
	}

	// Then
	st := statusOf(t, d)
	m := rowRange.FindString(st)
	if m == "" {
		t.Fatalf("the status line shows no row range: %q", st)
	}
	if !strings.HasSuffix(m, " of 18") {
		t.Errorf("the row range %q does not end its count with `of 18`: %q", m, st)
	}
}

// S9.21 [view] Given a terminal wide enough for the whole status line, when
// the view is drawn, then the status line ends with `? help`. (D127)
func TestS9_21_View_StatusLineEndsWithTheHelpHint(t *testing.T) {
	for _, c := range fullCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: a terminal far wider than the status line
			w := newWorld(t, bothOpen, c.config)
			loadTwenty(w.src, w.now)

			// When
			d := openSized(t, w, wideStatus, viewHeight).settled()
			t.Logf("frame:\n%s", d.text())
			st := statusOf(t, d)
			if cells(st) >= wideStatus {
				t.Fatalf("given not established: the status line fills all %d columns, so it may be cut: %q", wideStatus, st)
			}

			// Then
			if !strings.HasSuffix(st, "? help") {
				t.Errorf("the status line does not end with `? help`: %q", st)
			}
		})
	}
}

// S9.24 [view] Given a source that answered at 10:42 local time today, when
// the view is drawn at full width, then the status line shows `updated
// 10:42`. (D127, D130)
func TestS9_24_View_UpdatedGivesTheTimeOfTheLastAnswer(t *testing.T) {
	for _, c := range fullCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: the view's clock stands at 10:42 local time, no cache;
			// the source answers the fetch at start
			w := newWorld(t, time.Date(2026, 11, 23, 10, 42, 0, 0, time.Local), c.config)
			loadTwenty(w.src, w.now)

			// When
			v := openView(t, w, viewOpts{})
			d := v.settled()
			t.Logf("frame:\n%s", d.text())
			atFullWidth(t, d.text())
			for _, tk := range c.tickers {
				if line := rowLine(t, d.text(), tk); !strings.Contains(line, "$") {
					t.Fatalf("given not established: row %s shows no quote: %q", tk, line)
				}
			}

			// Then
			if st := statusOf(t, d); !strings.Contains(st, "updated 10:42") {
				t.Errorf("the status line reads %q, want it to show `updated 10:42`", st)
			}
		})
	}
}

// S9.44 [view] Given a cache whose quotes were fetched on an earlier day and
// a source that cannot be reached, when the view is drawn at full width,
// then the status line shows `updated` followed by that day as `DD/MM`.
// (D130)
func TestS9_44_View_UpdatedOnAnEarlierDayReadsTheDay(t *testing.T) {
	for _, c := range fullCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: a print fills the cache on Monday 23 November, 15:00
			// UTC; two days later the source cannot be reached
			w := newWorld(t, bothOpen, c.config)
			loadTwenty(w.src, w.now)
			w.prime(instruments(c.tickers...)...)
			day := w.now.In(time.Local).Format("02/01")
			w.advance(48 * time.Hour)
			if w.now.In(time.Local).Format("02/01") == day {
				t.Fatalf("given not established: the view's day is the cache's day, %s", day)
			}
			w.src.failAll(provider.Unavailable)

			// When
			d := openView(t, w, viewOpts{}).settled()
			t.Logf("frame:\n%s", d.text())
			atFullWidth(t, d.text())
			if got := rowTickers(d.text(), c.tickers...); len(got) != len(c.tickers) {
				t.Fatalf("given not established: %d of %d rows on screen", len(got), len(c.tickers))
			}

			// Then
			st := statusOf(t, d)
			want := regexp.MustCompile(`(^|· )updated ` + regexp.QuoteMeta(day) + `( |$)`)
			if !want.MatchString(st) {
				t.Errorf("the status line reads %q, want it to show `updated %s`", st, day)
			}
		})
	}
}

// S9.45 [view] Given no cache and a source that cannot be reached, when the
// view is drawn, then the status line has no `updated`. (D130)
func TestS9_45_View_NoAnswerAtAllMeansNoUpdated(t *testing.T) {
	for _, c := range fullCases {
		t.Run(c.name, func(t *testing.T) {
			// Given: an empty cache folder, and every request fails as
			// unreachable
			w := newWorld(t, bothOpen, c.config)
			loadTwenty(w.src, w.now)
			w.src.failAll(provider.Unavailable)

			// When
			d := openView(t, w, viewOpts{}).settled()
			t.Logf("frame:\n%s", d.text())
			if w.src.total() == 0 {
				t.Fatalf("given not established: the view sent no request to the source")
			}

			// Then
			if st := statusOf(t, d); strings.Contains(st, "updated") {
				t.Errorf("no answer and no cache, yet the status line shows `updated`: %q", st)
			}
		})
	}
}
