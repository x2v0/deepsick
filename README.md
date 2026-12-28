# deepsick

**Бесконечно, бесплатно писать приложения** — 100% на телефоне (Android, Termux), без ПК, без API-ключа. И **победить Claude Code** — делать то, что он умеет, и гораздо больше.

## Что это

`deepsick` — Android APK, который объединяет:

- **Ядро** — [`stc-go`](https://github.com/0xdenny218/stc-go) (Cordis на Go): revertible effects, reactive coeffects, 5 метатеорем как property-based тесты.
- **Плагины** — отдельные репозитории:
  - `dsh-deepseek` — WebView к DeepSeek (PoW, SSE, tool calling).
  - `mtapi` — REST API к Android (замена Termux:API).
  - `webview-dbg` — универсальный дебаггер WebView (DOM, JS, Playwright).
  - `goshell` — файлы (SAF), shell, APK-сборка.
- **MCP** — инструменты для агента (файлы, shell, git, APK, DevTools, телефон).
- **UI** — WebView + HTML/JS (vanilla, тёмная тема, container queries).

## Как это работает

1. **AI** (DeepSeek) через `deepsick` отправляет запрос.
2. **`stc-go`** загружает плагины (fibers) и управляет их жизненным циклом.
3. **DeepSeek-мост** (`dsh-deepseek`) перехватывает токен (`userToken`), PoW-заголовки (`x-ds-pow-response`, `x-hif-leim`), шлёт `fetch` через `inject.js`.
4. **MCP-сервер** отдаёт инструменты (файлы, shell, APK, DevTools).
5. **UI** (WebView) показывает чат, вкладки (Чат, Логи, Настройки, Плагины), графики.

## Чем отличается от Claude Code

| | Claude Code | deepsick |
|---|---|---|
| Платформа | ПК / сервер | Android (APK) |
| Цена | Платная подписка | Бесплатно (веб-версия) |
| Сборка приложений | Нет | `make apk` на телефоне |
| Mobile DevTools | Нет | DOM-инспектор, fetch, консоль |
| SAF-доступ к файлам | Через ФС | Через Unix-сокет |
| Управление телефоном | Нет | REST API (батарея, камера, Wi-Fi) |
| Разрешения | — | Только INTERNET + FOREGROUND_SERVICE |

## Компоненты

| Компонент | Роль |
|-----------|------|
| `app/` | APK (WebView + Go-сервер + MCP + DevTools). |
| `bridge/` | Go-модуль (ядро, тестируется на ПК). |
| `stc-go/` | Cordis на Go (ядро композиции плагинов). |

## Плагины (`stc-go`) — две реализации

Универсальность: **один код** (`goshell/pkg/<name>`) — **два режима**: кубик (compile-time, `sick`) и `stc-go` плагин (runtime, `deepsick`).

| Плагин | Кубик (`goshell/pkg`) | `stc-go` плагин (`deepsick`) |
|---|---|---|
| `mesh` | `pkg/mesh` (`ygg`, Yggdrasil-нод) — 3 MCP (`mesh_status`/`mesh_lan`/`mesh_direct`) | `cmd/core/mesh_plugin.go` — ✅ |
| `android-api` | `pkg/android-api` (71 метод, JSON-RPC к JavaBridge) | `cmd/core/android_plugin.go` — ✅ |
| `dns` | `pkg/dns` (DoH, 1.1.1.1) | `cmd/core/dns_plugin.go` — ✅ |
| `github` | `pkg/repository/github` (REST: tree, contents, releases, commits, branches, ...) | `cmd/core/github_plugin.go` (env `GITHUB_URL`) — ✅ |
| `fs` | `pkg/repository/fs` (локальная ФС: Get/List/Save) | `cmd/core/fs_plugin.go` (env `FS_ROOT`, default `content`) — ✅ |

**Сделано:** `mesh`, `android`, `dns`, `github`, `fs`, `events`, `safblob`, `webview-dbg` (8 — `goshell-plugins`). **Следующие (TODO):** `shell`, `mcp` (deepsick `/mcp` — `pkg/mcp` + `Register`).

**Как добавить** (паттерн `mesh`): `go get github.com/x2v0/goshell/pkg/<name>` → `cmd/core/<name>_plugin.go` (`stc.Component`, `Apply` → `ctx.Effect`) → `root.Load(<name>Component())` в `main.go` → `-checklinkname=0` (Makefile).

## Статус (v0.6.1)

- ✅ **Релиз [`v0.6.0`](https://github.com/x2v0/deepsick/releases/tag/v0.6.0)** — APK на GitHub.
- ✅ **`/api/logs`** — ring buffer (1000 строк) в Go-сервере, Web UI читает.
- ✅ **`bump_version.py`** — инкремент `versionCode`, `versionName` в `wta.yaml` (без regexp).
- ✅ **`Makefile`** — цель `release`: bump → `make apk` → `gh release create`.
- ✅ **Мост V22** — парсер SSE с отсечением CoT. `dsWebView` 1×1 (скрыт).
- ✅ **`wta` 4.2** — `assets` для `type: custom` (наш патч).
- ✅ **Блокер побеждён (v0.6.1):** тап по кнопке отправки работает (семантический поиск: `aria-label`, `data-testid`, fallback last button/svg).
- ✅ **MCP-сервер** — `pkg/mcp/` (goshell) — `MCP` + `Register` + `Handle` (`33 tools` через `Register`); deepsick `/mcp` — потом (`pkg/mcp` + `Register`).
- ⏳ **DSH-совместимость** — загрузка `dsh-*` плагинов через MCP-мост.

## Транспорт

- **Встроенный WebView** — без внешнего браузера, без CDP.
- **Go-сервер** — внутри APK, foreground service.
- **SAF-мост** — доступ к файлам без разрешений.
- **Сборка APK на телефоне** — `make apk`, ~17 секунд.

## Непрерывность

1. **Auto-continue** — автоматическое продолжение оборванных ответов.
2. **Умные паузы** — случайные интервалы, принудительный отдых после серии запросов.
3. **History Compaction** — упаковка истории (обход лимита на items, референс [`dsh-turn-compact`](https://github.com/cv-superding/dsh-turn-compact)).
4. **Несколько источников доступа** — архитектурная возможность (аккаунты, API-ключи).

## MCP — идеи из MCP Inspector

Из [статьи про MCP Inspector](https://habr.com/ru/articles/1079044/) (Хабр, 2026) — в `GOALS.md` §5.1–5.4:

- **§5.1 Skills (`SKILL.md`)** — папка `skills/` в APK + инструмент `read_skill(name)`. Рецепты («как и когда»), не просто tools.
- **§5.2 Debug UI** — вкладка «Debug» в Web UI: `tools/list`, `tools/call`, JSON-RPC history (Cockpit-режим).
- **§5.3 CLI-режим** — `./deepsick-mcp --call shell_exec --args '...'` для автотестов (без APK).
- **§5.4 Stateless HTTP** — `/mcp` без сессий (MCP 2026), версия и capabilities в `_meta`.

## DSH-совместимость

`deepsick` — не просто «бесплатный Claude Code», а **Android-рантайм, совместимый с DSH** (DeepSeek Harness) на уровне API и плагинов. См. `GOALS.md` §2.6, §2.7.

- **TS-плагины DSH** — напрямую нельзя (нужен JS-рантайм в APK, +5–10 MB). Решение: MCP-мост или переписать на Go.
- **Go-плагины** — наш путь (fibers + TinyGo WASM).
- **C# (AI-Guiders)** — только идеи, не код.

## Цели и мотивация

- **Победить Claude Code** — бесплатный аналог без ПК.
- **Найти работу** — удалённо в DeepSeek (или в сообществе DeepSeek).
- **Предложить сообществу** — как вклад в экосистему.

Подробности: [GOALS.md](GOALS.md), [STEPS.md](STEPS.md), [RESURRECT.md](RESURRECT.md), [IDEAS.md](IDEAS.md), [AGENTS.md](AGENTS.md).

## Публикации

- **Превращаем кирпич в рабочую лошадку** — манифест 100% разработки на телефоне (Хабр, 2026-11-30): https://habr.com/ru/articles/1113902/

## Автор

- **Резюме и контакты:** https://x2v0.github.io/

## Ссылки

- Builder: https://github.com/x2v0/dsh-builder
- Adapter: https://github.com/x2v0/dsh-deepseek
- Goshell (отправная точка): https://github.com/x2v0/goshell-android
- MTProxy (референс): https://github.com/x2v0/MTProxy
- stc-go (Cordis на Go): https://github.com/0xdenny218/stc-go
- dsh-deepseek-web-login (референс): https://github.com/cv-superding/dsh-deepseek-web-login
- dsh-opencode-go-usage (референс): https://github.com/moondrop12138/dsh-opencode-go-usage
- dsh-turn-compact (референс): https://github.com/cv-superding/dsh-turn-compact
- AI-Guiders (референс идей C#/MCP): https://github.com/AI-Guiders
- MCP Inspector (статья): https://habr.com/ru/articles/1079044/

### Блог (9 площадок)

- **GitHub Pages (основная):** https://x2v0.github.io/blog/
- **GitLab Pages:** https://xtovo.gitlab.io/blog
- **Codeberg Pages:** https://x2v0.codeberg.page/blog
- **Layero:** https://x2v0.layero.app
- **htmlkin.ru:** https://x2v0.htmlkin.ru
- **Cloudflare (через VPN):** https://blog1.valeriy-onuchin.workers.dev
- **GitVerse Pages:** https://x2v0.gitverse.site/blog
- **Telegram:** https://t.me/x2v0_blog
- **VK (ВКонтакте):** https://vk.ru/club244007116

### Blog series (о проекте)

- **Манифест:** [deepsick: манифест проекта](https://x2v0.github.io/blog/#post-deepsick_manifest) — «для домохозяек», со словарём терминов.
- **Манифест (Хабр):** [Превращаем кирпич в рабочую лошадку](https://x2v0.github.io/blog/#post-24) — публикация на Хабре.
- **Скорость:** [20 секунд на телефоне vs Android Studio](https://x2v0.github.io/blog/#post-25) — сравнение сборок (Gradle vs `wta`).
- **Метрики:** [Deep Math to measure Deep Sick](https://x2v0.github.io/blog/#post-27) — x16, METR, честное признание x8.
- **DSH на Android:** [от 4 часов ада до 4 минут в облаке](https://x2v0.github.io/blog/#post-22) — `dsh-builder`.
- **Архитектура блога:** [Index + Content](https://x2v0.github.io/blog/#post-28) — ленивая загрузка, идемпотентность.

## Лицензия

MIT
