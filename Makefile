.PHONY: build clean

GO := CGO_ENABLED=0 go
BINARY := mcp-pingpong

# Get version from git: tag, or tag+commits+hash if not on a tag
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-X main.Version=$(VERSION)"

build:
	$(GO) build $(LDFLAGS) -o $(BINARY) .

clean:
	rm -f $(BINARY)
