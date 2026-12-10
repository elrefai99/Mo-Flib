# Repository Guidelines

## Project Structure & Module Organization

This repository builds Mo-Filb, a Windows window-grouping utility. The executable entry point is `cmd/tabby`; reusable application logic lives under `internal/`. `internal/group` manages tab membership and selection, `internal/rules` loads automatic grouping rules, and `internal/platform/windows` contains Win32 window and UI integration. Unit tests sit beside their packages as `*_test.go` files. Keep Windows-specific behavior in the platform package and keep the group and rules packages independent of the UI.

## Build, Test, and Development Commands

Use Go 1.27.5 or newer and a 64-bit Windows target for the application.

- `go test ./internal/group ./internal/rules` runs the current unit tests for portable logic.
- `go test ./...` runs all tests supported by the current platform.
- `go build ./cmd/tabby` builds the application; on Windows the output is `tabby.exe`.
- `gofmt -w <file.go>` formats changed Go files. Go code should be formatted before submitting changes.

The program loads optional `moFilb.json` from its working directory. To try it on Windows, run the built executable; command-line window handles can be supplied for a manual group. See `README.md` for controls and platform limitations.

## Coding Style & Naming Conventions

Follow standard Go style and formatting: tabs for indentation, exported identifiers in `MixedCaps`, and concise package names in lowercase. Keep package APIs small and document exported types or functions where their purpose is not obvious. Name tests `Test` followed by the behavior under test (for example, `TestStepWraps`). Prefer the standard library and existing package boundaries; place platform calls in `internal/platform/windows` rather than adding them to portable logic.

## Testing Guidelines

Use Go's `testing` package. Add or update focused table-driven tests for behavior changes in `internal/group` or `internal/rules`, and run their package tests. Changes to Windows integration should also be built for Windows/amd64; the real-app checks in `README.md` describe behaviors that unit tests cannot cover. No repository-wide coverage threshold or linter is configured.

## Commit & Pull Request Guidelines

Recent commits use Conventional Commit prefixes such as `feat:`, `chore:`, and `docs:` with short, imperative descriptions. Keep commits scoped and describe the user-visible behavior or maintenance change. Pull requests should explain the reason for the change, summarize implementation and testing, link a related issue when available, and include screenshots or reproduction steps for visible UI changes.

## Permissions

Global rule:

- Ask the user first before making any code change.
- Show the intended change for review when possible.
- Wait for the user to accept or reject the change before editing project code, never change code else take premition from me.
- Always keep the changes in the code to be as simple as possible, straight to the point, with no comments added

### Allow

- Read tracked project files needed for the task.
- Read source code under `src/`, configuration under `config/`, and docs such as `README.md`, `CLAUDE.md`, and this file.
- Create new source or documentation files when they are required for the requested change.
- Edit application code, route files, models, security, utilities, tests, and markdown documentation.
- Update `package.json` when the task explicitly requires script or dependency changes.
- Run safe repo-local commands such as `rg`, `ls`, `sed`, `git status`, `pnpm lint`, and `pnpm test`.

### Deny

- Do not read, print, or copy secrets from `.env`, `.env.dev`, or any credential file.
- Do not modify `.env`, `.env.dev`, or other secret-bearing files unless the user explicitly asks.
- Do not modify `node_modules/`, generated caches, or log files.
- Do not change `pnpm-lock.yaml` unless dependency work is part of the task.
- Do not delete files, rename major directories, or rewrite large parts of the codebase without explicit approval.
- Do not run destructive git or shell commands such as `git reset --hard`, `git checkout --`, or broad `rm` operations.
- Do not alter deployment/infrastructure files (`Dockerfile`, `docker-compose.yml`, `ecosystem.config.cjs`) unless the task explicitly requires it.

## Token Efficiency
- Read only files relevant to the current task.
- Avoid scanning the entire repository unless necessary.
- Avoid repeating information already established.
- Keep responses concise.
- Do not generate documentation unless requested.
- Do not perform unnecessary tool calls.
- Summarize important context when starting a new task.
