# deepsick

**Бесконечно, бесплатно писать приложения** — 100% на телефоне (Android, Termux), без ПК, без API-ключа. И **победить Claude Code** — делать то, что он умеет, и гораздо больше.

## Что это

`deepsick` — Android APK, который объединяет:

- **Ядро** — `stc-go` (Cordis на Go): revertible effects, reactive coeffects, WASM hot-reload.
- **Плагины** — отдельные репозитории:
  - `dsh-deepseek` — WebView к DeepSeek (PoW, SSE, tool calling).
  - `mtapi` — REST API к Android (замена Termux:API).
  - `webview-dbg` — универсальный дебаггер WebView (DOM, JS, Playwright).
  - `goshell` — файлы (SAF), shell, APK-сборка.
- **MCP** — инструменты для агента (файлы, shell, git, APK, DevTools, телефон).
- **UI** — WebView + HTML/JS (vanilla, тёмная тема).

## Как это работает

1. **AI** (DeepSeek) через `deepsick` отправляет запрос.
2. **`stc-go`** загружает плагины (fibers) и управляет их жизненным циклом.
3. **DeepSeek-мост** (`dsh-deepseek`) перехватывает токен, решает PoW, шлёт `fetch`.
4. **MCP-сервер** отдаёт инструменты (файлы, shell, APK).
5. **UI** (WebView) показывает чат, вкладки, графики.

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

## Статус

- ✅ `dsh-builder` — сборка DSH под Android.
- ✅ `dsh-deepseek` — адаптер.
- ✅ `app/` — APK (2.8 MB), мост end-to-end (фейковый ответ).
- ✅ `wta` 4.2 — `assets` для `type: custom`.
- ⏳ `stc-go` — интеграция (Фаза 1).
- ⏳ DeepSeek-мост — реальный `fetch` (Фаза 2).
- ⏳ `webview-dbg` — универсальный дебаггер (Фаза 3).
- ⏳ `mtapi` — REST API (Фаза 4).
- ⏳ `goshell` — файлы, shell, APK (Фаза 5).

## Транспорт

- **Встроенный WebView** — без внешнего браузера, без CDP.
- **Go-сервер** — внутри APK, foreground service.
- **SAF-мост** — доступ к файлам без разрешений.
- **Сборка APK на телефоне** — `make apk`, ~17 секунд.

## Непрерывность

1. **Auto-continue** — автоматическое продолжение оборванных ответов.
2. **Умные паузы** — случайные интервалы, принудительный отдых после серии запросов.
3. **History Compaction** — упаковка истории (обход лимита на items).
4. **Несколько источников доступа** — архитектурная возможность (аккаунты, API-ключи).

## Цели и мотивация

- **Победить Claude Code** — бесплатный аналог без ПК.
- **Найти работу** — удалённо в DeepSeek (или в сообществе DeepSeek).
- **Предложить сообществу** — как вклад в экосистему.

Подробности: [GOALS.md](GOALS.md), [RESURRECT.md](RESURRECT.md), [RULES.md](RULES.md).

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
- Блог: https://x2v0.github.io/blog/

## Лицензия

MIT
