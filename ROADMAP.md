# ROADMAP.md — deepsick (v2)

> **GOALS.md** — стратегия. **ROADMAP.md** — тактика.
> **STEPS.md** — profiling (история, не трогаем).

## Фаза 0: Архив старого

- [ ] Старый deepsick (v0.6.1) → `archive/` (потом удалим).
- [ ] `from-scratch-to-APK` — перенести в deepsick (из goshell).

## Фаза 1: sick + webview-dbg

- [ ] `sick` (из goshell) — базис APK: `rw` + `web` + `shell allow`.
- [x] **Все кубики goshell = `ctx`-плагины (`stc-go` fibers)** — архитектура (пример: `mesh`; `android-api`, `dns`, `github`, `fs`, `events`, `safblob`, `webview-dbg` — ✅; `shell`, `mcp` — TODO)
- [x] `mesh` (`ygg`) — кубик (sick, 3 MCP) + `stc-go` плагин (deepsick) — ✅
- [x] `android-api` (71) — кубик (sick) + `stc-go` плагин (deepsick) — ✅
- [x] `webview-dbg` — CDP-клиент (`Query`, `Click`, `DomTree`, `Eval`) — ✅ (`goshell-plugins/webview-dbg` + `/api/devtools/json`).
- [ ] PoW, GUI, идеология — оставляем.
- [ ] `stc-go` — оставляем (ядро).
- [ ] `bridge` — оставляем (PoW, GUI, идеология).

## Фаза 2: Минимальная цель (4 шага)

- [ ] 1. Нажимать кнопки в web deepseek (`webview-dbg` Query + Click).
- [ ] 2. Paste deepseek output в Termux window.
- [ ] 3. Read Termux output → send в deepsick input.
- [ ] 4. Цикл замкнулся — догнали Claude Code.

## Фаза 3: Вторая тень (всё, что умеет человек)

- [ ] Открывать приложения, нажимать кнопки.
- [ ] Читать текст с экрана, смотреть картинки и ролики.
- [ ] Слушать микрофон, китайскую речь в видео.
- [ ] Анализировать, сохранять в логи и историю.

## Фаза 4: ИИ-клиенты

- [ ] DeepSeek web (free) — сейчас.
- [ ] Qwen (free) — потом.
- [ ] Perplexity (free) — потом.
- [ ] Registry источников.

## Фаза 5: Тесты (Хипп)

- [ ] Любая ошибка → тест. `BUGS.md`.
- [ ] Фикс без теста не принимается.
- [ ] CI: тест падает на старом коде, проходит на новом.

## Ссылки

- `GOALS.md` — стратегия.
- `STEPS.md` — profiling (история).
- `AGENTS.md` — правила.
- `TEST.md` — философия тестирования.
- `GOALS_OLD_v2.md` — старая стратегия (v0.6.x).

