# Build report: fill-placeholders-at-edge

Base: main

## Slices

### S1: A pull fills a placeholder of an edge build

- Tests commit: `4f98cd4` test(pull): cover the fill of a version placeholder at edge
- Code commit: `f55b009` feat(pull): fill a version placeholder of an edge build

Tests of the slice, in `internal/pull/placeholders_test.go`:

| Scenario | Test | Red check |
| --- | --- | --- |
| An edge bundle | `TestFillEdgeBundle` | red: the refusal "the value is edge, not a version" |
| Every bundle of a site version is an edge build (and the Done when line) | `TestFillEveryBundleAtEdge` | red: the same refusal |
| A release and an edge build in one site version | `TestFillReleaseAndEdgeInOneSiteVersion` | red: the same refusal |
| A local tree of an edge build | `TestFillLocalTreeAtEdge` | red: the same refusal |
| Two pages, one warning | `TestFillEdgeWarnsOncePerSiteVersionAndName` | red: the same refusal |
| No warning without a filled bundle name | `TestFillUnitNameAtEdgeNoWarning` | guard: passes before the code |

`TestFillRefusesEdge` was deleted, as task 1.1 says.

## Assumptions of the writers

- Which pages hold the placeholder in "Two pages, one warning"? The two pages of the test's `cli` bundle (`_index.md` and `opm-module.md`); the test appends the placeholder to both.
- How is a site version made all-edge? The anchor `cli` at tag `edge` and `tags: {core: "edge", "opm-controller": "edge"}`, with no `pinned` list, as the site's script for every `main` does.
- What do "the one warning" and "no warning" check? Only the warnings that name a placeholder: exactly one equal to the spec text, or none.
- How is the local tree of an edge build made? With the test helper that writes a docs tree for a spec at version `edge`, in place of a run of `opm-docs build`.
- How does the lint finding on `retag` get fixed? `retag` lost its `project` parameter, because every caller passes `cli` (a test helper in `internal/pull/versions_test.go`).
- When does the fill warn? After every page of the site version is filled, so a pull that refuses gives no edge warning.
- What counts as a page that holds a name? An occurrence that the placeholder scan marks as known.

## Guard tests

- `TestFillUnitNameAtEdgeNoWarning` guards "No warning without a filled bundle name": the code before the change already fills a unit name at edge and gives no warning.

## Bugs, fix slices and leads

- Bugs fixed: none. Bugs left: none. Fix slices: none.
- Lead: the spec does not say how the warning behaves when two bundles of one site version are both edge builds and both filled, or when one name is filled in two site versions. No test covers these cases.

## Disputed tests

None.

## Failed checks

- S1, red check, round 1: the red check passed, but `golangci-lint` (part of the check command) failed on the test code: `(*env).retag - project always receives "cli" (unparam)`, from a fourth call of `retag("cli", ...)`. A second test writer fixed it in the test files before the tests commit. The code writer could not have fixed it, because the test files are locked after the tests commit.
- No failure of the test lock, the test command or the check command.

## Base failures, checkout failures and changed forms

- No base failure and no checkout failure: the test command and the check command passed before the first slice.
- Every run of `task test` and `task check` in this build ran with three settings of this machine, from the parent session's machine notes: `GOTOOLCHAIN=go1.26.12`, golangci-lint 2.15.0 (the version that CI pins) first on `PATH`, and a `TMPDIR` with no symlink in its path (a test of `internal/serve` fails otherwise). They are not a fault of the change.

## Stops

None.

## The command run of task 1.4

Run 1 of `evidence/01-edge-pull-refusal/README.md`, with a binary of this tree, in a scratch folder outside the repo. The pull exits 0, standard error holds the line `opm-docs pull: warning: v1.0: cli edge: placeholder "{{opm:cli.version}}" is filled with edge: the bundle is an edge build, not a release`, and the pulled page holds `releases/download/vedge/`.

## Rules and checks

- Project rules: i2c.yaml repo.rules.commit, i2c.yaml repo.rules.release, AGENTS.md ## Text rules
- Check command: task check, passed at the code commit

## Docs

No doc changed in the docs pass: the code commit changed `docs/contracts.md` (C11 and C16) and `docs/orchestration.md`, and no other doc names the old refusal.
