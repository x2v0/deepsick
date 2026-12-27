# GOALS.md — deepsick (v2)

> **GOALS** — стратегия. **ROADMAP.md** — тактика.
> **STEPS.md** — profiling (история, не трогаем).
> **AGENTS.md** — правила. **TEST.md** — как тестируем.

## 0. Супер-цель

**deepsick — вторая тень.** Он умеет на телефоне всё, что обычный человек:
открывать приложения, нажимать кнопки, читать текст с экрана, смотреть картинки и ролики,
слушать микрофон (китайскую речь в видео), анализировать, сохранять в логи и историю.
АБСОЛЮТНО ВСЁ.

## 1. Идеология — два слоя, два процесса

- **web deepseek** — для авторизации, капча-пазла. После — сворачивается в **пиксель 1×1** (скрыт, живёт).
- **deepsick** — основной процесс: **bridge**, **pipe** input/output deepsick ↔ deepseek.
- **bridge** — pipe: deepseek output → Termux → Termux output → deepsick input → **цикл замкнулся**.
- **PoW, весь GUI, идеологию — оставляем.**

## 2. Архитектура

`deepsick = sick + ctx`.

| Слой | Компонент | Что |
|---|---|---|
| **sick** | Go-сервер (goshell) | rw + web + shell allow, MCP 33, events, ws, android-api 71, safblob, shell, repository, ui |
| **webview-dbg** | CDP-клиент | Pages, Handler, JS, Eval, HTML, Query, Click, Type, DomTree, ws.go |
| **mesh** | `ygg` (Yggdrasil) | встроенный нод, 3 MCP (`mesh_status`/`mesh_lan`/`mesh_direct`) — кубик + `stc-go` плагин |
| **android-api** | 71 метод (Java) | `Process` + JSON-RPC — кубик + `stc-go` плагин |
| **bridge** | DeepSeek-мост | pipe input/output; PoW; GUI |
| **ctx** (новое) | вторая тень | всё, что умеет человек |

## 3. Минимальная цель (4 шага)

1. **Нажимать кнопки** в web deepseek (через `webview-dbg` — Query + Click).
2. **Paste deepseek output** в Termux window.
3. **Read Termux output** → **send** в deepsick input.
4. **Цикл замкнулся** — догнали Claude Code.

## 4. ИИ-клиенты

- **Сейчас:** DeepSeek web (free).
- **Потом:** Qwen (free), Perplexity (free).
- **Архитектурная возможность:** несколько источников (registry).

## 5. Что оставляем

- **PoW** (`x-ds-pow-response`, `x-hif-leim`).
- **GUI** (WebView, вкладки, чат).
- **Идеология** (два слоя, bridge, pipe).
- **stc-go** — ядро (Cordis на Go: fibers, revertible effects).
- **Старый deepsick** (v0.6.1) → `archive/` (потом удалим).

## 6. Что переписываем

- **bridge** (DeepSeek-мост) — **оставляем** как есть (PoW, GUI, идеология).
- **Кнопка ввода** — через `webview-dbg` (Query + Click), **не** семантический поиск в `inject.js`.
- **ctx** — вторая тень (новое): приложения, кнопки, экран, картинки, видео, микрофон, речь, логи, история.
- **from-scratch-to-APK** — перенести в deepsick (из goshell).

## 7. Что не делаем

- Не тащим DSH целиком (3M LOC, Electron, TS).
- Не используем Cordis/TS — только `stc-go` (Go) и MCP.
- Не пишем свой UI-фреймворк — только WebView + HTML/JS.

## 8. Контроль качества (Хипп)

- **Любая ошибка → тест** (`BUGS.md`).
- **Фикс без теста не принимается.**
- **CI:** тест падает на старом коде, проходит на новом.
- **Измерять, не гадать** — тест/лог/отчёт.

## 9. Ссылки

- `ROADMAP.md` — тактика (шаги).
- `STEPS.md` — profiling (история).
- `AGENTS.md` — правила.
- `TEST.md` — философия тестирования.
- `GOALS_OLD_v2.md` — старая стратегия (v0.6.x).
- `README.md` — что умеет.
- `docs/IPC-v1.md` — контракт Go ↔ Java (если есть).
