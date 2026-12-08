# RESURRECT.md — холодный старт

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

## ✅ goshell v0.1.4 (отдельный репо)

- **`BUG-007`**: `goRO`/`webRO` — read-only enforced (`readOnlyRepo`, `ErrReadOnly`, `405`).
- **`v0.1.3`**: `tests/test_api.py` с `EXPECT_RO=1` (RED→GREEN, Хипп), `BUGS.md`.
- **`v0.1.4`**: `pkill -9 -x` в `test-*` (не убивает `sh`/`make`), `make help`.
- **5 APK**: `base`, `goRO`, `goRW`, `webRO`, `webRW` (разные package names).
- **Репозиторий**: https://github.com/x2v0/goshell (tags: `v0.1.0`–`v0.1.4`).


## 📜 goshell — история патчей

Запусти в `~/gowrk/goshell`:

    git log --oneline --decorate --graph

**Как читать:** `v0.1.3` — `BUG-007` (RO-семантика). `v0.1.4` — `pkill -x` (Killed fix). `v0.1.2` — permissions/cleartext/ImportHelper. `v0.1.0`–`v0.1.1` — initial (5-level matryoshka, SAF, mock_saf).

## 🔴 Текущая проблема (блокер)
**Тап по кнопке отправки в DeepSeek не работает.**

**Симптомы (из `logcat`):**
- `[POLLER_V22] GOT PROMPT` есть.
- `[TAP] Button NOT found` (нет `[TAP] Found button`).
- `[DIAG] textarea rect={"x":-24.5, "y":4.5, ...}` — **отрицательные координаты**.
- `[DIAG] buttons=[{"tag":"svg", "x":-245, ...}, ...]` — все `x` отрицательные.

**Причина:** `dsWebView` 1×1 пиксель в углу → layout невидим → координаты за левым краем. Поиск по геометрии (`r.left > textareaRect.right - 10`) **никогда не сработает**. `shadowRoots=[]`, `iframes=0` — DOM обычный, кнопка есть.

**Решение:** семантический поиск (не по координатам):
1. По `aria-label` / `data-testid` / `title` (regex `send|отправ|submit`).
2. Fallback — последний `<button>` или `<svg>` внутри родителя `textarea`.

**Статус:** патч **НЕ применён** (был готов, но не закоммичен). Следующая сессия — применить заново.

## 🎯 Следующий шаг (начни отсюда)

1. **Проверить:** `grep -n "semantic match" app/android/app/src/main/assets/inject.js` — должно быть пусто.
2. **Применить патч:** заменить координатный поиск (`let sendBtn = null;` … `if (sendBtn) {`) на семантический (aria-label + fallback last button/svg).
3. **Собрать:** `make release` → `v0.6.1`.
4. **Тест:** open DeepSeek → написать вручную → `rish -c "logcat -s DeepSick:*"` → ждать `[TAP] semantic match` или `[TAP] fallback last`.
5. **Если не сработает:** в логе `[TAP2] tag=... cls=... html=...` — по нему найти реальный `aria-label` и уточнить селектор.

## 🔧 Инфраструктура
- `make install` — сборка + установка APK.
- `make dist` — сборка + копирование в `dist/` + `termux-open`.
- `make release` — bump версии (`bump_version.py`) → `make apk` → `gh release create`.
- `scripts/bump_version.py` — инкремент `versionCode`, `versionName` в `wta.yaml`.
