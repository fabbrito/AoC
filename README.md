# Advent of Code

One directory per language; puzzle inputs shared. Year directories are `y<year>`; `YEAR=` takes the
bare number.

```
inputs/y2026/day01.txt    # puzzle input (gitignored), one for all languages
rust/                     # Cargo workspace, one crate per year
  y2026/src/bin/day01.rs
python/                   # uv project
  y2026/day01.py          # + test_day01.py; a package, so tests can import it
go/                       # one module
  y2026/day01/main.go     # + main_test.go
<lang>/aoc/               # harness: input, both parts, shared helpers
<lang>/templates/         # a new day's files
<lang>/solve.mk           # run, test, lint behind the root Makefile
scripts/new-day.sh
.agents/skills/           # tutor, idiom-pass
.config/                  # the gate: a lane per language in make/ and lefthook/
```

How agents work here: `AGENTS.md`. Terms: `CONTEXT.md`.

## Setup

System requirements: Rust (rustup, stable), Go (`mise use -g go`) and
[mise](https://mise.jdx.dev/getting-started.html), which pins every other tool, uv included; `make`
fails without it.

```sh
make deps && make hooks   # once per clone; make deps again after a bump
```

## Usage

`L` (language, rust by default), `YEAR` (2026 by default), `DAY`.

```sh
make day DAY=2            # scaffold the day and inputs/y2026/day02.txt
make run L=python DAY=2
make test                 # every language
make test L=rust          # one language
make test YEAR=2023       # one year, rust
make lint                 # the commit gate lanes, then each language's lints
make typecheck            # types only
make pedantic             # rust: advisory lints
make clean L=rust         # one language's build output and caches
make check                # the gate over the whole tree
make fmt                  # the lanes' fixers - writes
make upgrade              # bump pins and deps, then fmt, check, test
```

Paste the puzzle input into `inputs/y<year>/dayNN.txt`.

`make day` also starts a new year, in any language.
