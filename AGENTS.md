# Repository Guidelines

## Project Structure & Module Organization
The Go entry point lives in `main.go`, which retrieves Alpha Vantage daily CSV data and prints a digest. `old_main.go` preserves the prior JSON-based client for reference; keep it out of production builds. Sample output currently sits in `apple.txt`; treat it as disposable debug output. Add new Go packages under `internal/` or `pkg/` as the code grows, and co-locate any `*_test.go` files with the source they cover.

## Build, Test, and Development Commands
Use `ALPHAVANTAGE_API_KEY=your_key go run main.go` to exercise the fetcher locally. `go build -o bin/market-fetcher` produces a binary for reuse—ensure the `bin/` directory stays untracked. Run `go fmt ./...` before committing to keep formatting consistent, and `go test ./...` to execute the eventual unit tests. Respect Alpha Vantage’s 5 calls/minute limit; the `time.Sleep` in `main.go` is intentional.

## Coding Style & Naming Conventions
Stick with idiomatic Go conventions: tabs for indentation, camelCase for locals, and UpperCamelCase for exported identifiers. Keep files narrowly scoped and group related API clients or models into dedicated packages. Run `go fmt` and `go vet ./...` to catch formatting drift and obvious mistakes before opening a pull request.

## Testing Guidelines
Favor table-driven tests in `*_test.go` files alongside the implementation. Name tests `TestFunctionName_Scenario` for clarity and add benchmarks (`BenchmarkFunction`) where performance matters. Use `go test -run TestFetch` to focus on specific cases while iterating, and stub HTTP calls with `httptest` to keep tests deterministic without real network requests.

## Commit & Pull Request Guidelines
Mirror the concise history style: imperative, present-tense commit subjects under ~72 characters (e.g., `Fetch daily series as CSV`). Each pull request should explain the motivation, summarize impactful changes, and call out new environment variables or scripts; link issues when relevant. Include sample command output or screenshots when the CLI behavior changes.

## Configuration & API Access
Set `ALPHAVANTAGE_API_KEY` in your shell or a local secrets manager before running the app. Never commit real keys—use placeholders in docs and configuration examples. If you hit the free-tier rate limit, pause before re-running commands or rely on cached fixtures to keep tests fast and deterministic.
