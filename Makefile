.PHONY: build test lint clean run

build:
	go build ./...

test:
	go test ./... -v -race

lint:
	go vet ./...

run:
	go run ./cmd/minidb

clean:
	rm -f minidb.db minidb.wal
