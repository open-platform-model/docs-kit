# Tasks

## 1. A pull fills a placeholder of an edge build

- [ ] 1.1 `internal/pull/placeholders_test.go`: tests on the in-process registry, with the warnings read from the `Warn` function of the options, for the scenarios "An edge bundle", "Every bundle of a site version is an edge build", "A release and an edge build in one site version", "A local tree of an edge build", "Two pages, one warning" and "No warning without a filled bundle name". The test `TestFillRefusesEdge` gives way to them. Add a helper to `internal/pull/versions_test.go` only where a scenario needs a bundle that the helpers there cannot publish.
- [ ] 1.2 `internal/pull/placeholders.go`: a bundle name of an edge build takes the value `edge`; the fill gives one warning for each site version and name that a page holds, in the order of the list of names, with the text that `design.md` gives; the message of the refusal at edge is removed. Verify: `go test ./internal/pull` passes.
- [ ] 1.3 `docs/contracts.md`: the sentence of C16 and the sentence of C11, as `design.md` gives them. `docs/orchestration.md`, paragraph "Version placeholders": one sentence that the site's build of every `main` needs this release before a page on a `main` holds a placeholder. Verify: `grep -rn "not a version\|bare version is promised" docs internal` prints nothing.
- [ ] 1.4 Run the two commands of run 1 of `evidence/01-edge-pull-refusal/README.md` with a binary of this tree, in a scratch folder outside the repository. Verify: the pull exits 0, standard error holds the one line `opm-docs pull: warning: v1.0: cli edge: placeholder "{{opm:cli.version}}" is filled with edge: the bundle is an edge build, not a release`, and the pulled page holds `releases/download/vedge/`.
- [ ] 1.5 Gates: `task check` passes.
