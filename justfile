default: build

build:
    go build -v -o build/app

run: build
    ./build/app

test:
    go test -v ./...

