# Advent of Code, solved by hand

**The AI is here to teach, not to solve.**

An agent can clear an [Advent of Code](https://adventofcode.com) puzzle in seconds, and I would
learn nothing. So this repo splits the work: I write every solution, and the agent does everything
that keeps me from writing it, then tutors me when I'm stuck.

**Mine:** the parse, the algorithm, the insight. **The agent's:** build files, harness, scaffolding,
git, lints, lookups.

## The skills

The interesting part isn't the solutions. It's how the agent is told to behave.

- [`tutor`](.agents/skills/tutor/SKILL.md): a study partner that helps me reach the answer without
  handing it over
- [`idiom-pass`](.agents/skills/idiom-pass/SKILL.md): turns each solved day into a lesson in writing
  the language well

## Three languages, one workflow

| Language | So far          | Held to                 |
| -------- | --------------- | ----------------------- |
| Rust     | 2023, days 1–18 | clippy pedantic, denied |
| Python   | 2025, days 1–12 | ruff, ty                |
| Go       | 2024, days 1–19 | go vet, golangci-lint   |

Every day has the same shape in all three: two parts, the puzzle's examples as tests, one input file
shared by any language that wants a go at it. A commit gate keeps the tree formatted and compiling.

Older years came from earlier repos of mine; the agent ported them to the shared harness.

## A day here

```sh
make day L=go YEAR=2026 DAY=3   # new files, and an empty inputs/y2026/day03.txt
                               # paste the input, then talk it through with the tutor
make test L=go YEAR=2026 DAY=3  # examples green?
                               # /idiom-pass
make run L=go YEAR=2026 DAY=3   # the answers
```

`L` is `rust`, `python` or `go`. `YEAR` and `DAY` have no defaults. `make check` / `make fmt` cover
the whole repo; `make help` lists the rest.

## Make it yours

You need Rust (rustup, stable), Go and [mise](https://mise.jdx.dev/getting-started.html), which
installs the other tools.

```sh
make deps && make hooks
```

The skills are plain Markdown, set up for [Claude Code](https://claude.com/claude-code): open the
repo, bring a puzzle, and the tutor takes it from there. [`AGENTS.md`](AGENTS.md) sets the rules of
the house, [`CONTEXT.md`](CONTEXT.md) the vocabulary.

Puzzle inputs stay out of git, as Advent of Code [asks](https://adventofcode.com/about). Bring your
own.

## License

[MIT](LICENSE). The puzzles and their examples belong to Advent of Code.
