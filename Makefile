# Root Makefile for deepsick
APP_NAME := deepsick
VERSION := v0.5.1
APK_PATH := app/build/deepsick.apk
DIST_PATH := dist/deepsick-0.1.0.apk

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

release: apk
	@echo 'Updating wta.yaml version...'
	@python3 -c "import re; f=open('app/wta.yaml'); s=f.read(); s=re.sub(r'version:.*', 'version: ' + '$(VERSION)'.replace('v',''), s); f=open('app/wta.yaml','w').write(s)"
	@if [ ! -f $(APK_PATH) ]; then \
		echo "Error: $(APK_PATH) not found. Run 'make apk' first."; \
		exit 1; \
	fi
	@echo "Creating GitHub release $(VERSION)..."
	gh release create $(VERSION) $(APK_PATH) \
		--title "deepsick $(VERSION)" \
		--notes "DeepSeek bridge (V22): DOM tap, hidden WebView, clean SSE parser." \
		|| echo "Release already exists or failed. Use 'gh release edit $(VERSION)' to update."

clean:
	cd app && make clean
