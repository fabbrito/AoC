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

# L, not LANG: that one is the locale's.
L ?= rust
YEAR ?= 2026
DAY ?=

ifeq ($(filter $(L),$(LANGS)),)
$(error unknown L=$(L): one of $(LANGS))
endif

# Checked as the Makefile is read: a bad DAY must not reach any recipe.
ifneq ($(DAY),)
ifneq ($(shell [[ '$(DAY)' =~ ^0?([1-9]|1[0-9]|2[0-5])$$ ]] && echo ok),ok)
$(error DAY must be 1-25, got $(DAY))
endif
endif

# printf reads 08 and 09 as bad octal, so strip a leading zero before padding.
pad = $(shell printf '%02d' $(patsubst 0%,%,$(DAY)))

# Only what was passed narrows: the ?= defaults above must not count.
given = $(filter command line environment,$(origin $(1)))
year_set = $(call given,YEAR)
# Nothing passed is every language; L, YEAR or DAY is one, rust unless L.
selected = $(if $(call given,L)$(year_set)$(DAY),$(L),$(LANGS))

include rust/solve.mk python/solve.mk go/solve.mk

.PHONY: help need-day day run test typecheck lint clean

define HELP_AWK
BEGIN {
	FS = ":.*##"
	printf "\nUsage: make \033[1m<target>\033[0m [L=rust|python|go] [YEAR=yyyy] [DAY=n]\n"
	printf "       scope: nothing = everything; YEAR, DAY narrow one language (rust unless L)\n"
}
/^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) }
/^[a-zA-Z_-]+:.*?##/ { printf "  \033[36m%-22s\033[0m %s\n", $$1, $$2 }
endef
export HELP_AWK

##@ Help

help: ## show this help
	@awk "$$HELP_AWK" $(MAKEFILE_LIST)

need-day:
	@test -n '$(DAY)' || { echo 'set DAY=<n>' >&2; exit 1; }

##@ Solve

day: need-day ## scaffold a day - DAY required
	scripts/new-day.sh $(L) $(YEAR) $(DAY)

run: need-day run-$(L) ## run one day, optimised - DAY required

test: $(addprefix test-,$(selected)) ## tests - by hand, never in the gate

##@ Quality

typecheck: $(addprefix typecheck-,$(selected)) ## types only, no lints

# Not a lane: too slow to sit between you and a commit, so it rides here,
# after the gate.
lint: check $(addprefix lint-,$(selected)) ## the gate's lanes, then each language's lints

clean: $(addprefix clean-,$(selected)) ## drop build output and caches
