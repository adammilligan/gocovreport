# gocovreport

CLI-утилита для красивого терминального отчёта покрытия тестами в Go (в стиле `vitest --coverage`).

## Установка

```bash
go install github.com/adammilligan/gocovreport/cmd/gocovreport@latest
```

## Использование

Запустить тесты и вывести отчёт:

```bash
gocovreport run ./...
```

Прочитать уже готовый `coverprofile`:

```bash
gocovreport from-profile ./cover.out
```

