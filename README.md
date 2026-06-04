# DiaCalc

Минимальный локальный MVP калькулятора питания и инсулина для Windows.

## Запуск

```powershell
go run ./cmd/diacalc
```

Откройте:

```text
http://127.0.0.1:4787
```

База SQLite создается автоматически:

```text
data/diacalc.db
```

## Проверка

```powershell
go test ./...
```

## Документы

- Архитектура MVP: `docs/mvp-architecture.md`
- Журнал разработки: `docs/development-log.md`
- Пример JSON для импорта продуктов: `docs/product-import-example.json`
