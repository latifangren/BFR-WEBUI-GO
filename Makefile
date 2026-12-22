.PHONY: all release build-full build-nomodem frontend-full frontend-nomodem audit test clean check-android-ndk

VERSION ?= $(shell grep '^version=' module/module.prop | cut -d= -f2)
ifeq ($(VERSION),)
  VERSION := v1.2.9
endif

GOOS ?= android
GOARCH ?= arm64
CGO_ENABLED ?= 1
ANDROID_API ?= 21
ANDROID_NDK_VERSION ?= 27.0.12077973
ANDROID_NDK_ROOT ?= $(ANDROID_NDK_HOME)
ifeq ($(strip $(ANDROID_NDK_ROOT)),)
ifneq ($(strip $(ANDROID_SDK_ROOT)),)
ANDROID_NDK_ROOT := $(ANDROID_SDK_ROOT)/ndk/$(ANDROID_NDK_VERSION)
else ifneq ($(strip $(ANDROID_HOME)),)
ANDROID_NDK_ROOT := $(ANDROID_HOME)/ndk/$(ANDROID_NDK_VERSION)
else
ANDROID_NDK_ROOT := /missing-android-ndk
endif
endif
ANDROID_NDK_HOST_TAG ?= $(if $(filter Darwin,$(shell uname -s)),darwin-x86_64,linux-x86_64)
ANDROID_CC ?= $(ANDROID_NDK_ROOT)/toolchains/llvm/prebuilt/$(ANDROID_NDK_HOST_TAG)/bin/aarch64-linux-android$(ANDROID_API)-clang

ZIP_FULL := BFR-WEBUI-Magisk-$(VERSION).zip
ZIP_NOMODEM := BFR-WEBUI-Magisk-$(VERSION)-nomodem.zip

all: release

release: $(ZIP_FULL) $(ZIP_NOMODEM)
	@echo "========================================================"
	@echo " Release Packages Built Successfully:"
	@echo "   1. $(ZIP_FULL)"
	@echo "   2. $(ZIP_NOMODEM)"
	@echo "========================================================"

check-android-ndk:
	@test -x "$(ANDROID_CC)" || { echo "Android NDK compiler not found: $(ANDROID_CC)" >&2; echo "Set ANDROID_NDK_HOME or ANDROID_SDK_ROOT" >&2; exit 1; }

$(ZIP_FULL): frontend-full check-android-ndk
	@echo "--> Compiling Full Android ARM64 binary..."
	@mkdir -p .tmp/pkg-full
	GOOS=$(GOOS) GOARCH=$(GOARCH) CGO_ENABLED=$(CGO_ENABLED) CC="$(ANDROID_CC)" go build -ldflags="-s -w" -o .tmp/pkg-full/webui .
	@echo "--> Staging Full Magisk package files..."
	@cp -f module/customize.sh module/module.prop module/service.sh module/system.prop module/update.json module/env.example module/uninstall.sh .tmp/pkg-full/
	@cp -rf module/META-INF module/bin .tmp/pkg-full/
	@echo "--> Packaging $(ZIP_FULL)..."
	@rm -f $(ZIP_FULL)
	@(cd .tmp/pkg-full && zip -r ../../$(ZIP_FULL) META-INF customize.sh module.prop service.sh system.prop update.json env.example uninstall.sh bin webui)
	@rm -rf .tmp/pkg-full

$(ZIP_NOMODEM): frontend-nomodem check-android-ndk
	@echo "--> Compiling Clean No-Modem Android ARM64 binary..."
	@mkdir -p .tmp/pkg-nomodem
	GOOS=$(GOOS) GOARCH=$(GOARCH) CGO_ENABLED=$(CGO_ENABLED) CC="$(ANDROID_CC)" go build -tags nomodem -ldflags="-s -w" -o .tmp/pkg-nomodem/webui .
	@echo "--> Running zero-leak forensic audit..."
	@python3 scripts/audit_nomodem.py .tmp/pkg-nomodem/webui || python scripts/audit_nomodem.py .tmp/pkg-nomodem/webui
	@echo "--> Staging Clean No-Modem Magisk package files..."
	@cp -f module/customize.sh module/module.prop module/service.sh module/system.prop module/update.json module/env.example module/uninstall.sh .tmp/pkg-nomodem/
	@cp -rf module/META-INF module/bin .tmp/pkg-nomodem/
	@rm -f .tmp/pkg-nomodem/bin/band_manager.dex .tmp/pkg-nomodem/bin/sim_switcher.dex
	@echo "--> Packaging $(ZIP_NOMODEM)..."
	@rm -f $(ZIP_NOMODEM)
	@(cd .tmp/pkg-nomodem && zip -r ../../$(ZIP_NOMODEM) META-INF customize.sh module.prop service.sh system.prop update.json env.example uninstall.sh bin webui)
	@rm -rf .tmp/pkg-nomodem

frontend-full:
	@echo "--> Preparing Full Modem frontend assets..."
	@(cd frontend && bun run build)

frontend-nomodem:
	@echo "--> Preparing Clean No-Modem frontend assets..."
	@(cd frontend && VITE_HAS_VENDOR_MODEM=false bun run build)

test:
	@echo "--> Running unit tests (Full & No-Modem)..."
	go test -v ./...
	go test -v -tags nomodem ./...

clean:
	@echo "--> Cleaning build artifacts..."
	@rm -rf .tmp/pkg-full .tmp/pkg-nomodem .tmp/webui* $(ZIP_FULL) $(ZIP_NOMODEM)
