# Go lane, this repo's own: go.yml's commands over all of go/. No module deps,
# so nothing to bump past mise's pins.
check::
	cd go && out=$$(gofmt -l .) && { [[ -z $$out ]] || { echo "gofmt: $$out" >&2; exit 1; }; }
	cd go && go vet ./...

fmt::
	cd go && gofmt -w .
