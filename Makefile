BIN     ?= bin
PREFIX  ?= $(HOME)/.local
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X github.com/schorsch3000/Niimbl/internal/cli.Version=$(VERSION)
CMDS    := niimbl niimbl-qr niimbl-text niimbl-image

.PHONY: all build test vet install clean

all: build

build:
	@mkdir -p $(BIN)
	@for c in $(CMDS); do go build -trimpath -ldflags '$(LDFLAGS)' -o $(BIN)/$$c ./cmd/$$c || exit 1; done

test:
	go test ./...

vet:
	go vet ./...

install: build
	@mkdir -p $(PREFIX)/bin
	@for c in $(CMDS); do install -m 755 $(BIN)/$$c $(PREFIX)/bin/$$c; done

clean:
	rm -rf $(BIN)
