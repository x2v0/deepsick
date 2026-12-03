# Глобальный Makefile для deepsick.
# Делегирует в app/ и bridge/ — не заменяет их (#14, #18).
# Табы в рецептах обязательны — правило #21 (исключение по определению).

.PHONY: all app dist bridge test tidy clean help

# По умолчанию — help, чтобы случайный `make` не собирал всё.
# Каталог финальных сборок (не промежуточные стадии wta).
DIST_DIR := dist

# VERSION — из app/wta.yaml. Без regexp (#2):
# ищем строку с 'versionName:' и берём последнее слово в кавычках.
VERSION := $(shell awk -F'"' '/versionName:/ {print $$2; exit}' app/wta.yaml)
VERSION ?= 0.0.0

.DEFAULT_GOAL := help

all: app bridge
	@echo "== all done =="

# APK — делегирует в app/Makefile (цель apk).
app:
	$(MAKE) -C app apk

# dist — финальные APK в dist/ (не промежуточные wta-стадии).
dist: app
	mkdir -p $(DIST_DIR)
	cp app/build/deepsick.apk $(DIST_DIR)/deepsick-$(VERSION).apk
	@echo "dist: $(DIST_DIR)/deepsick-$(VERSION).apk"

# Ядро bridge/ — отдельный Go-модуль.
bridge:
	cd bridge && go build ./...
	cd bridge && go vet ./...

# Тесты: bridge/ + app/go/ (app/shell/go/ — вложенный goshell, не трогаем).
test:
	cd bridge && go test ./...
	cd app/go && go test ./...

# tidy — делегирует в app/Makefile (цель tidy: go mod tidy в shell/go и go).
tidy:
	$(MAKE) -C app tidy
	cd bridge && go mod tidy

# clean — делегирует в app/Makefile.
clean:
	$(MAKE) -C app clean

help:
	@echo "make all     — app + bridge"
	@echo "make app     — APK (делегирует в app/Makefile apk)"
	@echo "make bridge  — Go-модуль bridge/ (build + vet)"
	@echo "make test    — go test в bridge/ и app/go/"
	@echo "make tidy    — go mod tidy в app/ и bridge/"
	@echo "make dist    — финальный APK в dist/deepsick-$(VERSION).apk"
	@echo "make clean   — очистка (делегирует в app/Makefile clean)"
