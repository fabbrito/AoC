# Python's solve targets, behind the root Makefile's verbs.

PY = cd python && uv run --locked

# A year is y<year> in every language: a Python module name can't start with a
# digit.
# scope: nothing = every year, YEAR = one year, YEAR + DAY = one day.
py_scope = $(if $(DAY),y$(YEAR)/day$(pad).py y$(YEAR)/test_day$(pad).py,$(if $(year_set),y$(YEAR),.))
py_tests = $(if $(DAY),y$(YEAR)/test_day$(pad).py,$(py_scope))

.PHONY: run-python test-python typecheck-python lint-python lint-pedantic-python clean-python

run-python:
	$(PY) python y$(YEAR)/day$(pad).py

test-python:
	$(PY) pytest $(py_tests)

typecheck-python:
	$(PY) ty check $(py_scope)

lint-python:
	$(PY) ruff check $(py_scope)

lint-pedantic-python:
	@if [[ -n '$(L)' ]]; then \
		echo 'pedantic: python: no pedantic lints configured' >&2; exit 1; fi
	@echo 'pedantic: python: no pedantic lints configured (skipped)'

clean-python:
	shopt -s globstar nullglob && \
		rm -rf python/.pytest_cache python/.ruff_cache python/**/__pycache__
