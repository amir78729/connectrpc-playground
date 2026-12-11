.PHONY: tools generate dev test

# Pinned versions used by buf.gen.yaml. Keep these in sync with README.md.
tools:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12
	go install connectrpc.com/connect/v2/cmd/protoc-gen-connect-go@v2.2.0

generate:
	buf lint contracts
	pnpm generate

dev:
	pnpm dev

test:
	pnpm test
