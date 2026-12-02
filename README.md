# deepsick

**Бесплатный, бесконечный, непрерывный доступ к DeepSeek через WebView-мост.**

## Что это

`deepsick` — это объединённый проект, который даёт пользователю:

- **WebView-мост** (`mtapi`) — локальный HTTP-сервер, который стучится в `chat.deepseek.com`   через WebView (проходит капчу, WAF, PoW).
- **APK** (Android) — WebView + мост + DSH (Node.js) внутри.
- **CLI** (Termux) — `deepsick` как npm-пакет.

## Как это работает

1. **DSH** (DeepSeek Harness) отправляет запрос через `deepsick`-адаптер.
2. **Адаптер** делает `POST http://127.0.0.1:7788/v1/chat/completions` (OpenAI-формат).
3. **Мост** (`mtapi`) принимает запрос, передаёт его в WebView (через `@JavascriptInterface`).
4. **WebView** открывает `chat.deepseek.com`, проходит капчу, отправляет запрос, возвращает ответ.
5. **Мост** возвращает SSE в DSH.
6. **DSH** отображает ответ в UI.

## Компоненты

| Компонент | Роль |
|-----------|------|
| `bridge/mtapi` | Локальный HTTP-сервер (OpenAI-формат). |
| `bridge/webview` | WebView (капча, WAF, PoW, `chat.deepseek.com`). |
| `bridge/accounts` | Менеджер 50 аккаунтов (email + алиасы + домены). |
| `app/` | APK (WebView + мост + DSH). |

## Статус

- ✅ `dsh-builder` — сборка DSH под Android (готово).
- ✅ `dsh-deepsick` — адаптер (готово).
- ⏳ `deepsick` (этот проект) — мост + APK (в разработке).

## Лицензия

MIT
