# Contributing to SortVault

Thank you for wanting to contribute! SortVault is a preview-first Go CLI that
organizes your Downloads folder safely — it never deletes and can undo
everything.

## How to contribute

1. Fork the repo and create a branch from `main`.
2. Make your changes.
3. Run `gofmt -l .`, `go vet ./...`, and `go test ./...` — all must pass.
4. If you change user-facing behavior, update `README.md`.
5. Open a pull request against `main`.

## Pull request process

- All CI checks must be green before a PR is merged.
- PRs are squash-merged into `main`.
- Do not create tags or releases — those are handled by maintainers.

## Code of conduct

Be respectful and constructive in issues, PRs, and discussions.
