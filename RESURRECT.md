# RESURRECT.md — холодный старт

## Что строим

`deepsick` — бесплатный, бесконечный, непрерывный доступ к DeepSeek через WebView-мост (50 аккаунтов, puzzle-капча, единый диалог).

## Где что лежит

- `~/dsh-builder/` — сборка DSH под Android (YAML + `scripts/` + `patches/`).
- `~/dsh-deepsick/` — адаптер (`LlmAdapter` → `http://127.0.0.1:7788/v1`).
- `~/deepsick/` — **этот проект** (мост + APK).
- `~/dsh-final9/dist-artifact/` — распакованный артефакт DSH (из `dsh-builder`).

## Что сделано

1. **`dsh-builder`** — собирает DSH под Android (артефакт `45725287927`).
2. **`dsh-deepsick`** — адаптер (готов).
3. **`deepsick`** — создан, цель сформулирована.
4. **`deepsick`-профиль** — добавлен в `$DSH_HOME/profiles/deepsick/cordis.patch.yml`.
5. **`dsh-deepsick`** — скопирован в `node_modules/@x2v0/dsh-deepsick` (в артефакте).
6. **Правила #14/#15** — не меняем, а добавляем; everything is plugin.

## Что осталось

### 1. MVP моста (`bridge/`)
- `mtapi` — **не нужен** (заменён на Go-сервер из `goshell`).
- **Go-сервер** (на базе `goshell-android`) — отдаёт UI (DSH) и API (OpenAI-формат) на `127.0.0.1:8333`.
- **WebView-мост** — стучится в `chat.deepseek.com` (50 аккаунтов, капча).
- **SSE** — возвращает ответ в DSH.

### 2. Менеджер аккаунтов
- 50 аккаунтов (email + алиасы + домены).
- Переключение при лимите.
- Единый диалог.

### 3. APK (`app/`)
- Go-сервер (`goshell`) + WebView (DSH UI) + WebView-мост (DeepSeek).
- UI (React, адаптивный).

## Команды для старта

```bash
cd ~/deepsick
git pull
ls -la
cat GOALS.md
cat RULES.md
```

## Как подключить `deepsick` к DSH (пошагово)

1. **Скопировать `deepsick`-адаптер** в `node_modules` артефакта:
   ```bash
   cd ~/dsh-final9/dist-artifact
   mkdir -p node_modules/@x2v0
   cp -r ~/dsh-deepsick node_modules/@x2v0/dsh-deepsick
   ```

2. **Создать `cordis.patch.yml`** для профиля `deepsick`:
   ```bash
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
   ```bash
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
