default: build

build:
    go build -v -o ./build/aoc ./cmd/aoc

run: build
    ./build/aoc

test:
    go test -v ./...

