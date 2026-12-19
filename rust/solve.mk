# Rust's solve targets, behind the root Makefile's verbs.

# cargo runs inside rust/: .cargo/config.toml and cooldown.toml are found from
# the working directory.
CARGO = cd rust && cargo

# scope: nothing = whole workspace, YEAR = one year, YEAR + DAY = one day.
rust_scope = $(if $(DAY),-p aoc$(YEAR) --bin day$(pad),$(if $(year_set),-p aoc$(YEAR),--workspace))
# --all-targets and --tests both override --bin rather than narrowing it. For one day,
# --profile test is what compiles the bin together with its own #[cfg(test)] module.
rust_lint_scope = $(rust_scope) $(if $(DAY),--profile test,--all-targets)

# Not adopted (yet): nursery is unstable, and the other three each cost more
# ceremony than they buy in a puzzle. Advisory - see the `lint-pedantic` target.
ADVISORY = -W clippy::nursery \
           -W clippy::arithmetic_side_effects \
           -W clippy::as_conversions \
           -W clippy::cast_precision_loss \
           -W clippy::cast_possible_truncation \
           -W clippy::cast_sign_loss

.PHONY: run-rust test-rust typecheck-rust lint-rust lint-pedantic-rust clean-rust

run-rust:
	$(CARGO) run --release $(rust_scope)

test-rust:
	$(CARGO) test $(rust_scope)

typecheck-rust:
	$(CARGO) check $(rust_lint_scope)

# Clippy levels live in [workspace.lints.clippy]; -D warnings is what catches
# the rest - rustc's own dead_code, unused_variables and friends.
lint-rust:
	$(CARGO) clippy $(rust_lint_scope) -- -D warnings

# Advisory only - it flags plenty that is fine in a puzzle. Mine it for
# candidates after a day lands; promote a rule by moving it into Cargo.toml.
lint-pedantic-rust:
	@echo 'pedantic: rust: running advisory clippy'
	$(CARGO) clippy $(rust_lint_scope) -- $(ADVISORY)

clean-rust:
	$(CARGO) clean
