BIN     ?= bin
PREFIX  ?= $(HOME)/.local
XDG_DATA_HOME ?= $(HOME)/.local/share
# niimbl searches this directory for plugins
PLUGINDIR ?= $(XDG_DATA_HOME)/niimbl/plugins
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X github.com/schorsch3000/Niimbl/internal/cli.Version=$(VERSION)
PLUGINS := niimbl-qr niimbl-text niimbl-image
CMDS    := niimbl $(PLUGINS)

.PHONY: all build test vet install uninstall clean

all: build

build:
	@mkdir -p $(BIN)
	@for c in $(CMDS); do go build -trimpath -ldflags '$(LDFLAGS)' -o $(BIN)/$$c ./cmd/$$c || exit 1; done

test:
	go test ./...

vet:
	go vet ./...

# niimbl goes to $(PREFIX)/bin, plugins to the plugin directory
install: build
	@mkdir -p $(PREFIX)/bin $(PLUGINDIR)
	install -m 755 $(BIN)/niimbl $(PREFIX)/bin/niimbl
	@for c in $(PLUGINS); do echo install -m 755 $(BIN)/$$c $(PLUGINDIR)/$$c; install -m 755 $(BIN)/$$c $(PLUGINDIR)/$$c; done

uninstall:
	rm -f $(PREFIX)/bin/niimbl
	rm -f $(addprefix $(PLUGINDIR)/,$(PLUGINS))

clean:
	rm -rf $(BIN)
