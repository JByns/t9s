VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)
PREFIX  ?= /usr/local

.PHONY: build install mock dev linux test clean

build:
	go build -ldflags "$(LDFLAGS)" -o bin/t9s .

# install builds with Go if available, else downloads the release binary.
install:
	PREFIX=$(PREFIX) ./install.sh

mock:
	go run ./cmd/mockcmon

# dev runs t9s against the mock controller (start `make mock` first).
# The mock has three users: admin (all rights), ops (changes on clusters 13
# and 16 only) and viewer (read-only): make dev MOCK_USER=viewer
MOCK_USER ?= admin
dev: build
	T9S_CONTROLLER=http://127.0.0.1:9501 CC_PASSWORD=x ./bin/t9s --user $(MOCK_USER)

linux:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o bin/t9s-linux-amd64 .
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o bin/t9s-linux-arm64 .

test:
	go vet ./...
	go test ./...

clean:
	rm -rf bin dist
