# RESURRECT.md — холодный старт

## Где что лежит

- `~/deepsick/` — корень проекта (репозиторий).
- `~/deepsick/app/` — исходники APK (сгенерированы через `goshell init.sh`).
  - `app/android/.../MainActivity.java` — логика двух WebView (DSH + скрытый DeepSeek).
  - `app/go/cmd/server/main.go` — Go-сервер внутри APK (очередь, эндпоинты, SSE).
- `~/deepsick/bridge/` — отдельный Go-модуль (ядро, тестируется на ПК).
- `~/deepsick/ref/goshell/` — клон шаблона `goshell-android`.
- `~/w2a/bin/wta` — сборщик APK на телефоне (используется в `make apk`).
- `~/stc-go/` — Cordis на Go (ядро композиции плагинов). **Склонировать:** `git clone https://github.com/0xdenny218/stc-go.git`.


## ✅ Что сделано (Фаза 2 закрыта)
1. **Тап в DeepSeek работает** — кнопка отправки ищется через DOM (`svg` внутри `textarea`), клик происходит программно через `sendBtn.click()`. Нативный `MotionEvent` больше не нужен.
2. **`dsWebView` скрыт (1x1 пиксель)** — DeepSeek работает в фоне, не занимая экран.
3. **Парсер SSE (V22)** — корректно отсекает Chain of Thought (мысли), собирает только финальный `RESPONSE` и шлет в Go-сервер.
4. **Желтая кнопка Logs** — временно работает (принудительно `bringToFront()`), позже уберем и переведем логи в Web UI.
5. **Сборка APK** — `make install` собирает и ставит на телефон (~18 секунд).

## 🎯 Следующий шаг (Фаза 3)
**Перевод логов в Web UI и MCP.**
1. Сделать `/api/logs` в Go-сервере (ring buffer) и вкладку "Логи" в `app.js`, чтобы убрать желтую кнопку.
2. Начать интеграцию MCP-сервера (`/mcp`) для инструментов (файлы, shell).
3. Умные паузы (антифлуд) для DeepSeek.

## ✅ Что сделано (v0.5.1)
1. **Логи в Web UI** — `/api/logs` (ring buffer 500 строк) + поллинг в `app.js`. Вкладка «Логи» работает.
2. **Сборка релиза** — `make release` в корне (собирает APK, пушит в GitHub Release).
3. **Мост V22** — парсер SSE с отсечением CoT (Chain of Thought).

## 🔴 Текущая проблема (требует внимания)
**Вывод в чат не работает.** В логах есть `[POLLER_V22] GOT PROMPT`, но нет `[TAP] Found button` и нет `[V22] Hooked XHR`. Причина: селектор кнопки отправки в DeepSeek изменился, тап не срабатывает.
**Что пробовали:**
- `MotionEvent` (Native Tap) — не сработал в React.
- `sendBtn.click()` по SVG (v0.4.0) — работало, но сейчас кнопка не находится.
- Широкий поиск по DOM — тоже не нашёл.

**Следующий шаг:**
1. Вывести в лог `taRect` (координаты textarea) и все `button`/`svg` рядом (через `console.log`).
2. Увидеть реальную структуру DOM DeepSeek (возможно, кнопка внутри `shadow-root` или `iframe`).
3. Написать точный селектор (по `data-testid` или `aria-label`).

## 🔧 Инфраструктура
- `make install` — сборка + установка APK.
- `make release` — сборка + GitHub Release (обновляет `wta.yaml` версию — **TODO**).
