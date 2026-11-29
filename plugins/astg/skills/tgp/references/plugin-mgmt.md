# Установка и обновление плагинов tgp

Плагины и скилы распространяются вместе: пакет `<имя>.tgp` + архив скилов.
Скилы плагина устанавливаются в скилы агента при установке пакета.

## Просмотр и установка

```bash
tg pkg add https://github.com/seniorGolang/tgp-go            # весь набор
tg pkg add https://github.com/seniorGolang/tgp-go:server     # один плагин
tg pkg add https://github.com/seniorGolang/tgp-go --all --force   # переустановка
tg pkg add file:///path/to/dist --all --force                # локальная сборка
tg pkg list                                                  # что установлено
```

- Зависимости ставятся автоматически: `…:server` тянет `astg` (он нужен всем
  генераторам). Проблемы состава — SKILL.md, «Состав окружения».
- Переустановка/обновление — тот же `tg pkg add` с `--force` (со скриптами
  установки — без подтверждения; без `--force` установщик показывает скрипт).
- Версии и изменения — `changelog` релиза; скилы описывают поведение своей версии.

## Скилы: раскладка и переустановка

```bash
tg pkg skills install                          # перепубликовать скилы установленных пакетов
tg pkg skills install --skills-targets agents,claude   # выбор targets
tg pkg skills install --skills-mkdir           # создавать недостающие каталоги
tg pkg prune                                   # снести старые версии пакетов (и их скилы)
```

Targets: `agents` (`~/.agents/skills`, дефолт), `claude`, `cursor`, `codex`.
Публикация — копия каталога скила целиком.

## Миграция с набора `tgp-*` (до объединения в один скил)

Единый скил — `tgp` (ставится с пакетом `astg`). Старые имена
(`tgp-contracts`, `tgp-server`, `tgp-client-go`, `tgp-client-ts`, `tgp-swagger`,
`tgp-kafka-pub-go`, `tgp-kafka-sub-go`, `tgp-mcp-server`, `tgp-astg-db`,
`tgp-astg-hook`, `tgp-astg-json`, `tgp-init-go`, `tgp-pipeline`) при обновлении
удаляет post_install-скрипт пакета astg автоматически.

Если копии остались (ручное копирование в не-дефолтные targets, установка из
локальной сборки `tg plugin build` — её манифест скриптов не содержит):

```bash
for t in .agents .claude .cursor .codex; do
  d="$HOME/$t/skills"; [ -d "$d" ] || continue
  for n in tgp-contracts tgp-pipeline tgp-server tgp-client-go tgp-client-ts \
           tgp-swagger tgp-kafka-pub-go tgp-kafka-sub-go tgp-mcp-server \
           tgp-astg-db tgp-astg-hook tgp-astg-json tgp-init-go; do
    rm -rf "$d/$n"
  done
done
tg pkg prune
```

Особенность локальной переустановки **той же версии**: скан установщика находит
старые скилы в scope-каталоге (`~/.tg/scopes/<scope>/skills/<плагин>/<версия>/tgp-*`)
и переопубликует их — при локальной миграции зачисти и scope-каталоги (в релизе
с новой версией проблемы нет: скан смотрит каталог новой версии).

## Справка по плагинам

```bash
tg plugin doc astg        # полный каталог аннотаций
tg plugin doc server      # и т.д. для каждого плагина
```

`tg plugin doc <имя>` может открыть интерактивный селектор, если плагин
зарегистрирован в нескольких каталогах — не жди его, справка скила самодостаточна.

## Локальный цикл разработки плагина (в репозитории tgp-go)

```bash
tg plugin build && tg pkg add file://"$PWD"/dist --all --force
```

Не собирать плагины вручную (wasm/manifest генерируются):
`go generate` в `plugins/<имя>` делает манифест + `GOOS=wasip1 GOARCH=wasm` сборку.
Линт/тесты с build-тегами: `pluginInfo` — через `-tags pluginInfo`; wasip1 — только
через `GOOS=wasip1 GOARCH=wasm`.

## Верификация после установки

1. `tg pkg list` — нужные пакеты установлены.
2. `~/.agents/skills/tgp/SKILL.md` существует (скил опубликован).
3. Прогнать одну генерацию в тестовом каталоге.
