# Цели проекта deepsick

## 0. Супер-цель

**Бесконечно, бесплатно писать приложения** — 100% на телефоне (Android, Termux), без ПК, без API-ключа. И **победить Claude Code** — делать то, что он умеет, и гораздо больше.

## 1. Две главные цели

1. **Писать приложения бесплатно и бесконечно** — на Android, через DeepSeek (free web), **Qwen** (fallback), **Perplexity** (fallback), без API-ключа.
2. **Победить Claude Code** — по функционалу (MCP, DevTools, сборка APK на телефоне) и по цене (бесплатно).

## 2. Архитектура

`deepsick` — основное приложение (APK), лёгкое. Состоит из **ядра** и **плагинов**.

### 2.1. Ядро: `stc-go` (Cordis на Go)

[`stc-go`](https://github.com/0xdenny218/stc-go) — Go-реализация парадигмы spatiotemporal composability (та же, что в Cordis/DSH). Научный фундамент: [A Programming Paradigm for Spatiotemporal Composability](https://arxiv.org/abs/2408.11451).

- **Revertible effects** — каждый side effect имеет обратный (LIFO-откат при выгрузке плагина).
- **Reactive coeffects** — плагины объявляют зависимости (`Inject`), ядро следит за готовностью (`Pending/Loading/Active/Unloading`).
- **Stable registry** — реестр плагинов, не ломается при перезагрузке.
- **5 теорем** (Preservation, Recovery, Ordering, Progress, Confluence) — property-based тесты.

### 2.2. Плагины: host + client (как в `dsh-opencode-go-usage`)

Каждый плагин = **две половины**:

- **Host half** (Go) — работает в ядре: RPC, вызовы внешних API, кэш, локальное состояние.
- **Client half** (HTML/JS, без сборщиков) — работает в WebView: UI, вкладки, графики, RPC к host.

Контракт RPC (JSON):

- Запрос: `{ type: "client-request", rpcId, method, payload: { endpoint, payload } }`.
- Ответ: `{ type: "server-response", rpcId, result: { ok, value } | { ok: false, error: { code, message, details } } }`.

**Способ доставки:** собственная система модулей (как в DSH) — APK, плагины в `assets/`, hot-reload через `stc-go`.

### 2.3. UI: WebView + HTML/JS (по образу `mtapi`)

- **100% ванильный HTML/CSS/JS** (без React, Vue, сборщиков).
- Мок-GUI на GitHub Pages (`x2v0.github.io/deepsick/demo/`) → 1:1 в WebView.
- Тёмная тема, вкладки (Чат, Логи, Настройки, Плагины).
- Container queries (не `@media`).
- Интеграция с `webview-dbg` для отладки в APK.

### 2.4. Чего НЕ делаем

- Не тащим DSH целиком (3M LOC, Electron, TS).
- Не используем Cordis/TS — только `stc-go` (Go) и MCP.
- Не пишем свой UI-фреймворк — только WebView + HTML/JS.

### 2.5. `deepsick` как meta-harness

`deepsick` — **meta-harness** (как Omnigent от Databricks). Объединяет плагины в одном UI и даёт:

| Свойство | Что даёт | Как |
|---|---|---|
| **Нейтральность** | Один интерфейс для DeepSeek + плагинов | Интегратор (`stc-go` fibers) |
| **Жизненный цикл** | Тесты, ревью, CI, откат | MCP-инструменты (`shell`, `git`, `apk`) |
| **Безопасность** | Политики для сети, файлов, секретов, бюджета | `stc-go` (effects) + MCP (белый список) |
| **PoW и Заголовки** | Обход WAF без WASM | Перехват `x-ds-pow-response`, `x-hif-leim` через JS-хук |
| **Состояние** | Задачи, зависимости, память, история | `billion-context` + `stc-go` (fibers) |

**Узкие места** (из «Армии в терминале»): 2023 — качество генерации → DeepSeek; 2025 — внимание → UI; 2026 — состояние, цикл поставки, граница доверия → `billion-context` + `stc-go` + MCP.

### 2.6. DSH-совместимость

`deepsick` — **Android-рантайм, совместимый с DSH** на уровне API и плагинов.

| Свойство | DSH | deepsick (цель) |
|---|---|---|
| **Идеология** | Everything is plugin | Everything is plugin (`stc-go` fibers) |
| **API** | DSH API (agent loop, tools, sessions) | Совместим (поверх `stc-go` + MCP) |
| **MCP** | DSH MCP-сервер | MCP-сервер в Go, протокол 1:1 |
| **Плагины** | `cordis.yml`, `dsh.client`, npm-пакеты | Парсер, маппинг на `stc-go` fibers |

**Принцип:** не тащим DSH целиком — берём **контракты** (API, MCP, формат плагинов) и реализуем на Go + WebView. Плагин DSH работает через MCP-мост; если нельзя — переписываем на Go.

### 2.7. Совместимость плагинов: TS, Go, C#

**TS-плагины DSH — напрямую нельзя.** `stc-go` — не порт Cordis, а независимая Go-реализация. TS-плагин требует JS-рантайм в APK (+5–10 MB, хрупкий мост). Решение: **вызывать через MCP** или **переписывать на Go**.

**Go-плагины — наш путь.** Fibers (`stc.Component`) + TinyGo WASM (`stc-go/wasm`, wazero). Go — «полу-скриптовый» язык.

**C# (AI-Guiders) — только идеи.** `RoslynMcp` → `gopls-mcp`, `dotnet-debug-mcp` → `delve-mcp`, `cascade-ide` → плагин `cockpit`. Код не берём.

**Интеграция через MCP.** `deepsick` как MCP-сервер (отдаёт инструменты DSH) и как MCP-клиент (вызывает DSH-плагины). Не нужно тащить TS-рантайм.

## 3. Плагины первого класса

Каждый плагин — **отдельный репозиторий** (свой `go.mod`, CI). `deepsick` собирает их как зависимости.

| Плагин | Репозиторий | Что делает | DSH? |
|---|---|---|---|
| `deepsick`-мост | `x2v0/dsh-deepseek` | WebView к DeepSeek (PoW, SSE, tool calling) | да (ядро) |
| `mtapi` | `x2v0/mtapi` | REST API к Android (замена Termux:API): батарея, Wi-Fi, SMS, камера, датчики, logcat | нет |
| `webview-dbg` | `x2v0/webview-dbg` | Универсальный дебаггер WebView: DOM, JS, Playwright | нет |
| `goshell` | `x2v0/goshell-android` | Файлы (SAF), shell, APK-сборка | нет |

**`deepsick`** — интегратор. `mtapi`, `webview-dbg`, `goshell` **не привязаны** к нему.

### 3.1. Референсы (идеи, не код)

- [`dsh-deepseek-web-login`](https://github.com/cv-superding/dsh-deepseek-web-login) — PoW, SSE-парсер, `auto-continue`, 429.
- [`dsh-opencode-go-usage`](https://github.com/moondrop12138/dsh-opencode-go-usage) — RPC-контракт, UI-панель.
- [`MTProxy`](https://github.com/x2v0/MTProxy) — реестр источников (multiple secrets, workers, stats port, random padding).
- [`mtapi`](https://github.com/x2v0/mtapi) — 100% ванильный стек, мок-GUI.

## 4. Непрерывность

1. **Auto-continue** — продолжение оборванных ответов (один источник).
2. **Умные паузы** — случайные интервалы, отдых после серии (15 запросов → 60–180 с; 30 мин → максимум 20).
3. **Несколько источников** — архитектурная возможность (аккаунты, API-ключи). Переключение по 401/429. **Способ получения — ответственность пользователя.**

### 4.1. History Compaction

DeepSeek имеет лимит на **items** в сессии. Решение из [`dsh-turn-compact`](https://github.com/cv-superding/dsh-turn-compact): старую историю — в **JSON-архив** (одно сообщение), последние N — нативно. **Не сжатие**, а **упаковка** (обходит лимит на items). **Токены не платим** (free web).

### 4.2. Реестр источников (MTProxy)

Каждый источник: тип (web/API/прокси), приоритет, лимиты, здоровье (401/429 → кулдаун), WebView-профиль. Стратегии: round-robin, по приоритету, по загрузке, по здоровью.

## 5. MCP — всё по максимуму

MCP-сервер внутри Go-сервера. Инструменты:

- **Файлы** (SAF-мост) — чтение, запись, список, поиск.
- **Shell** — команды с таймаутами и белым списком.
- **Git** — commit, diff, log.
- **APK-сборка** — `make apk` + путь к APK. **Уникально:** сборка на телефоне.
- **Mobile DevTools** — DOM, fetch, консоль. **Уникально:** отладка без ПК.
- **Телефон** (REST API) — батарея, камера, Wi-Fi. **Уникально:** Claude Code не имеет.
- **ACP** — опционально позже.

### 5.1. Skills (SKILL.md)

**Tool** — функция. **Skill** — рецепт («как и когда»). `skills/*.md` в `assets/` + `read_skill(name)` как Resource. Экономит контекст, снижает галлюцинации.

### 5.2. Mini-inspector в UI (Debug)

Вкладка «Debug» в Web UI: `tools/list`, `tools/call`, JSON-RPC history (ring buffer). Observable Ground Truth + Cockpit.

### 5.3. CLI-режим MCP

`./deepsick-mcp --call shell_exec --args '{"cmd":"ls"}'`, `--list`. Автотесты без APK, CI.

### 5.4. Stateless Streamable HTTP (MCP 2026)

`/mcp` без сессий. Версия и capabilities в `_meta`. Проще, совместимо, идеально для APK.

### 5.5. agent-proof (из Ænix)

**Правило с хуком/CI соблюдается, текст — нарушается.** Три уровня: хук перед действием (не ослабить тесты), хук остановки (не сказать «готово» без отчёта), CI-вердикт (тест падает на старом коде). Референс: [tym83/agent-proof](https://github.com/tym83/agent-proof).

### 5.6. Комментарии к сессии-автору (из Ænix)

Выделить фрагмент → «Комментировать» → отправить **сессии-автору** (поиск по транскриптам — кто писал файл). Go-сервер: `/api/comment`, `/api/comment/resolve`. Как Google Docs, но для нейросети.

### 5.7. Панель проектов (из Ænix)

Вкладка «Проекты» в Web UI: карточки, **квота запросов** (free web, не токены!), сессии, фокус на сегодня. Go-сервер: `/api/projects`, `/api/limits`, `/api/sessions`.

### 5.10. Принцип: измерять, не гадать

Из статьи Крика и Коха (1990): сознание — конкретный нейронный механизм, искать NCC, а не философствовать.

**Для `deepsick`:** не «кажется, работает» — а тест/лог/отчёт; не «думаю, что баг здесь» — а `cat`/`BUGS.md`/воспроизведение; не «оптимизация на глаз» — а замер; не «магия LLM» — а архитектура.

Связано: #3 (диагностика), #27 (Хипп), #28 (только `cat`).

## 6. Динамическая загрузка плагинов (как в VS Code)

Плагины = **fibers** в `stc-go`. Загрузка `root.Load(...)`, выгрузка `fiber.Dispose()` (LIFO), hot-reload через `stc-go/wasm`. Зависимости через `Inject` (например, `mtapi` требует `goshell`). Cascade reload.

**Референс `@deepseek-ai/dsh-tool-cordis`:** AI создаёт плагины на лету (`cordis_define`/`cordis_run`/`cordis_stop`). Цель: DeepSeek тестирует в памяти, сохраняет удачное.

**Границы:** не изолирует сбои, не отменяет внешние эффекты, не видит эффекты вне `ctx.effect()`.

**Политики:** какие плагины разрешены, какие **квоты** (запросы/время/бюджет, **не токены**). Цена слоя оправдана: `deepsick` — сложная система.

## 7. Инфраструктура

- **APK** — Go-сервер (`stc-go` + плагины) + WebView (UI) + MCP + DevTools.
- **UI** — WebView + HTML/JS (vanilla, тёмная тема).
- **Сборка APK** — `make apk` (через `wta`).

## 8. Гибкость к изменениям

Мост идемпотентный (429/капча/смена формата). Если формат меняется — WebView открывает новую страницу, мост не ломается. Источники в конфиге.

## 9. Upstream (сообщество DeepSeek)

Обкатать на одном источнике → нескольких → предложить сообществу. Личная мотивация: демонстрация навыков (Go-сервер, WebView-мост, APK, MCP, DevTools, сборка APK на телефоне).

## 10. Чего нет у Claude Code

| | Claude Code | deepsick |
|---|---|---|
| Платформа | ПК / сервер | Android (APK) |
| Цена | Платная подписка | Бесплатно (веб-версия) |
| Сборка приложений | Нет | `make apk` на телефоне |
| Mobile DevTools | Нет | DOM-инспектор, fetch, консоль |
| SAF-доступ к файлам | Через ФС | Через Unix-сокет |
| Управление телефоном | Нет | REST API (батарея, камера, Wi-Fi) |
| Разрешения | — | Только INTERNET + FOREGROUND_SERVICE |

## 11. Контроль качества

**Полная философия — в [TEST.md](TEST.md).** Кратко:

- **Любая ошибка → тест** (Хипп, SQLite). `BUGS.md` — реестр инцидентов.
- **Фикс без теста не принимается.** CI: тест падает на старом коде, проходит на новом.
- **GUI-тесты (Playwright)** — `mtapi/tests/` как эталон (debug overlay, snap, JS logs). Для `deepsick`/`goshell` — внедрить `jsdom` + Playwright (ловят блокеры UI до релиза).
- **Три измерения:** объём (много — нормально), сложность (`f < 1`), структура (MC/DC на критических путях).
- **Тесты — спецификация** (`O(n)`), не реализация (`O(n^1.5)`).

## 12. Everything is plugin

Любая новая функциональность — **плагин** (`stc-go` fiber). Не меняем ядро, а **добавляем** fiber. Внутри плагина — свои MCP-инструменты.

## 13. Статус (2026-12-07)

- ✅ **Релиз [`v0.6.0`](https://github.com/x2v0/deepsick/releases/tag/v0.6.0)** — APK на GitHub.
- ✅ **`/api/logs`** — ring buffer (1000 строк), Web UI читает.
- ✅ **`bump_version.py`** + `Makefile` release (bump → apk → gh release).
- ✅ **Мост V22** — SSE-парсер с отсечением CoT. `dsWebView` 1×1 (скрыт).
- ✅ **`wta` 4.2** — `assets` для `type: custom`.
- ✅ **Блокер побеждён (v0.6.1):** тап по кнопке отправки в DeepSeek работает (семантический поиск).
- ⏳ **MCP-сервер** — в разработке.
- ⏳ **DSH-совместимость** — загрузка `dsh-*` через MCP-мост.
- ✅ **`wta` v4.3** — Tier 1-3.3 (`inspect --json` + `diff` + `baseline` + `dump-manifest`).
- ✅ **`wta` Tier 3.4** — `strings` (name → value из resources.arsc). Реализовано в `cmd/wta/strings.go`.
- ⏳ **`wta` Signature** — v2/v3/v3.1/v4 (internal/apksig/).
- ⏳ **Move examples/tests** — `x2v0/wta-examples`.

## 14. Старые цели

См. `GOALS_OLD.md`. Сохранены для истории.
