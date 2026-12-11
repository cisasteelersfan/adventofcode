# Advent of Code 2026 — Go workspace

A single Go module with one small program per day, plus a `shared` package
for helpers that get reused. Each day is runnable with `go run`, so there's
nothing to build ahead of time and days never interfere with each other.

## Layout

```
2026/
├── go.mod            # one module for everything (module adventofcode-2026)
├── Makefile          # `make run` / `make new` shortcuts
├── shared/
│   └── input.go      # reusable helpers — add to this as you write common code
├── day01/
│   ├── main.go       # part1() and part2(), selected by the -part flag
│   ├── sample.txt    # the small example input from the puzzle statement
│   └── input.txt     # your real (large) input
└── day02/
    └── ...
```

## Running a day

From the workspace root:

```bash
go run ./day01 -part=1 -input=day01/sample.txt   # verify against the toy example
go run ./day01 -part=2 -input=day01/input.txt    # produce the real answer
```

Or with Make (defaults: `PART=1`, `INPUT=input.txt`):

```bash
make run DAY=01 INPUT=sample.txt
make run DAY=01 PART=2
```

Workflow per day: paste the sample into `sample.txt`, get part 1/2 printing
the known sample answers, then paste the real input into `input.txt` and run
for real. Flags: `-part` (1 or 2) and `-input` (path, default `input.txt`
relative to the day's directory — use `make run` or `cd dayNN` for that
default, or pass a root-relative path with `go run ./dayNN`).

## Starting a new day

```bash
make new DAY=02
```

This creates `day02/` with a copy of day01's `main.go` template and empty
`input.txt` / `sample.txt`. Then just replace the bodies of `part1`/`part2`.

## Sharing code between days

Any day can import the shared package:

```go
import "adventofcode-2026/shared"

lines, err := shared.ReadLines("input.txt")
```

Keep `shared` for genuinely generic utilities (input reading, grids,
number parsing, BFS/DP helpers...). Day-specific logic stays in that day's
`main.go` — that keeps each day a self-contained snapshot you can re-run
months later. Promote a helper into `shared` only once a second day needs it,
rather than guessing ahead.

Note on `shared.ReadLines`: it trims whitespace and **skips blank lines**,
which suits most days but loses information on days where a blank line is a
separator. For those, use `shared.ReadText` and split on blank lines yourself.

## Why this shape (vs. alternatives)

- **One `main.go` per day** — days are independent toy problems; nothing
  needs to be compiled or tested together. A mistake in day 7 can't break
  day 3, and each day freezes at its solved state.
- **Single module + `shared/` package** — shared code is a plain local
  import: no publishing, vendoring, or `replace` directives, and no
  external dependencies to manage (std-lib only).
- **Parts behind a `-part` flag** — one binary per day instead of juggling
  files or build tags; the sample/real split is just `-input`.

Alternatives worth knowing about: a single `main` with a day-switch and a
registry of `func(string) (part1, part2)` (fewer directories, but one big
build and every day must conform to the same signature — more overhead, not
less), and Go workspaces (`go.work`) spanning per-day modules (unnecessary
complexity when days share one module fine).
