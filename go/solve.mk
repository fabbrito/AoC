# Go's solve targets, behind the root Makefile's verbs.

GO = cd go &&

# scope: nothing = the module, YEAR = one year, YEAR + DAY = one day.
go_scope = $(if $(DAY),./$(YEAR)/day$(pad),$(if $(year_set),./$(YEAR)/...,./...))

.PHONY: run-go test-go typecheck-go lint-go clean-go

run-go:
	$(GO) go run ./$(YEAR)/day$(pad)

test-go:
	$(GO) go test $(go_scope)

typecheck-go:
	$(GO) go vet $(go_scope)

lint-go:
	$(GO) golangci-lint run $(go_scope)

clean-go:
	$(GO) go clean ./...
