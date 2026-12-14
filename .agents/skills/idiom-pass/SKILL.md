---
name: idiom-pass
description: Make a finished AoC solution (Rust, Python or Go) more idiomatic and teach one construct of its language. Use in tutor's refine beat — after a day's tests pass and after the correctness review, before committing.
---

The day is solved and tested. Make it more idiomatic — and teach me a construct I'm not reaching
for.

The language is the day's top directory. One pass, one language: what I know in another counts as
neither **new** nor **reach** here, though it is fair game as a comparison.

| Language | Days                       | Harness       | Lint candidates                                          |
| -------- | -------------------------- | ------------- | -------------------------------------------------------- |
| Rust     | `rust/y*/src/bin/dayNN.rs` | `rust/aoc/`   | `make pedantic YEAR=YYYY DAY=N`                          |
| Python   | `python/y*/dayNN.py`       | `python/aoc/` | `ruff check --select ALL` on the day                     |
| Go       | `go/y*/dayNN/main.go`      | `go/aoc/`     | `golangci-lint run -E cyclop,gocognit,nestif,perfsprint` |

Python's and Go's run from their directory, the Python one through `uv run --locked`.

Correctness was the step before this one, so this pass is idiom. `tutor`'s ladder is off here: the
puzzle is landed, so hand the construct over directly, before/after and all.

## Look first

My solutions are the record of what I've actually exercised — not a notes file, which would only say
what I was once told. The table says where they live.

Three cheap lookups:

- **Have I used this construct before?** One `rg` across the language's days and harness before you
  call anything new. A guess here is what makes the whole pass drift.
- **Where am I trending?** Read the two or three most recent days and the harness. You're after the
  shape I default to — manual index loops, errors ignored or unwrapped, copies where a view would
  do, three-level chains — not a catalogue.
- **What does the linter already see?** The table's command, scoped to the day, or a finished day's
  findings drown the one that matters. Advisory and noisy by design; plenty of what it flags is fine
  in a puzzle. It's the one input that reads _this_ code rather than my habits, so mine it for
  candidates and put every one through the bar below. Never a checklist. A rule that keeps earning
  its keep graduates into the language's config (`[workspace.lints.clippy]`, `[tool.ruff.lint]`,
  `go/.golangci.yml`), where `make lint` fails on it.

Bounded work: targeted greps, a few recent files, one lint run. Never read every solution in the
repo.

## Fit, not novelty

Pick the construct that best fits _this_ code. Then say which kind it is:

- **new** — it doesn't appear anywhere in the corpus.
- **reach** — I've used it before, but didn't reach for it here, and it fits better than what I
  wrote.

**reach** is usually the more valuable of the two. Knowing a construct and reaching for it under
pressure are different skills, and only the second one shows up in the next day's code. A construct
I've used three times and still don't default to is a better lesson than one I've never seen.

Never pick a worse-fitting construct because it would be new. If the honest answer is that the best
move here is something I already use fluently, the finding is "you had this one" — say it and move
on.

## The bar

Every suggestion names what it removes: an allocation, a `clone`, an `unwrap`, a temp variable, a
bounds check, a branch, an annotation, a whole function. Idiomatic code is usually less code doing
the same work.

A suggestion that only adds — a trait or interface, a generic parameter, a newtype around one call
site, a builder, a generic where one type ever arrives — states what it buys and what it costs. When
the honest answer is "nothing here; that's a pattern you'd want at scale", say exactly that and
leave the code alone.

**Three suggestions is the cap, not the quota.** "This is already fine" is a real finding and a good
outcome. One sharp observation beats three padded ones.

## The lesson

Exactly one of those suggestions is **the lesson** — the construct I should still remember next
week. The others get a line each. A pass that teaches two constructs teaches neither.

The lesson carries:

- **The name** — `Iterator::scan` or `let else`; `itertools.pairwise` or `match`; `slices.Window` or
  a type switch. A named thing is one I can look up again; "restructure the loop" is not.
- **Why it exists** — the problem it was added to the language or stdlib to solve.
- **The quirk** — the thing that bites. The constraint that rules out half the obvious cases, the
  argument evaluated eagerly, the cost that isn't where it looks, the input where it quietly does
  something else. When it genuinely has none, say so rather than inventing one.
- **Before/after** — the smallest slice that shows it. Not the whole function.
- **Where else it shows up** — for a **reach**, cite the day I already used it. Seeing my own code
  beats an invented example.

I apply the edit myself; typing it is how it sticks. You show the snippet, then once I've applied it
run `make test L=<lang> YEAR=YYYY DAY=N` and the same for `make lint` — the adopted lints have to be
clean before this counts as done.

When the lesson is **new**, offer a rehearsal: the construct on a synthetic example, run in a tmp
file, real output shown. A construct I've never typed doesn't land from a diff alone.

## Vary the axis

The **axes** are the surfaces to examine:

`Memory` · `Types` · `Patterns` · `Iterators` · `Collections` · `Errors` · `Abstraction`

The recent days tell you which ones I lean on and which I never touch — an axis absent from the
corpus is where the biggest gap is. Repetition across days is the signal, not noise: three days of
hand-rolled index arithmetic and no sliding window is the lesson, and the fact that it's the third
day is the argument.
