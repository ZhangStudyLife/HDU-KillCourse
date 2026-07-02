# Repository Guidelines

## Project Structure & Module Organization

This is a Go 1.23 project. The CLI entry point is `cmd/HDU-KillCourse/main.go`. Core feature packages live under `pkg/`: `pkg/course` handles course lookup and actions, `pkg/login` handles authentication, `pkg/web` serves the local configuration UI, and `pkg/version` checks releases. Shared HTTP request/response code is in `client/`; configuration loading is in `config/`; constants are in `vars/`; small helpers are in `util/`; logging is in `log/`. Documentation and images are stored in `Doc/`, including `Doc/img/`. Runtime files such as `config.json`, generated course data, and logs should not be committed unless explicitly intended.

## Build, Test, and Development Commands

- `go build ./cmd/HDU-KillCourse`: builds the application binary from the main package.
- `go run ./cmd/HDU-KillCourse`: runs the app locally; copy `config.example.json` to `config.json` first when testing real flows.
- `go test ./...`: runs all Go tests. The repository currently has no committed test files, but new behavior should include focused tests where practical.
- `go fmt ./...`: formats Go files before committing.
- `go mod tidy`: updates module metadata after dependency changes only.

## Coding Style & Naming Conventions

Use standard Go formatting with tabs from `gofmt`. Keep package names short and lowercase, matching existing directories such as `course`, `login`, and `web`. Prefer small functions and direct control flow; do not add generic abstractions for one-off behavior. Keep configuration keys aligned with `config.example.json`, and avoid committing credentials, cookies, generated spreadsheets, or local logs.

## Testing Guidelines

Place tests beside the code they cover with `_test.go` filenames, for example `pkg/course/getCourse_test.go`. Name tests by behavior, such as `TestGetCourseParsesAvailableCourses`. Prefer table-driven tests for parsers, validators, and request-building logic. For network-dependent code, isolate HTTP calls behind existing client boundaries or use `httptest` so tests are deterministic.

## Commit & Pull Request Guidelines

Recent history uses concise prefixes such as `fix:`, `feat:`, and `version:`. Follow that style, for example `fix: handle CAS redirect` or `feat: add wait-course retry`. Pull requests should include a short summary, verification commands run, related issue links if any, and screenshots when changing `pkg/web/main.html` or UI assets. Keep PRs focused on one behavior change.

## Agent-Specific Instructions

Before editing, state assumptions and clarify ambiguous requirements. Make surgical changes only, avoid speculative features, and verify with the smallest relevant command such as `go test ./...` or `go build ./cmd/HDU-KillCourse`.
