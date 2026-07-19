.PHONY: init clean build run lint format test help fuzz

init:
	go mod tidy

clean:
	rm -rf .gitignore go.sum

build install: init
	GOOS=linux CC=gcc GOARCH=x86_64 CGO_ENABLED=0 	CGO_LDFLAGS="-s"		go build -o obsidian-linker github.com/obsidian-linker/obsidian-linker

run: 
	./obsidian-linker

lint:
	gofmt -l .

format:
	gofmt -w . -e

test:
	go test ./pkg/... -v

fuzz:
	go test -run='FuzzFindLinksCore' -fuzztime=5s ./pkg/
	go test -run='FuzzFindLinksConfig' -fuzztime=5s ./pkg/
	go test -run='FuzzScan' -fuzztime=5s ./pkg/
	go test -run='FuzzReportString' -fuzztime=5s ./pkg/
	go test -run='FuzzReportAddFile' -fuzztime=5s ./pkg/
	go test -run='FuzzReportAddMapping' -fuzztime=5s ./pkg/
	go test -run='FuzzDefaultConfig' -fuzztime=5s ./pkg/
