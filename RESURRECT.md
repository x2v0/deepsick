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

## Что сделано

1. **APK собирается** (`cd app && make apk` или `make dist` из корня). Размер ~2.8 MB.
2. **Скрытый WebView** (`dsWebView`) грузит `chat.deepseek.com` и перехватывает токен.
3. **JS-мост** (`AndroidBridge`) передает токен и куки в Go-сервер (`/api/auth`).
4. **Скрытие после логина** — по сигналу `onLoginSuccess()` WebView с DeepSeek уходит в фон, возвращая UI DSH (пока заглушка Go).
5. **Go-сервер** принимает задачи от DSH (`/v1/chat/completions`), кладет в очередь (`promptCh`), читает чанки (`chunkCh`).
6. **`wta` 4.2** — `assets` для `type: custom` (наш патч). `inject.js` попадает в APK.
7. **`GOALS.md`** — архитектура: `stc-go` ядро, host+client плагины, MCP, WASM hot-reload.
8. **`GOALS_OLD.md`** — старые цели (сохранены для истории).

## 🎯 Следующий шаг (начни отсюда)

**Фаза 2 — Тестирование Split Screen.**
Мы перешли на архитектуру разделенного экрана (60% наш UI, 40% WebView DeepSeek). Это решает проблему засыпания Android и позволяет визуально контролировать процесс.

1. **Проверить верстку:** Открыть APK, убедиться, что вкладки на месте, а снизу виден DeepSeek.
2. **Тест отправки:** Отправить сообщение из UI. Текст должен появиться в нижнем окне. Если кнопка не нажимается скриптом (баг React `isTrusted`), нажать её вручную.
3. **Проверка парсера:** Убедиться, что ответ (без блоков THINK) приходит в верхнее окно (наш UI).

## 💡 Важные архитектурные решения (зафиксировано)

- **Никакого WASM для PoW.** WebView делает всё сам.
- **`stc-go` — ядро.** Управляет плагинами (fibers).
- **Java-мост** используется для передачи логов и токенов (`AndroidBridge`).


**Фаза 0 — Диагностика.** Два независимых трека, можно параллельно.

### Трек A: `stc-go` (ядро)

```bash
cd ~
git clone https://github.com/0xdenny218/stc-go.git
cd stc-go
ls -la && cat go.mod
go test -race ./...
ls -la examples/plugin-http/
cat examples/plugin-http/README.md | head -40
```

**Цель:** убедиться, что `stc-go` собирается, тесты проходят, пример работает. Понять API (`Load`, `Dispose`, `Inject`, `Effect`).

### Трек B: реальный `fetch` DeepSeek

Добавить в `app/android/app/src/main/assets/inject.js` хук на `window.fetch` (только для URL с `/api/v0/`), чтобы увидеть **точный** запрос, который DeepSeek шлёт сам:

- URL, метод, заголовки (`Authorization`, `x-hif-*`, `x-ds-pow-response`), тело.
- Пересобрать: `make dist`, установить, залогиниться, отправить сообщение в DeepSeek.
- Снять лог: `rish -c "logcat -c" && rish -c "logcat -s DeepSick:*"`.

**Цель:** получить реальный формат запроса (PoW, SSE, tool calling), чтобы затем реализовать его в Go (адаптация `dsh-deepseek-web-login`).

**После Фазы 0** — перейти к Фазе 1 (ядро `stc-go` + пустой UI).

## Что осталось (Фаза 0 и далее)

### Фаза 0. Диагностика (1–2 дня)
- [ ] Склонировать `stc-go`, собрать, запустить тесты (`go test -race ./...`).
- [ ] Перехватить **реальный** `fetch` DeepSeek: добавить в `inject.js` хук на `window.fetch` (только для `/api/v0/`), отправить сообщение в DeepSeek, снять `logcat` — получить URL, заголовки, тело, PoW.
- [ ] Прочитать `examples/plugin-http` в `stc-go` — понять, как выглядит fiber-based HTTP-сервер.

### Фаза 1. Ядро (`stc-go` + пустой UI) — 3–5 дней
- [ ] Создать `deepsick-core/` (Go-приложение на `stc-go`).
- [ ] Реализовать HTTP-сервер (UI + RPC).
- [ ] Реализовать WebView (HTML/JS, тёмная тема, вкладки).
- [ ] Реализовать пустые fibers для `dsh-deepseek`, `mtapi`, `webview-dbg`, `goshell`.
- [ ] Собрать APK через `wta`, проверить, что UI открывается.

### Фаза 2. DeepSeek-мост — 5–10 дней
- [ ] Host half (Go): реальный `fetch` к DeepSeek (PoW, SSE), парсинг, tool calling (адаптация `dsh-deepseek-web-login`).
- [ ] Client half (HTML/JS): вкладка чата с DeepSeek.
- [ ] Проверка end-to-end: DSH → мост → DeepSeek → ответ.

### Фаза 3. `webview-dbg` — 5–7 дней
- [ ] Универсальный дебаггер WebView: `/debug`, `/devtools/json`, JS Logs, Playwright (с мок-GUI).

### Фаза 4. `mtapi` — 5–7 дней
- [ ] REST API к Android (30+ эндпоинтов), как зависимость.

### Фаза 5. `goshell` — 3–5 дней
- [ ] Файлы (SAF), shell, APK-сборка.

### Фаза 6. Полировка + релиз — 3–5 дней
- [ ] WASM hot-reload (TinyGo, `stc-go/wasm`).
- [ ] MCP-сервер.
- [ ] Тесты (`go test`, `node --test`).
- [ ] Релиз APK (`v1.0.0`).

## Команды для старта

```bash
# Сборка APK
cd ~/deepsick && make dist

# Установка
termux-open dist/deepsick-0.1.0.apk

# Логи
rish -c "logcat -c" && rish -c "logcat -s DeepSick:*"
```

## Ссылки

- `GOALS.md` — текущая архитектура.
- `GOALS_OLD.md` — старые цели.
- `RULES.md` — правила (#0–#22).
- `BUGS.md` — реестр багов.
- `README.md` — краткое описание.

## Память (из статьи unnatural_GIS, Хабр, дек 2026)

Системы для изучения перед выбором:
- **Hermes** — USER.md + MEMORY.md + session_search (SQLite FTS5).
- **OpenViking** — 3 уровня: L0 аннотация / L1 обзор / L2 полный текст.
- **Hindsight** — recall (похожие случаи) + reflect (объяснение).
- **Markdown-база** — локальные `.md` файлы с `[[links]]` для простой навигации без БД.
- **Временная валидность** — хранить `valid_at`/`invalid_at` в базе (например, SQLite), чтобы отличать действующие правила от отмененных.
- **Mem0** — извлечение фактов, а не переписки целиком.
- **Honcho** — представления об участниках разговора.

**Выбор по вопросу:**
- «Где это решали?» → OpenViking.
- «Что тогда помогло?» → Hindsight.
- «Кто отвечал на дату?» → Graphiti.
- «Что команда знает?» → GBrain.
- «Что клиент сказал?» → Mem0.
- «Как ему лучше объяснить?» → Honcho.

**Для deepsick:** начать с простых `.md` файлов + SQLite FTS5. Временная валидность — добавить поля в SQLite. Векторный поиск — опционально позже.
**Перед выбором:** прогнать тест #24 (отменённое решение). Место ошибки важнее результата.
