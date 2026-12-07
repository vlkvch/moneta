# moneta

**Русский** | [English](README.en.md)

Монета — это утилита командной строки для конвертации валют в белорусские рубли. Программа использует курсы Национального банка Республики Беларусь.

## Использование

Справку по использованию можно получить при помощи опции `-h`/`--help`.

```
Usage: moneta [option...] <currency code> <amount>

Options:
  -force
        Refresh cache.
  -quiet
        Display less output.
```

При первом запуске данные загружаются из сети и потом сохраняются в кеше на диске.

Примеры:

```shell-session
$ moneta usd 100
$ moneta 50 cny
```

## Компиляция

```shell-session
$ go build -trimpath -ldflags '-s -w' -o moneta .
```

## Лицензия

MIT
