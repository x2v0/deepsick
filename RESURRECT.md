# RESURRECT.md — холодный старт

## Что строим

`deepsick` — бесплатный, бесконечный, непрерывный доступ к DeepSeek через WebView-мост (50 аккаунтов, puzzle-капча, единый диалог).

## Где что лежит

- `~/dsh-builder/` — сборка DSH под Android (YAML + `scripts/` + `patches/`).
- `~/dsh-deepsick/` — адаптер (`LlmAdapter` → `http://127.0.0.1:7788/v1`).
- `~/deepsick/` — **этот проект** (мост + APK).

## Что сделано

1. **`dsh-builder`** — собирает DSH под Android (артефакт `45725287927`).
2. **`dsh-deepsick`** — адаптер (готов).
3. **`deepsick`** — создан, цель сформулирована.

## Что осталось

### 1. MVP моста (`bridge/`)
- `mtapi` — локальный HTTP-сервер (`/v1/chat/completions`).
- WebView — открывает `chat.deepseek.com`, проходит капчу.
- SSE — возвращает ответ в DSH.

### 2. Менеджер аккаунтов
- 50 аккаунтов (email + алиасы + домены).
- Переключение при лимите.
- Единый диалог.

### 3. APK (`app/`)
- WebView + мост + DSH.
- UI (React, адаптивный).

## Команды для старта

```bash
cd ~/deepsick
git pull
ls -la
cat GOALS.md
```

## Ссылки

- Builder: https://github.com/x2v0/dsh-builder
- Adapter: https://github.com/x2v0/dsh-deepsick
- DeepSick: https://github.com/x2v0/deepsick
