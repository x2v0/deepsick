# Makefile for deepsick (generated from goshell-android template).
APP         := deepsick
PKG         := x2v0.deepsick
PKG_PATH    := x2v0/deepsick
MODULE      := github.com/x2v0/deepsick
PORT        := 8333

GO_SHELL    := shell/go
GO_APP      := go

GOOS        ?= android
GOARCH      ?= arm64
ANDROID_ABI ?= arm64-v8a

DIST        := dist
BUILD       := build
JNI         := android/app/src/main/jniLibs/$(ANDROID_ABI)

.PHONY: all build so apk install clean tidy

all: apk

tidy:
	cd $(GO_SHELL) && go mod tidy
	cd $(GO_APP) && go mod tidy

build:
	mkdir -p $(DIST)
	cd $(GO_APP) && CGO_ENABLED=0 GOOS=$(GOOS) GOARCH=$(GOARCH) \
		go build -trimpath -ldflags="-s -w -checklinkname=0" -o ../$(DIST)/$(APP) ./cmd/core

so: build
	mkdir -p $(JNI)
	cp $(DIST)/$(APP) $(JNI)/lib$(APP)-server.so
	chmod +x $(JNI)/lib$(APP)-server.so

apk: so
	wta build -c wta.yaml -out $(BUILD)/$(APP).apk

install: apk
	termux-open $(BUILD)/$(APP).apk

clean:
	rm -rf $(DIST) $(BUILD) $(JNI)
