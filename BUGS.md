# BUGS.md — реестр багов и инцидентов

**Принцип:** любая ошибка → тест. Каждый инцидент фиксируется: что произошло, почему не поймали, какой тест добавлен.

Формат записи:

```
## BUG-NNN: краткое описание

- **Дата:** YYYY-MM-DD
- **Где:** проект / файл / шаг
- **Что произошло:** ...
- **Почему не поймали:** ...
- **Тест:** ... (файл, имя теста)
- **Статус:** open / fixed / wontfix
```

---

## BUG-001: `git clone` в Termux падает с `bad object`

- **Дата:** 2026-12-02
- **Где:** `dsh-builder`, шаг клонирования `dsh-node-addon-require-builtin`
- **Что произошло:** `Receiving objects: 100%` → `fatal: bad object a58d3599...` → `remote did not send all necessary objects`. Клон не создаётся, сборка падает.
- **Почему не поймали:** в CI (ubuntu-latest) клон работает; проблема только в Termux (FUSE/fsync/версия Git). Локальный запуск не был покрыт тестом.
- **Тест:** в CI добавить шаг `git clone --depth 1 <repo> /tmp/test-clone && git -C /tmp/test-clone fsck --full` — если падает, значит клон-транспорт сломан. Для Termux — отдельный smoke-тест: `git clone` в `$HOME` (ext4, не FUSE) + `git fsck`.
- **Статус:** fixed (обход через `gh api` / ZIP; для CI — клон работает)

## BUG-002: `Invalid workflow file L111` в `build-dsh.yml`

- **Дата:** 2026-12-02
- **Где:** `dsh-builder`, `.github/workflows/build-dsh.yml`
- **Что произошло:** YAML-парсер ругался на строку 111. Причина — многострочная Python-строка `new_code = '''...'''` внутри `run: |` блока, отступы которой не совпадали с YAML-уровнем.
- **Почему не поймали:** не было шага валидации YAML перед пушем.
- **Тест:** в CI добавить шаг `python3 -c "import yaml; yaml.safe_load(open('.github/workflows/build-dsh.yml'))"` — если YAML невалиден, падает до запуска workflow. Локально — тот же шаг перед `git push`.
- **Статус:** fixed (инлайн-heredoc'и вынесены в `scripts/`)

## BUG-003: `FileNotFoundError` для `scripts/*.py` в CI

- **Дата:** 2026-12-02
- **Где:** `dsh-builder`, шаг `Patch flock for Android`
- **Что произошло:** `actions/checkout` клонирует `deepseek-ai/deepseek-harness` в `$GITHUB_WORKSPACE`, а скрипты лежат в `x2v0/dsh-builder`. В рабочей директории их нет.
- **Почему не поймали:** не было проверки, что все файлы, на которые ссылается YAML, существуют в рабочей директории CI.
- **Тест:** в CI добавить шаг: распарсить YAML, найти все `builder/scripts/*.py` и `builder/patches/*.patch`, проверить `os.path.exists`. Если чего-то нет — падать с понятной ошибкой.
- **Статус:** fixed (добавлен второй `actions/checkout` для `x2v0/dsh-builder` в `builder/`)

## BUG-004: `patch not found` для `require-builtin-android.patch`

- **Дата:** 2026-12-02
- **Где:** `dsh-builder`, `scripts/build_require_builtin.py`
- **Что произошло:** скрипт искал патч в `GITHUB_WORKSPACE` (harness), а патч лежит в `builder/patches/`.
- **Почему не поймали:** путь к патчу не был покрыт тестом; скрипт запускался только в CI, где ошибка проявилась.
- **Тест:** unit-тест для функции поиска патча: замокать `GITHUB_WORKSPACE`, положить патч в `builder/patches/`, проверить, что функция находит его. Плюс negative-тест: патча нет → понятная ошибка.
- **Статус:** fixed (поиск в `builder/patches/`)

## BUG-005: `corrupt patch` в `require-builtin-android.patch`

- **Дата:** 2026-12-02
- **Где:** `dsh-builder`, `patches/require-builtin-android.patch`
- **Что произошло:** `git apply` ругался `corrupt patch at ...:24`. Патч был сгенерирован вручную (hunk-заголовки не совпадали с количеством строк).
- **Почему не поймали:** патч не проверялся `git apply --check` перед коммитом.
- **Тест:** в CI добавить шаг: для каждого `patches/*.patch` запустить `git apply --check` на чистом клоне целевого репо. Если патч не применяется — падать.
- **Статус:** fixed (заменён на anchor-based `replace()` в скрипте; патч больше не используется)

## BUG-006: `anchor not found` в `runtime_context/platform.cc`

- **Дата:** 2026-12-02
- **Где:** `dsh-builder`, `scripts/build_require_builtin.py`
- **Что произошло:** анкор (строка кода) не найден в текущем HEAD upstream. Код изменился с момента #9093.
- **Почему не поймали:** анкоры не проверялись против HEAD upstream перед сборкой.
- **Тест:** в CI добавить шаг: клонировать upstream, проверить, что каждый анкор из `build_require_builtin.py` присутствует в файле. Если нет — вывести diff и упасть с понятной ошибкой.
- **Статус:** open (нужен фикс анкора под текущий HEAD)

---

## Как добавить запись

1. Ошибка произошла → создать запись `BUG-NNN`.
2. Описать: что, где, почему не поймали.
3. Добавить тест (или описать, какой тест нужен).
4. CI проверяет: тест падает на старом коде и проходит на новом.
5. Статус: `fixed` только после того, как тест в CI зелёный.
