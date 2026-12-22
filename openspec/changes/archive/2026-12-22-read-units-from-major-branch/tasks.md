## 1. A refresh reads the units from the branch of the major

Seam: `revise.Run` on a repository and a registry of the test

- [x] 1.1 `internal/revise/units_test.go`: tests for the scenarios "A module release on the branch of the major", "A branch of another major", "The declaration stays that of main" and "The unit file is missing on the branch", and one that a fix commit only on `origin/v1` is refused.
- [x] 1.2 `internal/gitsrc`: a ref probe that tells an absent ref from a failure. `internal/revise`: read the values from `origin/v<major>` when it exists. Verify: `go test ./internal/revise` passes.
- [x] 1.3 `docs/contracts.md`, `README.md`, the help of `revise` in `cmd/opm-docs`, and the description and comment in `.github/workflows/publish.yml`: the new rule.
- [x] 1.4 Gates: `task check` passes.
