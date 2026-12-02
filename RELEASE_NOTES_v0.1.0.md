## deepsick v0.1.0 — MVP

**Бесплатный, непрерывный доступ к DeepSeek для работы над одним программным проектом — через встроенный WebView-мост, без API-ключа и без внешнего браузера. Победить Claude Code.**

### Наше Кредо

1. **Разработка 100% на телефоне** — никакого ПК, Termux + goshell.
2. **100% vibe coding** — человек управляет, код пишет LLM (DeepSeek).
3. **Тяжёлые кросс-сборки на GitHub Actions** — NDK, кросс-компиляция, часы CPU — в облако.

### Что в этом релизе

- **GOALS.md** — цели: победить Claude Code, MCP по максимуму, работа без ПК. §0.2 Наше Кредо, §11 Контроль качества, §12 Everything is plugin.
- **RULES.md** — правила проекта, включая #18 (универсальность над простотой) и #19 (Наше Кредо).
- **BUGS.md** — реестр багов BUG-001…006 из `dsh-builder` (bad object, YAML L111, FileNotFoundError, patch not found, corrupt patch, anchor not found).
- **RESURRECT.md** — холодный старт: где что лежит, что сделано, что осталось.
- **README.md** — обзор, отличия от Claude Code, компоненты, статус, Публикации, Автор.
- **bridge/** — Go-модуль: интерфейс `Transport`, OpenAI-handler (каркас), SSE-парсер (каркас), реестр источников (round-robin), заглушки `webview`/`browser`. `go build`/`go vet` — зелёные.

### Архитектура (зафиксирована)

```
DSH (плагин deepsick-адаптер)
   ↓ OpenAI-формат (/v1/chat/completions)
Go-сервер (внутри APK, goshell-android)
   ├─ MCP-сервер (файлы, shell, git, APK-сборка, DevTools, телефон)
   ├─ Реестр источников (аккаунты, API-ключи)
   ├─ SSE-парсер
   ├─ UI (React)
   ↓ мост (универсальный HTTP-сокет, правило #18)
WebView (Android, встроенный)
   ↓
chat.deepseek.com
```

### Ключевые решения

- **Транспорт:** `goshell-android` — Go-бинарь как `.so` в `jniLibs`, `Runtime.exec()`, без JNI/NDK.
- **Без внешнего браузера:** встроенный WebView, не Edge/Chrome, не CDP.
- **Универсальный мост:** HTTP-сокет (правило #18) — один механизм для WebView, browser (CDP), headless (CI). `addJavascriptInterface` не используется как единственный механизм.
- **MCP по максимуму:** файлы (SAF), shell, git, APK-сборка на телефоне, Mobile DevTools, управление телефоном.
- **Непрерывность:** auto-continue + умные паузы + архитектурная возможность нескольких источников (без обхода ToS).
- **Everything is plugin:** DSH не форкаем, только новый профиль `deepsick`. На уровне DSH — один плагин, внутри Go-сервера — плагинные MCP-инструменты.
- **MTProxy-паттерны:** multiple secrets → реестр источников, workers → пул WebView-профилей, stats port → панель здоровья.

### Чего нет у Claude Code

| | Claude Code | deepsick |
|---|---|---|
| Платформа | ПК / сервер | Android (APK) |
| Цена | Платная подписка | Бесплатно (веб-версия) |
| Сборка приложений | Нет | `make apk` на телефоне (~17 сек) |
| Mobile DevTools | Нет | DOM-инспектор, fetch, консоль |
| SAF-доступ к файлам | Через ФС | Через Unix-сокет |
| Управление телефоном | Нет | REST API (батарея, камера, Wi-Fi) |
| Разрешения | — | Только INTERNET + FOREGROUND_SERVICE |

### Что дальше

- Java-сторона WebView-моста (второй скрытый WebView + HTTP-сокет).
- Реализация `webview.Transport.Send` — POST на bridge, парсинг SSE.
- Реализация `browser.Transport` через CDP (как `web-login`).
- MCP-сервер: файлы + shell + APK-сборка.
- Mobile DevTools: DOM-инспектор, перехват fetch, консоль.

### Ссылки

- Builder: https://github.com/x2v0/dsh-builder
- Adapter: https://github.com/x2v0/dsh-deepsick
- Goshell: https://github.com/x2v0/goshell-android
- MTProxy (паттерны): https://github.com/x2v0/MTProxy
- Блог: https://x2v0.github.io/blog/
- Хабр (манифест): https://habr.com/ru/articles/1113902/
- Автор: https://x2v0.github.io/
