# deepsick

**Бесплатный, непрерывный доступ к DeepSeek для работы над одним программным проектом — через встроенный WebView-мост, без API-ключа и без внешнего браузера. Победить Claude Code.**

## Что это

`deepsick` — Android APK, который объединяет:

- **Go-сервер** (на базе `goshell-android`) — отдаёт UI и API (OpenAI-формат) на `127.0.0.1:8333`.
- **Встроенный WebView-мост** — стучится в `chat.deepseek.com` (капча, PoW, WAF).
- **MCP-сервер** — максимальный набор инструментов (файлы, shell, git, APK-сборка, DevTools, телефон).
- **Mobile DevTools** — DOM-инспектор, перехват fetch, консоль JS.

## Как это работает

1. **DSH** (DeepSeek Harness) отправляет запрос через `deepsick`-адаптер.
2. **Адаптер** делает `POST http://127.0.0.1:8333/v1/chat/completions` (OpenAI-формат).
3. **Go-сервер** принимает запрос, передаёт его в WebView.
4. **WebView** открывает `chat.deepseek.com`, решает PoW, отправляет запрос, возвращает ответ.
5. **Go-сервер** возвращает SSE в DSH.
6. **DSH** отображает ответ в UI.

## Чем отличается от Claude Code

| | Claude Code | deepsick |
|---|---|---|
| Платформа | ПК / сервер | Android (APK) |
| Цена | Платная подписка | Бесплатно (веб-версия) |
| Сборка приложений | Нет | `make apk` на телефоне (~17 сек) |
| Mobile DevTools | Нет | DOM-инспектор, fetch, консоль |
| SAF-доступ к файлам | Через ФС | Через Unix-сокет |
| Управление телефоном | Нет | REST API (батарея, камера, Wi-Fi) |
| Разрешения | — | Только INTERNET + FOREGROUND_SERVICE |

## Компоненты

| Компонент | Роль |
|-----------|------|
| `bridge/server` | Go-сервер (OpenAI-формат, MCP, реестр источников). |
| `bridge/webview` | WebView (капча, WAF, PoW, `chat.deepseek.com`). |
| `bridge/sources` | Реестр источников (аккаунты, API-ключи, прокси). |
| `app/` | APK (WebView + Go-сервер + MCP + DevTools). |

## Статус

- ✅ `dsh-builder` — сборка DSH под Android (готово).
- ✅ `dsh-deepsick` — адаптер (готово).
- ⏳ `deepsick` (этот проект) — мост + APK (в разработке).
- ⏳ MCP-сервер — в разработке.
- ⏳ Mobile DevTools — в разработке.

## Транспорт

- **Встроенный WebView** — без внешнего браузера, без CDP.
- **Go-сервер** — внутри APK, foreground service.
- **SAF-мост** — доступ к файлам без разрешений.
- **Сборка APK на телефоне** — `make apk`, ~17 секунд.

## Непрерывность

1. **Auto-continue** — автоматическое продолжение оборванных ответов.
2. **Умные паузы** — случайные интервалы, принудительный отдых после серии запросов.
3. **Несколько источников доступа** — архитектурная возможность (аккаунты, API-ключи), если они у пользователя есть.

## Цели и мотивация

- **Победить Claude Code** — бесплатный аналог без ПК.
- **Найти работу** — удалённо в DeepSeek (или в сообществе DeepSeek).
- **Предложить сообществу** — как вклад в экосистему.

Подробности: [GOALS.md](GOALS.md), [RESURRECT.md](RESURRECT.md), [RULES.md](RULES.md).

## Ссылки

- Builder: https://github.com/x2v0/dsh-builder
- Adapter: https://github.com/x2v0/dsh-deepsick
- Goshell (отправная точка): https://github.com/x2v0/goshell-android
- Блог: https://x2v0.github.io/blog/

## Лицензия

MIT
