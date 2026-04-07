.PHONY: build clean

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

build:
	go build -ldflags "-X github.com/koddrio/kodo/cmd.Version=$(VERSION)" -o kodo .

clean:
	rm -f kodo
