# Go lane, this repo's own: go.yml's commands over all of go/. No module deps,
# so nothing to bump past mise's pins.
check::
	@cd go && out=$$(gofmt -l .) && \
		if [[ -n $$out ]]; then echo "gofmt: $$out" >&2; exit 1; fi
	cd go && go vet ./...

fmt::
	cd go && gofmt -w .
