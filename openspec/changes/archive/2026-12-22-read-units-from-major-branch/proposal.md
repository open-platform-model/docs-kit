## Why

`opm-docs revise --refresh-units` reads the unit versions from the checkout of `main`. A
repository that releases an older major from a branch named `v<major>` moves the release manifest
of that major on that branch only. `main` then holds the version of another line, and a refresh of
an older release records it.

## What Changes

- `revise --refresh-units` reads the values of the units from the tree of the remote-tracking ref
  `origin/v<major>` when that ref exists, where `<major>` is the major of the release `--tag`
  names, after the project's tag prefix.
- Without that ref it reads them from the checkout of `main`, as before.
- Which units a project declares, and their `file` and `key`, still come from the config of the
  checkout of `main`.
- A unit whose file, key or value is wrong on the branch exits 2 naming the branch.
- A fix (`--fix`) must still be on `main`, and `publish.yml` still publishes from `main` only.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `opm-docs-cli`: where a refresh reads the unit values, and the refusal that names the branch.
- `publish-workflow`: the checkout of the revision mode gives `revise` the branch refs.

## Impact

- Package: `internal/revise`, `internal/gitsrc` (one ref probe). Command: `revise` (help text).
- Contract that changes: `docs/contracts.md` C5 (the description of the `refresh-units` input) and
  "Refreshing units". The inputs, outputs and permissions of `publish.yml`, the bundle format, the
  tag scheme, `docs-kit.cue`, the pull config and the lock do not change.
- Consumers. opm-controller, the one repository that declares a unit: move `.opm-docs-version` and
  every `publish.yml@` ref to the new release before a release from a `v<major>` branch asks for a
  refresh. opmodel.dev: move its pin of `opm-docs` first (C12). core, library, catalog_opm, cli,
  opm, opm-portal, modules and enhancements: nothing.
- Release class: a minor of `opm-docs` (docs-kit is on 0.x). Not breaking: a repository with no
  `origin/v<major>` branch behaves as before.

## User stories

- As a maintainer of opm-controller, I want a refresh of a release of major 1 to record the module
  version released on the branch `v1`, so that its docs name a module of that line.

## Enhancement

None.
