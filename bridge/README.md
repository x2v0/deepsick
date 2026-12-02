# bridge

Go-модуль `deepsick`: OpenAI-адаптер + абстракция транспорта.

## Структура

```
bridge/
├── cmd/server/main.go       # точка входа (-transport, -bridge-url, -cdp-url)
├── pkg/openai/              # OpenAI-адаптер (/v1/chat/completions, /v1/models)
├── pkg/transport/           # интерфейс Transport
├── pkg/transport/webview/   # Android WebView (заглушка)
├── pkg/transport/browser/   # десктопный браузер через CDP (заглушка)
├── pkg/parser/              # SSE-парсер (заглушка)
└── pkg/sources/             # реестр источников (round-robin)
```

## Транспорты

- **webview** — Android WebView (Java-сторона), через `-bridge-url`.
- **browser** — десктопный Edge/Chrome через CDP, через `-cdp-url`.

Один и тот же `bridge/` работает с любым транспортом: APK, десктоп, CI.

## Сборка

```bash
cd bridge
go build ./...
go test ./...
```

## Статус

- [x] Структура модуля
- [x] Интерфейс Transport
- [x] OpenAI-handler (каркас)
- [x] SSE-парсер (каркас)
- [x] Реестр источников (round-robin)
- [ ] WebView-транспорт (реализация)
- [ ] Browser-транспорт (CDP, реализация)
- [ ] Парсер response/fragments + thinking_content
- [ ] Tool calls (JSON-протокол)
