# Python lane, this repo's own: python.yml's commands over all of python/.
# ruff and ty come from uv.lock; --locked fails on a stale lock instead of
# rewriting it.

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

# The day's cooldown is pyproject.toml's exclude-newer.
.PHONY: bump-uv

bump: bump-uv

bump-uv:
	cd python && uv sync --upgrade
