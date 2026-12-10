# RESURRECT.md — холодный старт

## 0. Перед стартом (git log, CHANGELOG)
**Не читай `RESURRECT.md` как истину — он устаревает. Сначала:**
```bash
cd ~/w2a && git log --oneline -20 2>&1 | tee >(termux-clipboard-set)
cd ~/w2a && git log --oneline --all --decorate 2>&1 | tee >(termux-clipboard-set)
cd ~/w2a && cat CHANGELOG.md 2>&1 | tee >(termux-clipboard-set)
cd ~/w2a && git status 2>&1 | tee >(termux-clipboard-set)
```
**Потом** — `RESURRECT.md` (**как** дополнение, **не** замена).


## Где что лежит

- `~/deepsick/` — корень проекта (репозиторий).
- `~/deepsick/app/` — исходники APK (сгенерированы через `goshell init.sh`).
  - `app/android/.../MainActivity.java` — логика двух WebView (DSH + скрытый DeepSeek).
  - `app/go/cmd/core/main.go` — Go-сервер внутри APK (очередь, эндпоинты, SSE). **Важно:** `cmd/core`, не `cmd/server`.
- `~/deepsick/bridge/` — отдельный Go-модуль (ядро, тестируется на ПК).
- `~/deepsick/ref/goshell/` — клон шаблона `goshell-android`.
- `~/w2a/bin/wta` — сборщик APK на телефоне (используется в `make apk`).
- `~/stc-go/` — Cordis на Go (ядро композиции плагинов). **Склонировать:** `git clone https://github.com/0xdenny218/stc-go.git`.

## ✅ Что сделано (v0.6.0)

1. **Релиз `v0.6.0`** создан на GitHub: https://github.com/x2v0/deepsick/releases/tag/v0.6.0
2. **`/api/logs`** — ring buffer (1000 строк) в Go-сервере, JSON-массив. Web UI читает через `/api/logs`.
3. **`bump_version.py`** — инкремент `versionCode`, установка `versionName` (без `v`) в `wta.yaml`, без regexp (правило #2).
4. **`Makefile`** — цель `release`: bump → `make apk` → `gh release create`. `DIST_PATH` использует `$(VERSION)`.
5. **Мост V22** — парсер SSE с отсечением CoT. `dsWebView` 1×1 (скрыт). Жёлтая кнопка Logs убрана (Web UI logs tab).
6. **`/api/dump`** и спам `[DIAG3]` — удалены (были для отладки).

## ✅ goshell v0.1.5 (отдельный репо)

- **`BUG-007`**: `goRO`/`webRO` — read-only enforced (`readOnlyRepo`, `ErrReadOnly`, `405`).
- **`BUG-008`**: RO-сервер падал на Android (`-root` fix).
- **`BUG-009`**: ложная тревога `goRO=goRW` (verify ловит).
- **`v0.1.5`**: Go unit-тесты (4 variants) + web integration tests + `make verify` (`wta inspect --json`).
- **5 APK**: `base`, `goRO`, `goRW`, `webRO`, `webRW` (разные package names).
- **Репозиторий**: https://github.com/x2v0/goshell (tags: `v0.1.0`–`v0.1.5`).


## ✅ w2a: v2 signing (pure Go, 2026-12-10)

- **`internal/apksig/`** — v1 + **v2** (pure Go, 1:1 AOSP `V2SchemeSigner`/`V2SchemeVerifier`).
- **`wta-signapk --v2`** — работает **без** `apksigner`/JDK.
- **`TestV2Sign`** — `apksigner verify --verbose --min-sdk-version 28` → `Verified using v2 scheme: true`.
- **Коммит:** `(см. git log)`.

## ✅ wta 2026-12-09 (6 features)

- `wta inspect --diff <apk2>` — Hipp-style exit 1 on diff. (`3ec648c`)
- `wta init --list` + `--template <name>` alias. (`7184cf2`)
- `wta validate --explain` — hints for failed checks (+JSON, `hint` omitempty). (`22bd3f2`)
- `wta diff --ignore` — default `file,buildTime`; shared `filterDiffs` (new `diff_filter.go`). (`de686a9`)
- `wta diff` exit 1 (было всегда 0, CI теперь может гейтить). (`0c3eeba`)
- `--template builtin:minimal|webview` → `shells/go-webview/shell_webview.apk` (~29 KB). (`b2f5488`)
- CHANGELOG обновлён. (`47941bb`)
- Все запушены: https://github.com/x2v0/w2a

## 📜 goshell — история патчей

Запусти в `~/gowrk/goshell`:

    git log --oneline --decorate --graph

**Как читать:** `v0.1.3` — `BUG-007` (RO-семантика). `v0.1.4` — `pkill -x` (Killed fix). `v0.1.2` — permissions/cleartext/ImportHelper. `v0.1.0`–`v0.1.1` — initial (5-level matryoshka, SAF, mock_saf).

## ✅ Безопасность (v0.6.2-pre)

- **API Token:** `deepsick-core` теперь требует `-token` (или генерирует случайный). Все `/api/*` и `/v1/*` защищены `authMiddleware`.
- **Проверено:** `no-token=401`, `wrong-token=401`, `with-token=200`, `query-token=200`.
- **Коммит:** `f630dad`.

## ✅ Блокер побежден (v0.6.1)
**Тап по кнопке отправки в DeepSeek РАБОТАЕТ.**

**Решение:** семантический поиск (не по координатам):
1. По `aria-label` / `data-testid` / `title` (regex `send|отправ|submit`).
2. Fallback — последний `<button>` или `<svg>` внутри родителя `textarea`.

**Статус:** патч **применён** и закоммичен в `v0.6.1`. Координатный поиск убран (1×1 WebView больше не мешает).

## 🎯 Следующий шаг

1. **MCP-сервер** (`/mcp`).
2. **Qwen/Perplexity** — fallback источники (когда DeepSeek урезает квоты).
3. **`mtapi`** — интеграция 30+ датчиков.

## 🔧 Инфраструктура
- `make install` — сборка + установка APK.
- `make dist` — сборка + копирование в `dist/` + `termux-open`.
- `make release` — bump версии (`bump_version.py`) → `make apk` → `gh release create`.
- `scripts/bump_version.py` — инкремент `versionCode`, `versionName` в `wta.yaml`.
