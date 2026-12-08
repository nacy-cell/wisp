GO        ?= go
BUILD_DIR := bin
BINARY    := wisp
LDFLAGS   := -s -w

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