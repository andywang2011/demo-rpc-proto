# Tool versions are pinned; nothing needs to be installed but Go.
BUF := GOWORK=off go run github.com/bufbuild/buf/cmd/buf@v1.76.0
# Breaking changes are checked against this git ref (the last release).
BREAKING_AGAINST ?= .git\#tag=$(shell git describe --tags --abbrev=0 2>/dev/null)

.PHONY: generate lint format breaking check check-generated deps

deps:      ## refresh buf.lock (protovalidate)
	$(BUF) dep update

generate:  ## regenerate *.pb.go
	$(BUF) generate

lint:
	$(BUF) lint

format:
	$(BUF) format -w

breaking:  ## no breaking change against the last release tag
	$(BUF) breaking --against '$(BREAKING_AGAINST)'

# Gate: format, lint, generated code up to date, Go builds.
check: lint
	$(BUF) format --diff --exit-code
	$(MAKE) check-generated
	GOWORK=off go build ./...
	GOWORK=off go test ./...

# The *.pb.go files match what the .proto files generate. It regenerates in
# place, so after a failure the files are already up to date: review and
# commit them. Every *.pb.go must also have its .proto.
PBHASH = find . -name '*.pb.go' -exec shasum {} + | sort
check-generated:
	@before="$$($(PBHASH))"; $(BUF) generate; after="$$($(PBHASH))"; \
	if [ "$$before" != "$$after" ]; then echo "generated code was stale; regenerated: review and commit"; exit 1; fi
	@for f in $$(find . -name '*.pb.go'); do \
		p="$${f%_grpc.pb.go}"; p="$${p%.pb.go}.proto"; \
		[ -f "$$p" ] || { echo "orphan: $$f"; exit 1; }; \
	done
