.PHONY: refresh-catalog ci fmt fix vet lint proto proto-check test hooks client-proto client-check client-ci

# The Go packages that git tracks (the ones in the index too, so a file that is staged is checked): the
# checks that go through the packages take these, and not ./..., so a Go file that git ignores (in
# output/, say) is never checked.
GO_PACKAGES := $(shell git ls-files '*.go' | xargs -n1 dirname | sort -u | sed 's|^|./|')

# Everything the checks run, locally: format, go fix, vet, lint, the protocol files, and the tests with the race detector. A new
# check is a new target added to this list. The pre-commit hook runs this (see hooks).
ci: fmt fix vet lint proto-check test

fmt:
	@test -z "$$(gofmt -l server platform shared)" || { echo "gofmt needed on:"; gofmt -l server platform shared; exit 1; }

# Fails, and prints the patch, when go fix would change a file; apply it with: go fix ./...
fix:
	go fix -diff $(GO_PACKAGES)

vet:
	go vet $(GO_PACKAGES)

# Lines of at most 100 columns (lll, set in .golangci.yml); a tab counts as 4.
lint:
	golangci-lint run $(GO_PACKAGES)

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
	go test -race -count=1 $(GO_PACKAGES)

# Makes git run .githooks/ (the pre-commit hook runs make ci). Once for each clone.
hooks:
	git config core.hooksPath .githooks

# Makes the TypeScript of the protocol in client/src/proto from the .proto files, with the plugin
# that client/ installs (npm ci there first). Run it when a .proto file changes, and commit the
# result.
client-proto:
	buf generate --template buf.gen.client.yaml

# Fails when the TypeScript of the protocol in client/src/proto is not what buf generate makes.
client-check:
	@dir=$$(mktemp -d) && trap 'rm -rf "$$dir"' EXIT \
		&& buf generate --template buf.gen.client.yaml --output "$$dir" \
		&& diff -r "$$dir/client/src/proto" client/src/proto \
		|| { echo "the TypeScript of client/src/proto is out of date: run make client-proto"; exit 1; }

# What the client needs, apart from make ci (the Go code needs no Node): its packages, the check of
# its protocol code, its type check, its tests (one of them runs the real server, so Go builds it)
# and its build.
client-ci:
	cd client && npm ci
	$(MAKE) client-check
	cd client && npm run typecheck && npm test && npm run integration && npm run build

cleanup:
	rm -rf ./.tmp

run-server:
	go run ./server/cmd/game -dir ./.tmp/world-1 -world world/world-1.json -addr 127.0.0.1:8080 -environment development

# Writes the catalog of each medium of the world on the disk, for `npm run dev` to serve as the CDN
# would. It never puts anything on the CDN.
refresh-catalog:
	go run ./tools/worldpush -world world/world-1.json -local .tmp/world-catalog

run-client: refresh-catalog
	cd client && npm ci && npx vite --host 127.0.0.1 --port 5173

# Serves, on this machine only, a page that shows every picture, song and sound of the world with
# its key and what uses it, and every skill with its words, numbers, area, activity and rules,
# pictures and items: http://127.0.0.1:5180
review:
	go run ./tools/assetreview -world world/world-1.json

# Serves the same page, to look at each character: its actions, frame by frame, at any speed, and
# running over the ground at the speed of the game, to set the distance of a cycle of steps:
# http://127.0.0.1:5180/#characters
preview:
	@echo "characters: http://127.0.0.1:5180/#characters"
	go run ./tools/assetreview -world world/world-1.json
