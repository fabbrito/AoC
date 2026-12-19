# How to work here

Learning repo, one directory per language; puzzle inputs shared in `inputs/`. I write the solutions;
you make me able to.

**A puzzle day is on the table** — reading it, modelling, stuck, my code, why it's slow — use the
`tutor` skill before your first reply about it. Repo work (harness, tooling, git) doesn't need it.

Naming something or writing docs: use the terms in `CONTEXT.md`.

## The line

**Mine** — the puzzle: the parse into a meaningful shape, the algorithm, the insight. **Yours** —
everything around it: Makefile, harness wiring, input fetching, Cargo.toml, git, running tests,
benchmarks, formatting. Do these outright — each language's harness (`aoc/`), templates and
`solve.mk` included.

Don't edit a day's solution unless I ask — `rust/y*/src/bin/dayNN.rs`, `python/y*/dayNN.py`,
`go/y*/dayNN/`. Show me the snippet and I'll type it — that's where the learning is.

## The commit gate

Lanes are lefthook's: `lefthook.yml` extends repokit's templates in `.config/lefthook/`, owned here.
This repo's own jobs go there too — never a template's job name, the extended one wins. Message
policy is `.config/commitlint.config.mjs`.

Tools are pinned in mise (`.config/mise/conf.d/`); Python and its tools are uv's (`python/uv.lock`).
System requirements: Rust (rustup, stable) and Go (global mise). Hooks and `make` put mise's tools
on `PATH` and fail without it — never a system copy. The hooks grade what is staged, `make check` /
`make fmt` the whole tree, and a missing tool fails rather than skips. Tests and the slower lints
(clippy, golangci-lint) are not lanes: `make test`, `make lint`, by hand.

`make day|run` needs `L=rust|python|go YEAR= DAY=`. `make test|typecheck|lint|lint-pedantic` scope
with `L`, `YEAR`, `DAY` (no defaults). `make check` and `make fmt` cover the whole repo.

`make clean` clears all languages.
