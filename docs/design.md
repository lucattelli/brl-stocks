# brl-stocks (stock monitor TUI) — Design

Status: approved, 2026-11-23 (D72), and updated on 2026-11-24 for D73 and on 2026-11-27 for D111–D113 (rules 6 and 7 of `Plan`, `MarketState`, section 7). Earlier approvals: D63, D69. Open (section 7): the protocol rules, which no critic attacked; the model proves six properties of them for two processes, and verification ran them in the built tool for the one-shot mode.
Sources: `research/grilling-log.md` (decisions D1–D74, facts F1–F32), `docs/spec.md`, design run in `research/design/`.

This document says how the product is built. What it does is in the spec; this document changes nothing there. Every choice cites the decision that made it and what it serves.

The rules for close, open and holidays, open until 2026-11-27 (Q62), follow D111–D113. The spec was updated for D60 and D62 on 2026-11-23.

## 1. Summary

1. One refresh path, `engine.Cycle`, is shared by the full-screen view and by `print`: plan, claim the rows, fetch, commit (D53).
2. There is no scheduler. A one-second heartbeat reads the wall clock and asks a pure function, `Plan`, what is due; row states are recomputed at every draw by a pure function, `Classify` (D53).
3. Two small versioned JSON files hold all shared state: the quote cache, with each row's last quote, claim, attempt and failure count, and the source file, with the block record. Readers never lock. Writers take a lock only for the read-modify-write; the fetch runs outside it (D54, D56).
4. The provider interface is one method, one ticker per call, with a typed error. The engine runs 8 requests in parallel and stops on a refusal (D55).
5. The view is a plain Bubble Tea 2 model whose update step does no file or network access (D57, D58).

## 2. Fixed inputs

| Decision | Source |
|---|---|
| Written in Go | D22 |
| Bubble Tea with Lip Gloss draws the full-screen view | D27 |
| The config is TOML, hand-edited, never written by the tool; it may sit behind a symbolic link | D12, D28, D29, D35 |
| Yahoo's unofficial chart endpoint is the default source, behind a provider interface | D7 |
| The fetching and formatting core is separate from the full-screen interface | D6 |
| An on-disk cache of the last quotes only | D20 |
| No secrets in the repository; a provider that needs a key reads it from the environment | D1 |
| Installed with `go install`; Go managed by mise | D36 |

## 3. Structure

```
cmd/brl-stocks   main: builds Deps and calls app.Run
deps             Deps: provider, clock, environment lookup, streams
app              Run(ctx, args, deps.Deps) int
market           Instrument, Quote, Session, Entry, Health, Snapshot; Parse, Plan, Classify, MarketState, Downsample
provider         Provider, Error, Kind;  provider/yahoo
cache            Files: Load, LoadSource, Lock, Write, WriteSource
config           Parse
engine           Cycle
render           Rows, Table, JSON, Sparkline, number formats
tui              the Bubble Tea model
```

Imports run one way: `app → tui, engine, render, config`; `tui → engine, render, config, cache, market, deps`; `engine → cache, provider, market`. Nothing imports `app`.

| Part | Responsibility | Serves | Decision |
|---|---|---|---|
| `app` | Flags, config path, run mode, exit status. The whole tool runs through `Run`, so tests can drive it | S11–S14, QR7 | D41, D44, D45, D53 (C15) |
| `deps` | The injected edges: source, clock (`time.Now().Round(0)`), a timer (`After`, so that a test can make a deadline pass without waiting), `LookupEnv`, output streams | S13.9, S16.3, S17.2, QR3–QR6 | D53 (C15) |
| `market` | Types and every rule about time: what is due, what a row shows, whether a market is open. Pure | S5–S8, 6.1–6.5 | D53 (C1, C11) |
| `provider` | The boundary to a source; `yahoo` maps tickers to its symbols | S17, QR12 | D7, D55 |
| `cache` | The two files and the lock | S15, QR2, QR8 | D54, D56 |
| `config` | Bytes to a config, with warnings. Pure | S11, S12 | D42, D45 |
| `engine` | The one refresh path | S5–S8, S13, QR4, QR5 | D53 (C2), D54, D55 |
| `render` | Rows, the table, the JSON document, number formats per currency. Pure | S1–S4, S9, S10, S13, S14, S16 | D43, D46, D51 |
| `tui` | Keys, layout, heartbeat; turns messages into commands | S1, S9, QR11 | D57, D58 |

Signatures that pin the boundaries down:

```go
package market
type Market string                                  // "B3", "US", "IDX", "FX"
type Instrument struct{ Market Market; Symbol string }
func (i Instrument) MarshalText() ([]byte, error)   // "B3:PETR4", "IDX:IBOV", "FX:USDBRL"
func (i *Instrument) UnmarshalText(b []byte) error  // exact inverse; round-trip tested (C3, F25)

type Entry struct {
    Quote       *Quote      // nil until the first success; Series holds at most 10 points (C14)
    FetchedAt   time.Time   // last success
    ClaimedAt   time.Time   // a process is about to request this row
    ClaimID     string      // which process and round made the claim; random per round
    LastAttempt time.Time   // when the last request for it was answered or timed out
    Failures    int         // consecutive
    Fail        *Failure    // last failure, nil after a success
}
type Health struct {        // one per source name, in the source file
    BlockedUntil time.Time
    Refusals     int
    ProbeClaimedAt time.Time  // expires after 20 seconds, like a row's claim
    UpdatedAt    time.Time    // when this record was last written; the later record wins
    Gen          int          // goes up by one at every write of the record
}
func Plan(in PlanInput) PlanResult      // Want, Snap, Health, Interval, Now, ConfigMTime, Force → Due, Probe, NextTry
func MarketState(m Market, s Snapshot, now time.Time) (open, known bool)
func Classify(e Entry, marketOpen bool, interval time.Duration, now time.Time) Display

package provider
type Provider interface {
    Name() string
    Quote(ctx context.Context, in market.Instrument) (market.Quote, error) // any error is a *Error
}
// Kinds: NotFound, Unsupported (this ticker); RateLimited, Blocked (refusals: 429; 401, 403);
// Unavailable (network, timeout, 5xx); BadResponse (does not parse, or is for another symbol).

package engine
func (e *Engine) Cycle(ctx context.Context, r Request) (snap market.Snapshot, health market.Health, warn error)
```

**`Plan`.** For the whole source first: during a block nothing is due, forced or not (D38); when the wait has ended, one probe. Then per row, in order:

1. Claimed by a process less than 20 seconds ago: not due. A forced refresh also skips a row attempted less than 5 seconds ago (C6). A claim or attempt stamped later than now is ignored.
2. Not found: due only an hour after the last attempt, or when the config file is newer than that attempt (D39, C8). A forced refresh does not override this.
3. Forced: due.
4. After failures: not due until the last attempt plus interval × 2^(failures−1), at most 30 minutes (D50).
5. No quote: due, whatever the market (D50).
6. The market is open: due when the last success is more than one interval old (D14, D23). A market counts as open from its expected next session too (the same hours on the next weekday, from the last session the source reported), so a closed market's rows are due again when that session starts without a quote having reported it (6.1, S5.7; recorded 2026-11-25 from slice 3's first build). That expected session no longer counts once a row of the market has been fetched with success since it started and its answer still carries the last session: the day may be a holiday (D112).
7. After the end of the trading period the source reports: due when the last success is more than one interval old, for a settle time of 100 minutes for B3 and 5 for the other markets (D111, D113). Then, at the expected next open (rule 6), due once if not attempted since that open, and once more if not attempted since 5 minutes after it; no other check until the next weekday's expected open (D112). A holiday therefore costs at most two requests per row.
8. Otherwise not due (D15).

**`Classify`**, in this order: not found; no data (no quote); stale (the last fetch failed, or the market is open and the last success is older than two intervals, D40); fresh.

## 4. Design decisions

### Converged points C1–C17 (D53)

- **Chosen:** the seventeen points of `research/design/synthesis.md` section 9. The ones that shape the code: a heartbeat instead of a scheduler (C1); one refresh path (C2); the cache as a versioned JSON file written by temp file and rename, with lock-free readers (C3); the view merges what it reads from disk and never replaces a quote with nothing (C4, C17); waits kept per row in the cache (C5); the provider checks the answer's symbol and refuses redirects to another host (C9); a refusal is saved at once and followed by one probe (C13); the cache keeps ten sparkline points per row (C14); tests inject source, clock and environment (C15).
- **Serves:** QR2–QR8, QR11, QR12; S5–S8, S13, S15.
- **Rejected:** a scheduler goroutine, per-row timers, a daemon serving `print`, a file watcher, one file per ticker, an embedded database (`proposal-*.md`, section "What I rejected").
- **Consequence:** the tool wakes once a second even when every market is closed; that costs two `stat` calls. A config change is seen within about two seconds (S11.3 allows five).
- **Risk accepted:** the numbers in C16 (8 requests in parallel, 5 seconds each, rounds of 10 and 20 seconds) are guesses. The 5 seconds per request were kept after slice 3's verification saw a 5-second answer given up (D100); QR11's stand-in answers after 4 seconds, under that limit.

### A short lock, per-row claims, fetch outside the lock (D54)

- **Chosen:** `Cycle` runs in three steps. *Claim:* take the lock, re-read both files, plan against what is on disk, mark the rows it will fetch as claimed, write, release. *Fetch:* outside the lock. *Commit:* take the lock, re-read, apply its own results to the rows it fetched, drop rows that are not in its watchlist (D61), write, release. The lock is a `flock` on a separate empty file and is held for milliseconds.
- **Serves:** QR4, S13.2, S13.3, S13.16, S15.
- **Rejected:** a lock held across the fetch (a `print` with another watchlist prints old quotes without fetching; a stopped holder freezes every caller: `critique-converged-codex-2.md`, finding 3). No lock (two writers can erase failure counts or a block: `rebuttal-extensible.md`).
- **Consequence:** two processes with different watchlists can fetch at the same time. A row claimed by a process that then dies is not fetched by anyone for 20 seconds.
- **Risk accepted:** the protocol was attacked once, in the third round, which found three fatal and six serious faults in it as first written. The rules that answer them are in "The refresh protocol in detail" below; those rules have not been attacked.

### One ticker per provider call (D55)

- **Chosen:** `Quote(ctx, instrument)`. The engine owns the 8 workers; on the first refusal it stops handing out work, saves the block, then cancels what is in flight.
- **Serves:** QR5, S7.3, S17.2.
- **Rejected:** a batch call with provider-owned parallelism (`proposal-robust.md`, `proposal-extensible.md`): every provider and stand-in would reimplement stop-on-refusal.
- **Consequence:** a source with a real batch endpoint needs the interface widened.

### The block record in a file of its own (D56)

- **Chosen:** `source.v1.json` holds, per source name, the time until which it is blocked, the count of refusals in a row and the probe claim. It is written under the same lock. The file is the authority: a process always takes its value as read and never merges it with memory.
- **Serves:** QR5, S7.3–S7.5, S13.10.
- **Rejected:** keeping it in the quote cache (`critique-converged-codex-2.md`, finding 2: an emptied or replaced cache forgets the block).
- **Consequence:** the two files can disagree for the instant between two writes; a reader that sees a quote without its block makes at most one extra probe.

### The refresh protocol in detail (D54, D56; after the third attack)

Added after `research/design/critique-design-codex-3.md`. Each rule names the finding it answers.

1. **The lock is never waited on for long.** It is tried without blocking, again every 50 milliseconds, for at most one second. If it is not obtained, the cycle ends: `print` prints what it read, the view tries again at the next heartbeat (finding 3).
2. **A claim has an owner.** A round draws a random claim id and writes it with the time on every row it claims. At commit, a result is applied to a row only if the row is still in the file with that same claim id. A row that was re-claimed by another process, or removed, is left as it is (finding 2).
3. **A commit releases every claim of its round,** including rows the deadline cut off before they were requested, so those are due at the next heartbeat (finding 7, D62).
4. **A worker looks at the source file before it sends each request,** without the lock. A block that another process saved in the meantime ends the round, so rows claimed before a refusal are not requested after it (finding 1, QR5).
5. **A refusal is in the cache as well as in the source file.** A refused row records the kind of its failure. If the source file is missing, empty or shows no block while a wanted row was refused less than five minutes ago, the source is treated as blocked until five minutes after that attempt. The view never drops a block it holds in memory because of an empty read; only a record with a later `UpdatedAt` replaces it (finding 4).
6. **The probe.** When a block's wait has ended, one process claims the probe in the source file; the claim expires after 20 seconds. The probe asks for the first wanted row that has a quote, or else the first that is not not-found; with neither, there is no probe until a row comes due by its own rule. Outcomes: a refusal doubles the wait once; any other answer from the source (a quote, or not found) clears the block and the refusal count; no usable answer (timeout, connection error, server error, unreadable body) keeps the count and sets the next attempt one interval ahead. The record carries a counter that goes up at every write. A probe remembers the counter's value from its own claim, and its success clears the block only if the counter still has that value; two events in the same instant cannot be told apart by their time stamps (finding 5; the counter comes from the model).
7. **Merging two copies of a row** (disk and memory, in the view): the quote and its fetch time come from the copy with the later successful fetch; the last attempt, the failure and the failure count come from the copy with the later attempt. A row with a quote and a later failed attempt is therefore the old price, stale, aged from its last success (finding 8, spec 6.2).
8. **Clocks.** A stamp in the future is void: a claim is ignored, a block that ends more than 30 minutes ahead is cut to 30 minutes. A clock that jumps forward can end a block early; the cost is one probe. In the view, reloading a changed config retries not-found rows whatever the file's modification time; `print` has only the modification time (finding 9).

9. **Only a refused probe lengthens the wait.** A refusal of a request that was sent before the block was known is recorded on its row and leaves the wait as it is. Otherwise eight requests refused together in one round would take the wait from 5 minutes straight to the 30-minute limit (from the model).

The protocol is modelled in `models/refresh.qnt` (Quint). Its six properties: a newer quote is never replaced by an older one; a removed row never gets a quote again; a probe never clears a block saved after it started; two processes fetch the same row only after the older claim expired; the wait grows only on refused probes; requests stay bounded while the source keeps refusing.

### A testing-only address for the source (D70)

- **Chosen:** when the environment variable `BRL_STOCKS_SOURCE_URL` is set, the default source is reached at that address instead of its own. It is absent from the help text.
- **Serves:** verification of the built binary against a local stand-in that stages answers and counts requests (QR4, QR5, S7, S8, S13).
- **Rejected:** a data file passed as an argument (static, counts nothing, skips the network code); a separate test build (not the shipped binary); the real source only (failures cannot be staged).
- **Consequence:** the rule against redirects to another host (QR12) applies to the address in use. Acceptance tests inside the code keep injecting the source through `Deps`; this setting is for runs of the real binary.

### A one-shot call waits for a row that is being fetched (D73)

- **Chosen:** when a wanted row has no quote and another round holds its claim, `print` reads the cache again every 100 milliseconds until the claim is released or its 10 seconds are over, then runs one more cycle for whatever is still due.
- **Serves:** S13.22, S13.23, spec 6.5.
- **Rejected:** printing at once (six or seven of ten simultaneous calls printed empty rows, F32).
- **Consequence:** only rows with no quote at all cause a wait; a row with an old quote is printed as it is.

### No step layer (D57) and Bubble Tea 2 (D58)

- **Chosen:** the model's update step maps messages to state and commands directly. The heartbeat, the result of a `stat`, a loaded config, a loaded cache and a finished cycle are each a message. Version 2 of the library, module `charm.land/bubbletea/v2`.
- **Serves:** S1, S9, QR11.
- **Rejected:** a `Step(State, Event)` function returning effects as data (`proposal-extensible.md`, `rebuttal-extensible.md` E1). Version 1, which has had no release since 2025-09 (F18).
- **Consequence:** tests of the view send messages to the model, run the commands it returns against a stand-in source and a fixed clock, and assert on the rendered rows.

### The view's test boundary (proposed 2026-11-24, pending approval in slice 2's first PR)

- **Proposed:** `deps.Deps` gains one edge, `Terminal *deps.Terminal`. Outside tests it is nil, and `brl-stocks` with no command runs the view on the process's own terminal through Bubble Tea. In a test it holds the size when the view opens, a channel of inputs (a key, or a resize to a new size), and a function that receives every frame the view shows. `app.Run` returns when the view quits, with its exit status.
- **The driver.** With a `Terminal`, `app` drives the same Bubble Tea model without the library's program loop, the way the loop does: messages are handled one at a time; each command the model returns runs in its own goroutine and its message comes back to the queue; after every update, `View()` becomes a frame for `Draw`. Every wait in the view goes through `deps.After` and every reading of the time through `deps.Now`, never the library's own ticks, so a test decides when time passes.
- **Settling.** Each frame carries `Inputs`, the number of inputs handled so far, and `Idle`, true when no command is running except ones waiting on `After`. A request to the source in flight makes a frame not idle, so the idle frame after the view opens is the one after its fetch at start has been answered or has timed out (first test writer of slice 2: with the source counted as idle, that moment could only be guessed by waiting). A test that must show that nothing changed takes the idle frame after input n, sends a key, and compares it with the idle frame after input n+1.
- **Frames.** `Lines` has exactly `Height` entries; a line is not padded, and holds at most `Width` terminal cells, counted after SGR codes are taken out (`—` and `▂` are one cell each). `app` cuts each line to the width; the library's renderer, which would otherwise do it, is not in the path. Colour uses only `ESC[32m` (green), `ESC[31m` (red) and `ESC[0m` (reset), from the terminal's own 16-colour palette as `print` does; the view uses no other SGR code. With `NO_COLOR` set, read through `deps.LookupEnv` only, a frame has no SGR code at all.
- **Inputs.** Named keys are constants: `deps.KeyUp`, `KeyDown`, `KeyLeft`, `KeyRight`, `KeyEnter`, `KeyEsc`, `KeyTab`, `KeyCtrlC`. Any other key is one printable character, as itself (`"q"` and `"Q"` are different keys). A name that is neither makes `Run` panic, so a mistyped test fails loudly. The view reads inputs until it quits and then stops: a test sends on a buffered channel, or with a `select`. A closed channel means nothing more will come; the view keeps running. A cancelled `ctx` ends the view as `q` does, with exit status 0.
- **Time (proposed 2026-11-25 for slice 3, pending approval in its first PR; reworked after its critic).** `Terminal` gains `Clock *deps.Clock`. A test makes one with `deps.NewClock(start)` and gives the same clock to the view and to its stand-in source, which may read `Now` to stamp what it receives. The source never waits on the clock: it answers at once, fails at once, or holds its answer as in slice 2. With a `Terminal` and a `Clock`, the view, the engine it runs and the cache read the time and wait only through that clock; `Deps.Now` and `Deps.After` are not used. Only the driver moves the clock, and only when the test sends `Input{Elapse: d}`; without one the clock stands still, and with no `Clock` the view uses `Deps.Now` and `Deps.After` as in slice 2, so slice 2's tests are unchanged.
  - **An Elapse** runs from the clock's time t to t+d. While a wait on the clock falls due by t+d, the driver moves the clock to the earliest one (ties in the order the waits were made), fires it, and lets what it started settle before the next; waits made meanwhile fire too if they fall due by t+d. Then the clock stands at t+d. Settled means nothing is running except the view's own waits on the clock (the heartbeat, a row's next attempt): a request to the source, and everything the engine does for it, is running until it returns. A source that holds its answer therefore holds the clock, and the Elapse does not end until the source answers; no criterion of slice 3 needs a slow source (S7.9's "a source that answers within one second" includes one that answers at once). Splitting an Elapse into smaller ones gives the same result.
  - **Inputs and frames.** An Elapse is counted in `Inputs`, and its frame can be idle, only once the clock stands at t+d and everything has settled: the idle frame after input n+1 is the screen after d. Frames drawn during an Elapse still carry n. Each frame carries `Now`, the clock when it was drawn.
  - **Heartbeat.** The view's heartbeat is a wait of one second on the clock; at each heartbeat it checks the config file (C2), so a file saved at clock time T is seen by T+1s.
  - **Files.** Every file the test writes while it uses a clock, the first config included, gets its modification time set by the test to the clock's `Now` (`os.Chtimes`, which follows a symbolic link to its target, as the view's `os.Stat` does). Two saves are a clock step apart. "The file is newer than a row's last attempt" is then decided on one clock, and newer means strictly later; outside tests both are wall-clock times.
  - **Why a clock the driver moves:** with the test's own timer, a test that fires two waits cannot tell the idle frame after the first from the one after both, because nothing tells the driver that a fired wait is about to wake. With the clock moved by the driver, firing a wait and letting it settle are one step of its loop.
  - **Verification covers** real time: the heartbeat against the wall clock, a machine that sleeps and wakes, and QR4, QR5, QR6, QR8 and QR11 with the view open.
- **Styling (proposed 2026-12-01 for the view's review, slices 6 to 9, pending approval in their first PR).** From D116–D131 the view draws text bold, dim, in reverse video and in yellow, besides green and red. A frame's lines may hold these SGR codes and no others: `1` (bold), `2` (dim), `7` (reverse video), `31` (red), `32` (green), `33` (yellow) and `0` (reset). A sequence is `ESC[` + one or more of them joined by `;` + `m`. Nothing but `0` turns a styling off; `0` always stands alone, written `ESC[0m`, and `ESC[m` never appears. A colour changes only after a `0`, so a cell never carries two of 31, 32 and 33.
  - **Reading a cell.** A cell's styling is the set of codes met on its line since the line's start or its last `0`. Styling never crosses a line: every line that sets a code ends reset, so a test reads each line on its own, and the order of codes inside a sequence means nothing. To find a cell, a test takes the codes out of the line, finds the text it wants there (`PETR4`, `R$`, `!12m`, `9▲`), and reads the styling at those cell indexes; every character of a frame is one cell. Styling is defined for cells that hold something other than a space; what padding carries is not, and a test does not read it. "No colour" is none of 31, 32, 33; "not dim" is no 2; and so on.
  - **`NO_COLOR`**, read through `deps.LookupEnv` only, still means a frame with no SGR code at all (D116).
  - **Deterministic.** Styling depends on the view's state and on `NO_COLOR`, never on `TERM` or on what the library detects about the terminal: with a `Terminal`, colour and styling are on.
  - **The price flash** (D127) is one wait of 2 seconds on the view's clock, made when the refresh's result is handled. It is one of the view's own waits: it does not make a frame not idle, and an `Elapse` that reaches its end fires it, so the idle frame after `Elapse` of 2 seconds shows the price without reverse video, and the one after 1,999 milliseconds still shows it. The flash needs a `Clock`: without one the view has no waits of its own (as in slice 2) and shows no flash, so the tests written without a clock are unchanged. To make a refresh that changes a price, a test opens the view, sends `Elapse` of at least 5 seconds (a row attempted less than 5 seconds ago is skipped, spec 6.3), changes what the stand-in source answers, and presses `r` or sends `Elapse` of one refresh interval; the stand-in's count of requests tells a redraw by a new refresh from the end of a flash. No heartbeat inside the 2 seconds starts a refresh, since the interval is at least 10 seconds.
  - **Widths.** A layout, or the status line, fits when its widest line, counted in a frame's cells, is at most `Width`, with no spare cell. A test finds the widths of a criterion's Given from frames alone: it takes the widest line at a very wide terminal, resizes to one cell less, measures the layout it then gets, and so on down. The rows it measures carry a full series and a quote, because a frame's lines are not padded.
  - **`print`** is unchanged: on a terminal its output holds only 31, 32 and 0, and the tests of S13.28 and S13.29 read `Stdout` with `IsTTY` true.
  - **Verification covers** the real renderer: that the library writes these attributes and no others to a real terminal, read back per cell through the pseudo-terminal and the terminal emulator of D86; and how the styling looks is a hand check.
  - **Rejected:** a second, parsed form of the frame (cells with attributes), which would double the boundary's types for what a short helper in the tests does with the codes.
- **`IsTTY`** is ignored with a `Terminal`: the view is always on a terminal. Without a `Terminal`, `IsTTY` false means the process has no terminal for the view (its output is redirected, or there is none): `Run` writes the one line of D94 to `Stderr` and returns 2 without opening anything. A test of S18.5 and S18.6 leaves `Terminal` nil and `IsTTY` false. (Added 2026-11-25 for D94, in slice 2's review PR, by D90.)
- **Serves:** slice 2's acceptance tests through the same entry point as `print` (S1, S2, S4, S9, S16 in the view, QR11); a test writer needs no knowledge of the library.
- **Rejected:** tests on the model's messages (the consequence written under D58), which couple the tests to the library's types; tests on the raw output through a pseudo-terminal, which needs a terminal emulator in every test and is what verification does (D86).
- **Consequence:** the acceptance tests do not exercise the library's program loop. Verification covers, through a pseudo-terminal and `github.com/charmbracelet/x/vt` (D86): raw mode and the alternate screen; restoring the terminal on `q` and Ctrl+C (S1.3); decoding real keys, Ctrl+C included; the renderer's own cutting to the width; QR11 on the real loop; and QR2, which is measured from process start, where `Run` cannot see.

```go
package deps
type Terminal struct {
    Width, Height int          // the size when the view opens
    Input <-chan Input         // keys and resizes, in order
    Draw  func(Frame)          // called with every frame
    Clock *Clock               // the view's only clock, moved by Elapse (slice 3, proposed)
}
type Input struct {
    Key           string        // a Key... constant, or one printable character
    Width, Height int           // a resize, when Key is ""
    Elapse        time.Duration // a time step on Terminal.Clock (slice 3, proposed)
}
type Frame struct {
    Width, Height int
    Lines  []string            // exactly Height lines; styling as SGR codes (0, 1, 2, 7, 31, 32, 33), nothing else
    Now    time.Time           // the view's clock when drawn (slice 3, proposed)
    Inputs int                 // inputs handled so far
    Idle   bool                // nothing is running except the view's own waits
}
// Clock (slice 3, proposed): NewClock(start), Now(), After(d); Step is the driver's.
```

### Twenty prices kept per row (proposed 2026-12-01, pending approval in the first PR of slices 6 to 9)

- **Proposed:** a row's quote keeps up to 20 prices of its regular session where C14 kept 10, sampled as D104 samples them. The sparkline is 20 characters wide when the terminal has room (D125), and a stale or cached row keeps the sparkline of its last successful fetch (D106, S10.19), so the 20 prices have to be in what is kept between runs.
- **The cache's format does not change:** the series is a list, and a file written with 10 prices is read as it is; such a row shows 10 characters until its next fetch, like any series shorter than the sparkline (D104). On a terminal with room for 10 characters only, the sparkline is drawn from the kept prices by sampling them again as D104 does.
- **Cost:** about ten more numbers per row in the cache file; QR8 and S15.3 measure the cache against its size with full sparklines and hold as worded (D108).
- **Rejected:** keeping 10 and stretching them over 20 characters (the wider sparkline would show nothing more); keeping the whole day's series (QR8).

### Platforms (D59)

- **Chosen:** Linux and macOS.
- **Consequence:** no Windows build. The BSDs have the same file lock (F24) and are untested.

### Without a writable cache (D60)

- **Chosen:** if the claim cannot be written, `print` does not fetch; it prints what it could read and warns on the error stream. The view fetches and keeps its claims in memory.
- **Serves:** QR4, QR5.
- **Consequence:** the spec's S15.5 applies to the view only; S15.9 covers `print`.

### Forced refresh (D62)

- **Chosen:** `r` and `--refresh` start a cycle at once; rows are requested 8 at a time until the round's deadline. Rows the deadline cut off were never requested, keep no failure, and are due at the next heartbeat.
- **Consequence:** the spec's S7.1, S7.2 and 6.3 say "starts within 2 seconds"; S7.9 says every row follows within one interval.

## 5. Failure behaviour

| Situation | What happens | Story |
|---|---|---|
| The source answers 429 to everything for ten minutes | Up to 8 requests are in flight. The first refusal stops the hand-out and writes the block (5 minutes). Refused rows turn stale; the error line names the block and the status line the next attempt; `r` sends nothing. At minute five one probe is refused and the wait becomes 10 minutes. At most 9 requests in ten minutes. Every `print` reads the source file and sends nothing | S6.1–S6.3, S7.3–S7.5, S13.10, QR5 |
| `print --json` every 2 seconds beside an open view | Each call loads config and both files, finds nothing due, prints: no lock, no request. When rows come due, the first process to claim them fetches; the other sees the claims and prints the cache. The view sees the cache file change and merges it | S13.2, S14.1, QR3, QR4 |
| The machine wakes after 14 hours with the view open | The next heartbeat reads the wall clock. Rows past their predicted open are due at once. If the network is not up, each row fails and waits one interval; `r` retries at once. Until a success, rows show their age | S6.7, S7.2, S5.7 |
| The config is edited while the view is open | The heartbeat's `stat` sees a new stamp; a command parses the file. Valid: removed rows go, added rows have no quote and are due, not-found rows are due because the file is newer than their last attempt. Invalid: the old config stays and the error line names the problem | S8.4, S11.3–S11.6, S11.10, S11.11 |
| The cache file is emptied | A lock-free load returns nothing, silently. The view keeps what it shows and writes it back at its next commit. A `print` alone finds every row due and fetches once. The block record is in the other file and survives | S15.4, S15.7, QR5 |
| A process is killed in the middle of a round | Its claims expire after 20 seconds and the rows become due again. Nothing is recorded as a failure. A refusal it had already seen is on disk | S13.3, QR5 |
| Two processes hold claims when a third is refused | The third saves the block. The other two read the source file before each request, see the block and end their rounds; their commits release their claims | QR5 |
| A process stops after fetching and resumes after another process refreshed the same row | Its commit finds a different claim id on the row and leaves the newer quote alone | S15, 6.2 |
| A process is stopped while it holds the lock | Others try the lock for one second, then go on without it: `print` prints the cache, the view retries at the next heartbeat | S13.9 |
| The cache folder cannot be written | The view warns once and paces itself from memory. `print` prints what it can read, without fetching, and warns | S15.5 (view), S15.8, QR4 |

## 6. Dependencies

| Dependency | Version | Why | Decision |
|---|---|---|---|
| Bubble Tea | v2.1.2 (checked 2026-11-23, F18) | The full-screen view | D27, D58 |
| Lip Gloss | The release that pairs with Bubble Tea 2; to confirm at the start of the build | Layout and colour from the terminal's palette | D27, D25 |
| A TOML parser (`github.com/BurntSushi/toml` proposed) | To confirm at the start of the build | The config file | D28 |
| `github.com/charmbracelet/x/vt` (proposed, pending approval) | v0.1.0 (2026-10-12) | A terminal emulator for `verification/` only: turns the view's output into the screen a person would see. About 4,000 lines; adds one small package beyond what Bubble Tea already brings | D86 |
| `github.com/charmbracelet/x/term` (proposed 2026-11-25, pending approval) | v0.2.2, already in the build as a dependency of Bubble Tea | Tells whether standard output is a terminal for D94. The standard library's character-device test counts `/dev/null` as a terminal; a direct use adds no module | D94 |

Nothing else beyond the standard library: flags, HTTP, JSON, the file lock, and number formatting by hand (`proposal-simplest.md`, section 4).

## 7. Risks and unverified facts

| Item | What would show it is wrong | What changes if it is |
|---|---|---|
| **Close, open and holidays (D111–D113).** B3's settle time of 100 minutes covers the closing price, which arrived 80–92 minutes after the reported end on 2026-11-26 (F46), with 8 minutes to spare; one evening was measured. A holiday is read from an answer that still carries the last session at the usual open, measured on a US holiday only (F43) | A B3 closing price later than 100 minutes after the reported end; a B3 holiday whose answer carries a new session; a late open (F26) that the reported start misses | The settle time in rule 7; rules 6 and 7 of `Plan` and `MarketState` |
| The rules of "The refresh protocol in detail" were written after the last attack round and were not attacked by a critic. The Quint model checks six properties of them: exhaustively for every run of up to 19 steps with two processes, without a violation; the complete state space and three processes are not yet covered | Tests with two and three processes against a counting stand-in source: a process killed between claim and commit, stopped inside the lock, refused while others hold claims. The model run to completion | `engine.Cycle` |
| **Two watchlists at once are not supported (D68, accepted).** With one shared cache, two `print` loops on different configs prune each other's rows at every commit and refetch them at every call: up to about 3,300 requests in ten minutes for 23 entries (F31). Nothing in the tool prevents it | A block by the source while two configs are in use | A cache per config file, or a way to print one group, would remove it; neither is designed |
| A process killed between receiving a refusal and writing it, twice in a row, lets a second and third round start: up to 8 requests each, above QR5's 10 | Not testable short of fault injection | Accepted; the window is the few milliseconds of one write |
| Only 401, 403 and 429 count as a refusal. A 404 with a JSON "Not Found" error is an unknown ticker (F27) | A refusal that arrives as 200 with an error body, or as a 404 without that body (backlog) | `provider/yahoo`, and the count under QR5 |
| The numbers of C16 (the 5 seconds per request kept by D100) | QR11 and S13.9 measured against a slow stand-in; a real source that often answers after more than 5 seconds | Constants in `engine` |
| A config edit that keeps size, inode and modification time is not seen; one that keeps an older modification time is reloaded but does not retry not-found rows | A test that replaces the file with `cp -p` | The stamp, or C8's rule |
| The Lip Gloss and TOML versions are not checked | The first build | Section 6 |

## 8. Not designed

- A second data source, a router between sources, and API-key handling (D53, C10).
- Any user setting for the source, including how the tool identifies itself (D50, C12).
- Windows (D59).
- Two different watchlists running at the same time: one shared cache, one watchlist at a time (D61, D68).
- A step layer for the view (D57); alerts, a detail view, in-app editing and a portfolio, which were its reasons (D3, D12, D13).
- A market calendar (D15 is met from the data fetched; D112 rejected a built-in holiday calendar).
- Wiring into `the-2026-dev-env` and the install step, which are delivery work (D34, D36).
