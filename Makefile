# Root Makefile for deepsick
APP_NAME := deepsick
VERSION := v0.6.0
APK_PATH := app/build/deepsick.apk
DIST_PATH := dist/deepsick-$(VERSION).apk

.PHONY: all apk install dist release clean

all: apk

apk:
	cd app && make apk

install: apk
	termux-open app/build/deepsick.apk

dist: apk
	@mkdir -p dist
	cp $(APK_PATH) $(DIST_PATH)
	@echo "dist: $(DIST_PATH)"
	termux-open $(DIST_PATH)

release:
	@echo "Bumping version to $(VERSION)..."
	@python3 scripts/bump_version.py $(VERSION)
	$(MAKE) apk
	@if [ ! -f $(APK_PATH) ]; then \
		echo "Error: $(APK_PATH) not found."; \
		exit 1; \
	fi
	@echo "Creating GitHub release $(VERSION)..."
	gh release create $(VERSION) $(APK_PATH) \
		--title "deepsick $(VERSION)" \
		--notes "DeepSeek bridge (V23): semantic button search, clean logs, /api/logs." \
		|| echo "Release already exists or failed."

clean:
	cd app && make clean
