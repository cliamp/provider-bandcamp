.PHONY: build test check install

build:
	cliamp plugins build .

test:
	go test ./...

check: test build
	cliamp plugins check bandcamp.wasm
	cliamp plugins test bandcamp.wasm

install: check
	cliamp plugins install ./bandcamp.wasm
