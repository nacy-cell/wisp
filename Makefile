GO                 ?= go
BUILD_DIR          := bin
BINARY             := wisp
HOTKEY_BINARY      := wisp-hotkey
HOTKEY_CGO_ENABLED := 1
LDFLAGS            := -s -w
CGO_ENABLED        ?= 0

export CGO_ENABLED

ifeq ($(OS),Windows_NT)
BINARY             := wisp.exe
HOTKEY_BINARY      := wisp-hotkey.exe
HOTKEY_CGO_ENABLED := 0
endif

.PHONY: all build hotkey test clean

all: build

build:
	$(GO) build -trimpath -ldflags="$(LDFLAGS)" -o $(BUILD_DIR)/$(BINARY) ./cmd/wisp

# Optional v0.4 daemon. Windows is pure Go; macOS/Linux need cgo
# (Linux also needs libX11 headers).
hotkey:
	CGO_ENABLED=$(HOTKEY_CGO_ENABLED) $(GO) build -trimpath -ldflags="$(LDFLAGS)" -o $(BUILD_DIR)/$(HOTKEY_BINARY) ./cmd/wisp-hotkey

test:
	$(GO) test ./...

clean:
	rm -rf $(BUILD_DIR)