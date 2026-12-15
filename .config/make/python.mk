# Python lane, this repo's own: python.yml's commands over all of python/.
# uv is the machine's; Python, ruff and ty are uv.lock's. --locked fails on
# a stale lock instead of rewriting it.

# mise exec: PATH was read before mise install.
deps::
	cd python && mise exec -- uv sync --locked

check::
	cd python && uv run --locked ruff format --check .
	cd python && uv run --locked ruff check .
	cd python && uv run --locked ty check

fmt::
	cd python && uv run --locked ruff format .
	cd python && uv run --locked ruff check --fix .

# The lock moves, pyproject.toml's floors stay. The day is pyproject.toml's:
# [tool.uv] exclude-newer = "1 day" - uv holds a younger release.
.PHONY: bump-python preview-python

bump: bump-python

preview: preview-python

bump-python:
	cd python && uv sync --upgrade

preview-python:
	cd python && uv lock --upgrade --dry-run
