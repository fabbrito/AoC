# Python's solve targets, behind the root Makefile's verbs.

PY = cd python && uv run --locked

# scope: nothing = every year, YEAR = one year, YEAR + DAY = one day.
py_scope = $(if $(DAY),$(YEAR)/day$(pad).py,$(if $(year_set),$(YEAR),.))

.PHONY: run-python test-python typecheck-python lint-python clean-python

run-python:
	$(PY) python $(YEAR)/day$(pad).py

test-python:
	$(PY) pytest $(py_scope)

typecheck-python:
	$(PY) ty check $(py_scope)

# Nothing past the gate's ruff.
lint-python: ;

clean-python:
	shopt -s globstar nullglob; rm -rf python/.pytest_cache python/.ruff_cache python/**/__pycache__
