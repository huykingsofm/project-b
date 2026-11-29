.PHONY: ci fmt fix vet lint proto proto-check test hooks

# Everything the checks run, locally: format, go fix, vet, lint, the protocol files, and the tests with the race detector. A new
# check is a new target added to this list. The pre-commit hook runs this (see hooks).
ci: fmt fix vet lint proto-check test

fmt:
	@test -z "$$(gofmt -l server platform shared)" || { echo "gofmt needed on:"; gofmt -l server platform shared; exit 1; }

# Fails, and prints the patch, when go fix would change a file; apply it with: go fix ./...
fix:
	go fix -diff ./...

vet:
	go vet ./...

# Lines of at most 100 columns (lll, set in .golangci.yml); a tab counts as 4.
lint:
	golangci-lint run ./...

# Makes the Go code of the protocol in proto/ from the .proto files there. Run it when a .proto
# file changes, and commit the result.
proto:
	buf generate

# Fails when a .proto file breaks a rule of buf lint, or when the Go code in proto/ is not what
# buf generate makes of the .proto files.
proto-check:
	buf lint
	@dir=$$(mktemp -d) && trap 'rm -rf "$$dir"' EXIT \
		&& buf generate --output "$$dir" && diff -r -x '*.proto' "$$dir/proto" proto \
		|| { echo "the Go code of proto/ is out of date: run make proto"; exit 1; }

test:
	go test -race -count=1 ./...

# Makes git run .githooks/ (the pre-commit hook runs make ci). Once for each clone.
hooks:
	git config core.hooksPath .githooks
