.PHONY: test test-ts test-go test-rust test-learn

test: test-ts test-go test-rust test-learn ## Check everything

test-ts:
	cd ts && bun install --frozen-lockfile && bun run typecheck && bun test && bun run build

test-go:
	cd go && test -z "$$(gofmt -l .)" && go vet ./... && go test ./...

test-rust:
	cd rust && cargo fmt --check && cargo clippy --all-targets --locked -- -D warnings && cargo test --release --locked

# The exercises fail until they are solved, so this checks the answers, and that every program runs.
test-learn:
	cd learn && test -z "$$(gofmt -l .)" && go vet ./... && go vet -tags answer ./... && go test -tags answer ./...
	cd learn && for chapter in [0-9]*; do go run ./$$chapter > /dev/null || exit 1; done
