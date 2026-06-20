# DiaCalc

DiaCalc is a local nutrition and insulin calculation helper for Windows. It is built as a small Go application with an embedded web interface and a local SQLite database.

The project is currently an early beta/MVP. It is suitable for testing the workflow, validating calculations and collecting feedback, but it is not a certified medical device.

## Important Disclaimer

DiaCalc does not provide medical advice and does not replace a doctor, diabetes educator or certified medical device. All calculations are based on coefficients entered by the user. Always verify doses independently and follow the treatment plan agreed with your healthcare professional.

## Current Features

- Local SQLite database.
- Product catalog with search, categories, create/edit/delete and JSON import.
- Manual dishes with nutrition values per 100 g.
- Meal calculator by weight.
- Carbs, protein, fat, bread units and protein-fat units.
- Insulin calculation for food and glucose correction.
- Configurable ICR, ISF, target glucose, rounding step, bread units and protein-fat units.
- Meal history with repeat and delete actions.
- JSON export of local data through `/api/export`.

## Run Locally

Requirements:

- Go 1.23+
- Windows is the primary target

Run:

```powershell
go run ./cmd/diacalc
```

Open:

```text
http://127.0.0.1:4787
```

The SQLite database is created automatically:

```text
data/diacalc.db
```

## Build Windows Executable

```powershell
.\scripts\build-windows.ps1
```

The executable is written to:

```text
dist/diacalc.exe
```

## Test

```powershell
go test ./...
```

If Go cache permissions are restricted on your machine, set `GOCACHE` to a local folder before running tests:

```powershell
$env:GOCACHE = "$PWD\.gocache"
go test ./...
```

## Data Backup

Open this URL while the app is running:

```text
http://127.0.0.1:4787/api/export
```

Save the JSON output as a backup. Full restore is planned but not implemented yet.

## Roadmap Before Wider Release

- Composite dishes from ingredients.
- Full JSON backup restore.
- CSV export for meal history.
- CSV product import.
- Date filters for history.
- UUID/ULID identifiers instead of timestamp-based IDs.
- Extract database migrations from `internal/storage/db.go`.
- Service/storage tests.
- Desktop shell and installer.

## License

MIT. See [LICENSE](LICENSE).
