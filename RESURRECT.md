# RESURRECT.md — холодный старт

## Что строим

`deepsick` — бесплатный, непрерывный доступ к DeepSeek для работы над одним программным проектом, через встроенный WebView-мост, без API-ключа и без внешнего браузера. Победить Claude Code.

## Где что лежит

- `~/dsh-builder/` — сборка DSH под Android (YAML + `scripts/` + `patches/`).
- `~/dsh-deepsick/` — адаптер (`LlmAdapter` → `http://127.0.0.1:7788/v1`).
- `~/deepsick/` — **этот проект** (мост + APK).
- `~/dsh-final9/dist-artifact/` — распакованный артефакт DSH (из `dsh-builder`).
- `~/deepsick/ref/web-login/` — reference-клон `cv-superding/dsh-deepseek-web-login` (протокол PoW/SSE).

## Что сделано

1. **`dsh-builder`** — собирает DSH под Android (артефакт `45725287927`).
2. **`dsh-deepsick`** — адаптер (готов).
3. **`deepsick`** — создан, цель сформулирована, `GOALS.md` актуален, `v0.1.0` выпущен.
4. **`deepsick`-профиль** — добавлен в `$DSH_HOME/profiles/deepsick/cordis.patch.yml`.
5. **`dsh-deepsick`** — скопирован в `node_modules/@x2v0/dsh-deepsick` (в артефакте).
6. **Правила #14/#15** — не меняем, а добавляем; everything is plugin.

## Что осталось

### 1. MVP моста (`bridge/`)

- **Go-сервер** (на базе `goshell-android`) — отдаёт UI (DSH) и API (OpenAI-формат) на `127.0.0.1:8333`.
- **WebView-мост** — стучится в `chat.deepseek.com` (пул источников, капча).
- **SSE** — возвращает ответ в DSH.
- **MCP-сервер** — максимальный набор инструментов (файлы, shell, git, APK-сборка, DevTools, телефон).

### 2. Реестр источников (паттерны MTProxy)

- Multiple secrets → реестр источников (аккаунты, API-ключи).
- Workers → пул WebView-профилей.
- Stats port → панель здоровья источников.
- Random padding → имитация «человеческого» трафика.
- Тип, приоритет, лимиты, здоровье, WebView-профиль.
- Стратегии выбора: round-robin, по приоритету, по наименьшей загрузке.

### 3. APK (`app/`)

- Go-сервер (`goshell`) + WebView (DSH UI) + WebView-мост (DeepSeek) + MCP + DevTools.
- UI (React, адаптивный).

### 4. Динамические плагины DSH (опционально)

- Проблема: `dsh plugin add` + ручная запись в `cordis.patch.yml` + перезапуск.
- Обход для `deepsick`: один плагин (`@x2v0/dsh-deepsick`) + все инструменты через MCP внутри Go-сервера.
- Опционально: PR в DSH для динамической загрузки (как VS Code). Не блокер.

## Команды для старта

```
cd ~/deepsick
git pull
ls -la
cat GOALS.md
cat RULES.md
cat RESURRECT.md
```

## Как подключить `deepsick` к DSH (пошагово)

1. **Скопировать `deepsick`-адаптер** в `node_modules` артефакта:

```
cd ~/dsh-final9/dist-artifact
mkdir -p node_modules/@x2v0
cp -r ~/dsh-deepsick node_modules/@x2v0/dsh-deepsick
```

2. **Создать `cordis.patch.yml`** для профиля `deepsick`:

```
mkdir -p "$HOME/.dsh-sessions/profiles/deepsick"
cat > "$HOME/.dsh-sessions/profiles/deepsick/cordis.patch.yml" << 'EOF'
plugins:
  - name: '@deepseek-ai/dsh-web-app'
  - name: '@x2v0/dsh-deepsick'
    config:
      baseURL: 'http://127.0.0.1:7788/v1'
EOF
```

3. **Запустить DSH** с профилем `deepsick`:

```
cd ~/dsh-final9/dist-artifact
export ESBUILD_BINARY_PATH="$PWD/.esbuild-android/package/bin/esbuild"
export DSH_HOME="$HOME/.dsh-sessions"
node --import tsx/esm apps/cli/src/bin.ts --profile deepsick
```

## Ссылки

- Builder: https://github.com/x2v0/dsh-builder
- Adapter: https://github.com/x2v0/dsh-deepsick
- DeepSick: https://github.com/x2v0/deepsick
- Goshell (отправная точка): https://github.com/x2v0/goshell-android
- MTProxy (паттерны): https://github.com/x2v0/MTProxy
- Telegram-Android (структура): https://github.com/x2v0/Telegram-Android
- Блог: https://x2v0.github.io/blog/
