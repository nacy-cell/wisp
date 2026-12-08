GO          ?= go
BUILD_DIR   := bin
BINARY      := wisp
LDFLAGS     := -s -w
CGO_ENABLED ?= 0

export CGO_ENABLED

ifeq ($(OS),Windows_NT)
BINARY := wisp.exe
endif

.PHONY: all build test clean

all: build

build:
	$(GO) build -trimpath -ldflags="$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY) ./cmd/wisp

test:
	$(GO) test ./...

clean:
	rm -rf $(BUILD_DIR)