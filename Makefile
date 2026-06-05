.PHONY: init clean build run lint format test help

init:
	go mod tidy

clean:
	rm -rf .gitignore go.sum

build install: init
	GOOS=linux CC=gcc GOARCH=x86_64 CGO_ENABLED=0 	CGO_LDFLAGS="-s"		go build -o obsidian-linker github.com/obsidian-linker/obsidian-linker/v1/cli

run: 
	./obsidian-linker

lint:
	gofmt -l .

format:
	gofmt -w . -e

test: 
	go test ./pkg/... -v

help:
	@echo "Usage:"
	@echo "  make init         - Initialize project"
	@echo "  make build        - Build Linux binary"
	@echo "  make install      - Install to current dir (same as build)"
	@echo "  make run          - Run the tool (--apply for changes)"
	@echo "  make lint         - Check formatting"
	@echo "  make help         - Show this help message"

docs:
	gofmt -s -l . -e | tail -1
