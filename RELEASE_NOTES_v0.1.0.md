## deepsick v0.1.0 — MVP

**Бесплатный, непрерывный доступ к DeepSeek для работы над одним программным проектом — через встроенный WebView-мост, без API-ключа и без внешнего браузера.**

### Что в этом релизе

- **GOALS.md** — цели: победить Claude Code, MCP по максимуму, работа без ПК.
- **RESURRECT.md** — холодный старт: где что лежит, что сделано, что осталось.
- **README.md** — обзор, отличия от Claude Code, компоненты, статус.

### Архитектура (зафиксирована)

```
DSH (плагин deepsick-адаптер)
   ↓ OpenAI-формат (/v1/chat/completions)
Go-сервер (внутри APK, goshell-android)
   ├─ MCP-сервер (файлы, shell, git, APK-сборка, DevTools, телефон)
   ├─ Реестр источников (аккаунты, API-ключи)
   ├─ SSE-парсер
   ├─ UI (React)
   ↓ мост (HTTP / JS-интерфейс)
WebView (Android, встроенный)
   ↓
chat.deepseek.com
```

### Ключевые решения

- **Транспорт:** `goshell-android` — Go-бинарь как `.so` в `jniLibs`, `Runtime.exec()`, без JNI/NDK.
- **Без внешнего браузера:** встроенный WebView, не Edge/Chrome, не CDP.
- **Без Node-плагинов как транспорт:** `web-login`/`irerc` — только референс протокола (PoW, SSE, tool calls).
- **MCP по максимуму:** файлы (SAF), shell, git, APK-сборка на телефоне, Mobile DevTools, управление телефоном.
- **Непрерывность:** auto-continue + умные паузы + архитектурная возможность нескольких источников (без обхода ToS).
- **Everything is plugin:** DSH не форкаем, только новый профиль `deepsick`.

### Чего нет у Claude Code

| | Claude Code | deepsick |
|---|---|---|
| Платформа | ПК / сервер | Android (APK) |
| Цена | Платная подписка | Бесплатно (веб-версия) |
| Сборка приложений | Нет | `make apk` на телефоне (~17 сек) |
| Mobile DevTools | Нет | DOM-инспектор, fetch, консоль |
| SAF-доступ к файлам | Через ФС | Через Unix-сокет |
| Управление телефоном | Нет | REST API |

### Что дальше

- MVP моста: Go-сервер + WebView + SSE на одном аккаунте.
- Реестр источников (round-robin, приоритет, здоровье).
- MCP-сервер: файлы + shell + APK-сборка.
- Mobile DevTools: DOM-инспектор, перехват fetch, консоль.
- APK: `make apk` на телефоне.

### Ссылки

- Builder: https://github.com/x2v0/dsh-builder
- Adapter: https://github.com/x2v0/dsh-deepsick
- Goshell: https://github.com/x2v0/goshell-android
- Блог: https://x2v0.github.io/blog/
