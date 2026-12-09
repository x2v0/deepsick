# STEPS.md — Локальные задачи и трекинг времени

> **GOALS.md** — это глобальная стратегия (куда мы идем).
> **STEPS.md** — это тактика (текущий спринт).
> 
> **Цель трекинга:** оценить эффективность vibe-кодинга (с ИИ) против классической разработки на ПК (без ИИ).

## 📊 Метрики (Текущий спринт)

- **Сэкономлено времени:** ~75 часов.
- **Критический статус:** Квота DeepSeek **~7%**. Релиз **v0.6.0** создан (GitHub). **Тап побеждён** (семантический поиск). API защищено токеном.
- **Текущая проблема:** MCP-сервер и Qwen/Perplexity fallback.
- **GUI-тесты (Playwright):** внедрить (взять `tests/` из `mtapi`). *TODO*.

## ✅ Завершенные шаги (Фаза 0, 1, 1.5)

| Шаг | Что сделано | Время на ПК (без ИИ) | Время с ИИ | Эффект |
| :--- | :--- | :--- | :--- | :--- |
| **1. Setup** | Клонирование, фикс зависимостей, запуск тестов `stc-go` | 4 часа | 15 мин | x16 |
| **2. Core** | Интеграция `stc-go` в APK, написание `main.go` (Go-сервер) | 1.5 дня (12 ч) | 45 мин | x16 |
| **3. Java** | Настройка WebView, мост `AndroidBridge`, логи в Go | 1 день (8 ч) | 30 мин | x16 |
| **4. Hook V4** | Перехват `fetch`/XHR, извлечение `x-ds-pow-response`, `x-hif-leim` | 2 дня (16 ч) | 1 час | x16 |
| **5. Docs** | Обновление `GOALS.md`, `RESURRECT.md`, удаление упоминаний WASM | 3 часа | 15 мин | x12 |
| **6. Blog** | Написание поста про сборку APK, фальсификация цифр, публикация | 4 часа | 20 мин | x12 |
| **7. UI Skeleton**| Создание ванильного `index.html`, `style.css`, `app.js` (как в `mtapi`) | 6 часов | 15 мин | x24 |
| **8. UI Интеграция**| Внедрение `stc-go`, `embed`, REST API и починка табов | 1 день (8 ч) | 1 час | x8 |
| **9. JS Мост** | Перехват `fetch`/XHR, парсинг SSE, обход `isTrusted` | 2 дня (16 ч) | 2 часа | x8 |

*Итого: ~53 часа работы на ПК сжаты в ~3.5 часа реального времени (с учетом пауз и тестов).*

---

## ✅ Фаза 2: DeepSeek-мост (закрыта)

| Шаг | Что нужно сделать | Время на ПК (оценка) | Статус |
| :--- | :--- | :--- | :--- |
| **10. Restore Logs**| Вернуть желтую кнопку (временно) | 2 часа | ✅ Сделано (`bringToFront`) |
| **11. Fix Native Tap**| Заменить `MotionEvent` на JS-клик (`sendBtn.click()`) | 1 день (8 ч) | ✅ Сделано (V22) |
| **12. Direct API** | (Альтернатива) Не понадобилась, JS-клик работает | 2 дня (16 ч) | ✅ Пропущено |
| **13. Logs to Web UI**| Сделать `/api/logs` и вкладку в Web UI | 4 часа | ⏳ Перенесено в Фазу 3 |


## ✅ v0.6.0 (релиз)

1. **`/api/logs`** — ring buffer (1000 строк) в Go-сервере, JSON-массив.
2. **`bump_version.py`** — инкремент `versionCode`, `versionName` в `wta.yaml` (без regexp).
3. **`Makefile`** — цель `release`: bump → `make apk` → `gh release create`.
4. **APK собран** (`injecting 1 assets`), релиз: https://github.com/x2v0/deepsick/releases/tag/v0.6.0

## ⏳ Фаза 3: DSH-совместимость

Цель: `deepsick` — Android-рантайм, совместимый с DSH (API, MCP, плагины). См. `GOALS.md` §2.6.

| Шаг | Что нужно сделать | Время на ПК (оценка) | Статус |
| :--- | :--- | :--- | :--- |
| **13. Logs to Web UI**| `/api/logs` + вкладка "Логи" | 4 часа | ✅ Сделано (v0.5.1) |
| **14. Fix Output** | Семантический поиск кнопки (aria-label, data-testid, fallback last button/svg) | 2 часа | ✅ Сделано (v0.6.1) |
| **14. MCP-сервер** | `/mcp`: `tools/list`, `tools/call` (файлы, shell, APK) | 2 дня (16 ч) | ⏳ |
| **15. DSH API layer** | DSH API (sessions, agent loop, tools) поверх `stc-go` | 3 дня (24 ч) | ⏳ |
| **16. Парсер `cordis.yml`** | Читать `cordis.yml`, маппить плагины на `stc-go` fibers | 2 дня (16 ч) | ⏳ |
| **17. `dsh.client`** | Поддержка `dsh.client` (клиентская половина плагина в WebView) | 1 день (8 ч) | ⏳ |
| **18. Загрузка `dsh-*`** | Runtime-загрузка npm-плагинов DSH как fibers | 3 дня (24 ч) | ⏳ |
| **19. Тест совместимости** | Прогнать реальный DSH-плагин (напр. `dsh-opencode-go-usage`) | 1 день (8 ч) | ⏳ |
| **20. Skills (SKILL.md)** | Папка `skills/` в APK + инструмент `read_skill(name)` (из MCP Inspector) | 4 часа | ⏳ |
| **21. Debug UI (mini-inspector)** | Вкладка «Debug» в Web UI: `tools/list`, `tools/call`, JSON-RPC history | 6 часов | ⏳ |
| **22. CLI-режим MCP** | `./deepsick-mcp --call ... --args ...` для автотестов (без APK) | 4 часа | ⏳ |
| **23. Stateless HTTP** | `/mcp` без сессий (MCP 2026), `_meta` с версией | 4 часа | ⏳ |
| **24. GUI-тесты (Playwright)** | `jsdom` + Playwright для `inject.js` и `/ui/app.js` (эталон — `mtapi/tests/`) | 6 часов | ⏳ |

## 📝 Как ведем учет

1. Перед началом шага оцениваем, сколько бы это заняло у Senior-разработчика на ПК (без ИИ).
2. Фиксируем реальное время, затраченное с ИИ (от промпта до работающего кода).
3. Записываем результат в таблицу.
4. Если коэффициент ускорения меньше 5x — анализируем, почему (плохой промпт, сложная архитектура, нехватка контекста).


## ❌ Фаза 4: ОТМЕНЕНО (matryoshka в одном дереве + 5 package names)

**Архитектурный принцип:** `goshell-android` — референс. `goRO` — базис (read-only). `goRW` — **строится на базе `goRO`** (добавляется WRITE и SAF pick).
**API-first:** REST API (как в `mtapi`) — основной интерфейс, UI (HTML) — вторичен.

| Шаг | Что нужно сделать | Статус |
| :--- | :--- | :--- |
| **1. Create goRO** | Склонировать `goshell-android` в `goRO` на коммите `0ae1292` | ✅ Сделано |
| **2. Makefile goRO** | `DEMO_APP ?= demo_ro` (чтобы не конфликтовать с `goRW`) | ⏳ |
| **3. API goRO** | Добавить в `main.go`: ring buffer, `/api/logs`, `/api/files`, `/api/options` | ⏳ |
| **4. Flags goRO** | Добавить `-storage-url` и `-log-level` (заглушки) в `main.go` | ⏳ |
| **5. Java goRO** | Добавить `logv()` в `ServerService` (Java-логи в UI) | ⏳ |
| **6. Build goRO** | `make demo_ro` (проверка API и read-only) | ⏳ |
| **7. Push goRO** | Запушить в `x2v0/goRO` | ⏳ |
| **8. Create goRW** | Копировать `goRO` → `goRW`. Добавить `WRITE`, `safblob`, `/api/saf/pick`. `DEMO_APP = demo_rw` | ⏳ |
| **9. deepsick** | Перенести `goRW` и `mtapi` в `deepsick` | ⏳ |

## ⏳ Фаза 5: goshell (Матрешка) + Тесты + Демо

Цель: перейти на новую архитектуру `goshell` (5 уровней сборки) и закрыть её тестами.

| Шаг | Что нужно сделать | Статус |
| :--- | :--- | :--- |
| **1. base.apk** | Минимальный скелет (8 КБ) | ✅ Сделано |
| **2. goRO/goRW** | Headless Read-Only/Read-Write | ✅ Сделано |
| **3. webRO/webRW** | WebView Read-Only/Read-Write | ✅ Сделано |
| **4. Fix SAF WRITE** | Исправить протокол (добавить len) | ✅ v0.1.0 |
| **5. POST /api/files** | Добавить в Go для тестов записи | ✅ v0.1.0 |
| **6. Mock SAF** | Go-эмулятор Java-сокета для тестов | ✅ v0.1.0 |
| **7. CLI Tests** | Тесты для goRO и goRW (Python, Go) | ✅ v0.1.0 |
| **8. Web Demos** | `make demo-webRO`, `demo-webRW` | ✅ v0.1.5 |
| **wta v4.3** | Tier 1-3.3 + diff + baseline + dump-manifest | ✅ (закоммичено до 2026-12-09) |
| **Tier 3.4 `strings`** | `wta strings <apk>` | ✅ (strings.go exists) |
| **Signature v2/v3/v3.1/v4** | `internal/apksig/` | ⏳ |
| **Move examples/tests** | `x2v0/wta-examples` | ⏳ |
| **9. w2a Cleanup** | Навести порядок в w2a (до deepsick) | ⏳ |
| **10. RO-семантика (BUG-007)** | readOnlyRepo + ErrReadOnly + 405 + тест | ✅ v0.1.3 |
| **11. pkill -x в test-*** | `pkill -9 -x` вместо `-f` (не убивает sh/make) | ✅ v0.1.4 |
| **12. wta inspect --diff** | Hipp-style exit 1 on diff | ✅ 2026-12-09 (`3ec648c`) |
| **13. wta init --list/--template** | template registry + alias | ✅ 2026-12-09 (`7184cf2`) |
| **14. wta validate --explain** | hints for failed checks (+JSON) | ✅ 2026-12-09 (`22bd3f2`) |
| **15. wta diff --ignore + exit 1** | default file,buildTime; shared `filterDiffs`; Hipp exit | ✅ 2026-12-09 (`de686a9`, `0c3eeba`) |
| **16. wta builtin:minimal\|webview** | resolve to `shells/go-webview/shell_webview.apk` | ✅ 2026-12-09 (`b2f5488`) |
| **17. API Token (deepsick)** | authMiddleware + `-token` + autogeneration | ✅ 2026-12-09 (`f630dad`) |
| **18. w2a make check** | `make check` (build + test) | ✅ 2026-12-10 (`50470d2`) |
| **19. w2a builtin:headless WIP** | mark as WIP in `--list` | ✅ 2026-12-10 (`cc9650a`) |
