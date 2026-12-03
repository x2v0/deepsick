# RESURRECT.md — холодный старт

## Где что лежит
- `~/deepsick/` — корень проекта (репозиторий).
- `~/deepsick/app/` — исходники APK (сгенерированы через `goshell init.sh`).
  - `app/android/.../MainActivity.java` — логика двух WebView (DSH + скрытый DeepSeek).
  - `app/go/cmd/server/main.go` — Go-сервер внутри APK (очередь, эндпоинты, SSE).
- `~/deepsick/bridge/` — отдельный Go-модуль (ядро, тестируется на ПК).
- `~/deepsick/ref/goshell/` — клон шаблона `goshell-android`.
- `~/w2a/bin/wta` — сборщик APK на телефоне (используется в `make apk`).

## Что сделано
1. **APK собирается** (`cd app && make apk`). Размер ~2.7 MB.
2. **Скрытый WebView** (`dsWebView`) грузит `chat.deepseek.com` и перехватывает токен.
3. **JS-мост** (`AndroidBridge`) передает токен и куки в Go-сервер (`/api/auth`).
4. **Скрытие после логина** — по сигналу `onLoginSuccess()` WebView с DeepSeek уходит в фон, возвращая UI DSH.
5. **Go-сервер** принимает задачи от DSH (`/v1/chat/completions`), кладет в очередь.

## Что осталось
### 1. JS-логика отправки запросов
Сейчас скрипт в `MainActivity.java` только опрашивает `/api/pending`. Нужно добавить `fetch` к `chat.deepseek.com/api/v0/chat/completion`, который будет:
- Отправлять `Authorization: Bearer <token>`.
- Отправлять `aws-waf-token` из куки.
- Решать PoW (через `sha3_wasm_bg.wasm`).
- Читать SSE и отправлять куски обратно в Go (`/api/chunk`).

### 2. MCP-сервер
Реализовать инструменты (файлы, shell, APK-сборка) внутри Go-сервера.

## Команды для старта
```bash
cd ~/deepsick/app
make apk && termux-open build/deepsick.apk
```
