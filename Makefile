# Recipes are bash with -uo pipefail: base.mk sets SHELL and .SHELLFLAGS.
# The gate's lanes are .config/make/; each language's solve targets are its
# own solve.mk, and the verbs below dispatch to them.

include .config/make/base.mk
include .config/make/shell.mk
include .config/make/dprint.mk
include .config/make/rust.mk
include .config/make/python.mk
include .config/make/go.mk

# base.mk's upgrade stops at check; a bump here must pass the tests too.
upgrade: $(if $(APPLY),test)

.DEFAULT_GOAL := help # base.mk defines `deps` first

LANGS = rust python go

# L, not LANG: that one is the locale's. No language or year default: a day
# command names both, and any scope flag names the language it narrows.
L ?=
YEAR ?=
DAY ?=

ifneq ($(strip $(L)),)
ifeq ($(filter $(strip $(L)),$(LANGS)),)
$(error unknown L=$(L): one of $(LANGS))
endif
endif

# Checked as the Makefile is read: a bad YEAR or DAY must not reach a recipe.
ifneq ($(strip $(YEAR)),)
ifneq ($(shell [[ '$(YEAR)' =~ ^20[0-9]{2}$$ ]] && echo ok),ok)
$(error YEAR must be 20xx, got $(YEAR))
endif
endif

ifneq ($(strip $(DAY)),)
ifneq ($(shell [[ '$(DAY)' =~ ^0?([1-9]|1[0-9]|2[0-5])$$ ]] && echo ok),ok)
$(error DAY must be 1-25, got $(DAY))
endif
endif

# printf reads 08 and 09 as bad octal, so strip a leading zero before padding.
pad = $(shell printf '%02d' $(patsubst 0%,%,$(strip $(DAY))))

lang_set = $(if $(strip $(L)),1,)
year_set = $(if $(strip $(YEAR)),1,)
day_set = $(if $(strip $(DAY)),1,)

# Nothing passed is every language; a set scope flag selects one. Missing
# language/year is caught by need-selection, not parse time: clean and the
# whole-tree targets ignore scope flags.
selected = $(if $(lang_set),$(L),$(LANGS))

include rust/solve.mk python/solve.mk go/solve.mk

.PHONY: help need-selection need-lang need-year need-day day run test typecheck lint lint-pedantic clean

define HELP_AWK
BEGIN {
	FS = ":.*##"
	printf "\nUsage: make \033[1m<target>\033[0m [L=rust|python|go] [YEAR=yyyy] [DAY=n]\n"
	printf "       scope: nothing = all languages/years; L with YEAR/DAY narrows; no defaults\n"
}
/^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) }
/^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-22s\033[0m %s\n", $$1, $$2 }
endef
export HELP_AWK

##@ Help

help: ## show this help
	@awk "$$HELP_AWK" $(MAKEFILE_LIST)

need-selection:
	@if [[ -z '$(L)' && (-n '$(YEAR)' || -n '$(DAY)') ]]; then \
		echo 'set L=<rust|python|go>' >&2; exit 1; fi
	@if [[ -n '$(DAY)' && -z '$(YEAR)' ]]; then \
		echo 'set YEAR=<yyyy>' >&2; exit 1; fi

need-lang:
	@[[ -n '$(L)' ]] || { echo 'set L=<rust|python|go>' >&2; exit 1; }

need-year:
	@[[ -n '$(YEAR)' ]] || { echo 'set YEAR=<yyyy>' >&2; exit 1; }

need-day:
	@[[ -n '$(DAY)' ]] || { echo 'set DAY=<n>' >&2; exit 1; }

##@ Solve

day: need-lang need-year need-day ## scaffold a day - L, YEAR, DAY required
	scripts/new-day.sh $(L) $(YEAR) $(DAY)

run: need-lang need-year need-day $(if $(L),run-$(L)) ## run one day, optimised - L, YEAR, DAY required

test: need-selection $(addprefix test-,$(selected)) ## tests - by hand, never in the gate

##@ Quality

typecheck: need-selection $(addprefix typecheck-,$(selected)) ## types only, no lints

lint: need-selection $(addprefix lint-,$(selected)) ## each language's linters

lint-pedantic: need-selection $(addprefix lint-pedantic-,$(selected)) ## advisory lints, status per language

clean: $(addprefix clean-,$(LANGS)) ## drop build output and caches, all languages
