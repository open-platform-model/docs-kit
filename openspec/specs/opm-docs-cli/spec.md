# opm-docs-cli Specification

## Purpose
The `opm-docs` command set, its configuration file `docs-kit.cue`, and its exit codes and messages.

## Requirements

### Requirement: The command set
`opm-docs` SHALL provide the commands `build`, `lint`, `check`, `push`, `promote`, `pull`, `revise`, `serve` and `version`, with the flags `docs/contracts.md` lists under "Commands". It SHALL exit 0 on success, 1 on a usage error (unknown command or flag, missing argument, unreadable or invalid config) and 2 on an execution error (lint violations, a refused build, a registry or signature failure). Every error message SHALL name what failed and the fix.

#### Scenario: Version
- **WHEN** `opm-docs version` runs
- **THEN** it prints `opm-docs <version>` and exits 0

#### Scenario: Unknown flag
- **WHEN** `opm-docs build --nope` runs
- **THEN** it exits 1 naming `--nope`

### Requirement: check is the pull-request gate
`opm-docs check` SHALL run `build` for the configured projects into a temporary directory, including the dialect lint, and SHALL exit 2 on any failure, printing every violation, and 0 otherwise. It SHALL write nothing in the work tree.

#### Scenario: A doc comment that does not open with the description
- **WHEN** a member's doc comment does not start with its `metadata.description`
- **THEN** `check` exits 2 naming the member's FQN, its file, and both texts

### Requirement: revise builds a docs revision
`opm-docs` SHALL provide `revise --project P --tag T --fix F` with the optional flags `--out`, `--registry` and `--config`, following the steps `docs/contracts.md` "Docs revisions" lists, exiting 0 when the revision is built into `--out`, 1 on a usage error and 2 when a step refuses. It SHALL push nothing.

#### Scenario: Missing fix
- **WHEN** `opm-docs revise --project catalog-opm --tag opm-v4.4.5` runs without `--fix`
- **THEN** it exits 1 naming `--fix`

#### Scenario: Built, not pushed
- **WHEN** `revise` succeeds
- **THEN** `out/<project>/manifest.json` holds the next revision and the registry is unchanged

### Requirement: docs-kit.cue is validated before any extraction
`build` and `check` SHALL read `docs-kit.cue` (or `--config`) and validate it against the embedded `#Config` schema before any extraction. A `package` clause in the file SHALL be optional and ignored.

#### Scenario: Package clause ignored
- **WHEN** one `docs-kit.cue` starts with `package docs` and another has no package clause, with the same fields
- **THEN** both validate and configure the same bundles

#### Scenario: A misspelled key is refused
- **WHEN** `docs-kit.cue` holds `bundles: "catalog-opm": {placment: ...}`
- **THEN** `opm-docs build` exits 1 naming the field `placment` and the file, before loading any CUE module

### Requirement: docs-kit.cue holds bundles with sources
`docs-kit.cue` SHALL hold `bundles`, keyed by project, each with a `placement`, a `version` (`from: "tag"` and a tag `prefix`), at least one source of a kind the tool registers (`docs/contracts.md` C6 lists them, each with its options), and optionally `pins`. A bundle SHALL hold at most one source of each extractor kind.

#### Scenario: An unknown source kind
- **WHEN** a source has `kind: "javadoc"`
- **THEN** `build` exits 1 naming the kind and the kinds this `opm-docs` registers

#### Scenario: Two sources of one extractor kind
- **WHEN** a bundle holds two `cue-catalog` sources
- **THEN** the config is refused, because a bundle holds at most one source of each extractor kind

### Requirement: Extractor sources accept a citation policy
Every extractor source SHALL accept `citations` (`"strip"`, the default, or `"link"`).

#### Scenario: Citations linked
- **WHEN** a source with `citations: "link"` documents a comment that names `enhancement 0010`
- **THEN** the page holds `[enhancement 0010](/enhancements/0010/)`

### Requirement: A markdown source selects files by include and exclude
A `markdown` source SHALL accept `include` and `exclude`, lists of patterns relative to its `dir` (a glob, or a directory ending `/` matching every file under it), copying a file that matches some `include` (all files when it is absent) and no `exclude`.

#### Scenario: Include selects one page
- **WHEN** a `markdown` source has `dir: "docs/site"` and `include: ["reference/controller-resources.md"]`
- **THEN** only that page is copied from `docs/site`

#### Scenario: Exclude a committed generated directory
- **WHEN** a `markdown` source has `dir: "docs/site"` and `exclude: ["reference/cli/"]`
- **THEN** every page of `docs/site` except those under `reference/cli/` is copied

### Requirement: build writes one bundle tree per selected project
`opm-docs build` SHALL write `out/<project>/` (or under `--out`) for every project in the config, or only those named with `--project`. Without `--release` it SHALL build an edge bundle.

#### Scenario: An edge build
- **WHEN** `opm-docs build --project catalog-opm` runs without `--release`
- **THEN** it writes `out/catalog-opm/` as an edge bundle

### Requirement: build --release derives the version from the tag
With `--release <tag>` `opm-docs build` SHALL derive the version by removing the project's tag prefix and SHALL refuse a tag without that prefix or whose remainder is not SemVer.

#### Scenario: Release build from a tag
- **WHEN** `opm-docs build --project catalog-opm --release opm-v4.4.5 --source src` runs on a checkout of that tag
- **THEN** `out/catalog-opm/manifest.json` has version `4.4.5`, revision 0, `source.ref` `opm-v4.4.5` and `source.commit` the tag's commit

#### Scenario: Wrong prefix
- **WHEN** `--release v4.4.5` is passed for project `catalog-opm`, whose prefix is `opm-v`
- **THEN** `build` exits 1 naming the tag and the expected prefix

### Requirement: A release build agrees with the catalog version
With `--release <tag>` and a `cue-catalog` source, `opm-docs build` SHALL refuse with exit 2 when the derived version differs from the catalog's `metadata.version`, naming both values; this holds for a docs revision too, which `revise` builds with `--release`.

#### Scenario: Tag and catalog version differ
- **WHEN** `build --release opm-v4.6.0` runs on a tree whose catalog declares `metadata.version: "4.5.0"`
- **THEN** `build` exits 2 naming `4.6.0` and `4.5.0`, and writes no `manifest.json`

### Requirement: build --source resolves sources against one directory
With `--source <dir>` `opm-docs build` SHALL take `docs-kit.cue` from that directory when present, else from the current directory, and SHALL resolve every source (each `cue-catalog` `module` and `markdown` `dir`) and all git history against that directory, wherever the config came from.

#### Scenario: Release older than docs-kit adoption
- **WHEN** the tree at `src/` has no `docs-kit.cue` and the current directory has one
- **THEN** `build --source src` uses the current directory's `docs-kit.cue`, and extracts the `cue-catalog` module and the `markdown` dir from `src/`, not from the current directory

### Requirement: A missing markdown dir depends on where the config came from
A `markdown` dir that does not exist SHALL yield no pages when the config came from outside the `--source` tree, and SHALL fail the build otherwise.

#### Scenario: A missing markdown dir in a normal build
- **WHEN** `docs-kit.cue` names `docs/catalogs/opm` and the same tree has no such directory
- **THEN** `build` exits 2 naming the dir and the config file

#### Scenario: A missing markdown dir in a backfill
- **WHEN** the config came from outside the `--source` tree and a `markdown` dir does not exist in it
- **THEN** the build yields no pages for that dir

### Requirement: A build from a dirty work tree is recorded and not pushed
A build from a work tree with uncommitted changes SHALL record `source.dirty: true`, and `push` SHALL refuse such a bundle.

#### Scenario: A dirty work tree
- **WHEN** `opm-docs build` runs in a work tree with uncommitted changes
- **THEN** the manifest records `source.dirty: true`, and `push` refuses the bundle

### Requirement: serve builds edge bundles into a temporary directory
`opm-docs serve` SHALL build the selected projects as edge bundles (a dirty work tree allowed) into a temporary directory it removes on exit, each with `build`'s own extractors, repository commands and bundle-mode dialect lint, so a page `build` refuses is never served.

#### Scenario: A page that build refuses
- **WHEN** `build` refuses a page of a selected project
- **THEN** `opm-docs serve` does not serve that page

### Requirement: serve serves the bundles on its embedded Hugo site
By default `opm-docs serve` SHALL serve the bundles on its embedded minimal Hugo site with the host's `hugo`, listening on `127.0.0.1` only (refusing, with exit 1, a missing `hugo` or one older than 0.146.0, naming the version found), mounting each tab bundle at `<root>edge/`, each docs bundle at `/docs/` and any other placement at its root.

#### Scenario: No hugo
- **WHEN** `opm-docs serve` runs without `hugo` on `PATH`
- **THEN** it exits 1 naming `hugo` and the version it needs

### Requirement: serve rebuilds a bundle when its sources change
By default (without `--site`), while serving, `opm-docs serve` SHALL start a rebuild of a bundle within two seconds of a change to a file under its sources. A build failure while watching SHALL be printed and SHALL keep the last good bundle served.

#### Scenario: Preview an authored page
- **WHEN** an author in the cli repository runs `opm-docs serve` and edits `docs/site/start/install.md`
- **THEN** the page at `/docs/start/install/` on the printed local URL shows the edit after the rebuild

#### Scenario: A failed rebuild keeps the last good page
- **WHEN** the author saves a page that breaks the page dialect while `opm-docs serve` runs
- **THEN** the violations print as `build` prints them, and the page keeps showing the last build that passed

### Requirement: serve --site previews in the real site
With `--site <dir>`, `opm-docs serve` SHALL run `task bundles:pull` and then `task serve` in that directory with `OPM_BUNDLES_LOCAL` naming each built tree (a tab or section as `<project>@edge`, a docs bundle as `<project>@<--site-version>`), without watching.

#### Scenario: Preview in the real site
- **WHEN** `opm-docs serve --site ../opmodel.dev --site-version v1.0` runs in the cli repository
- **THEN** it runs the site's `task bundles:pull` and `task serve` with `OPM_BUNDLES_LOCAL="cli@v1.0=<built tree>"`

#### Scenario: Docs bundle without a site version
- **WHEN** `opm-docs serve --site ../opmodel.dev` runs for a docs bundle without `--site-version`
- **THEN** it exits 1 naming `--site-version`

### Requirement: A bundle may declare units read from a release manifest
A `docs-kit.cue` bundle SHALL accept `units`: a map from a unit name (`opm-controller-module`) to `{file, key}`. `file` is a repository-relative JSON file without a `..` segment and defaults to `.release-please-manifest.json`; `key` is a non-empty key of that file's top-level object.

#### Scenario: A unit name not on the list
- **WHEN** `docs-kit.cue` declares a unit named `x`
- **THEN** the config validation exits 1 before any extraction, naming the allowed unit names

### Requirement: build records each unit and refuses a bad value
`build` SHALL read each unit's `file` from the source tree it builds, SHALL require the value to be an exact version without `v`, and SHALL record it in `manifest.json` `units`. A missing file, a missing key or a malformed value SHALL exit 2 naming the file, the key and the form required.

#### Scenario: The controller module
- **WHEN** opm-controller declares `units: "opm-controller-module": key: "modules/opm_controller"` and its `.release-please-manifest.json` holds `"modules/opm_controller": "0.1.1"`
- **THEN** `build` records `units: {"opm-controller-module": "0.1.1"}`

#### Scenario: A missing key
- **WHEN** the file has no `modules/opm_controller` key
- **THEN** `build` exits 2 naming the file and the key

### Requirement: revise can refresh the units of a release
`opm-docs revise --project P --tag T --refresh-units`, exclusive with `--fix`, SHALL build the next revision of T's version with the newest published revision's `source.patches` unchanged, each still on `main`, and the current values of `units`. It SHALL push nothing.

#### Scenario: A module release
- **WHEN** `main` holds module `0.2.0`, revision 0 of the controller release recorded `0.1.1`, there is no `origin/v1`, and `revise --refresh-units` runs for `v1.0.0`
- **THEN** revision 1 is built with the same pages and `units` `0.2.0`

### Requirement: revise --refresh-units refuses what cannot be refreshed
`revise --refresh-units` SHALL exit 2 when the newest published revision is not signed, when `main`'s `docs-kit.cue` declares no `units` for the project, or when the values equal the newest revision's ("units already current in V.n"). Given with `--fix`, it SHALL exit 1.

#### Scenario: Nothing to refresh
- **WHEN** the newest revision already records `0.2.0` and `main` holds `0.2.0`
- **THEN** `revise` exits 2 saying the units are already current in that revision

#### Scenario: Both a fix and a refresh
- **WHEN** `revise` gets `--fix` and `--refresh-units`
- **THEN** it exits 1 saying the two are exclusive

### Requirement: revise --refresh-units reads the units from the branch of the major
When the remote-tracking ref `origin/v<major>` exists, where `<major>` is the major of T's version (T after the project's tag prefix), `revise --refresh-units` SHALL read the values of the units from the tree of that ref, else from the checkout of `main`. Which units the project declares, with their `file` and `key`, SHALL stay that of the config of the checkout of `main`.

#### Scenario: A module release on the branch of the major
- **WHEN** `origin/v1` holds module `0.1.2`, `main` holds `0.2.0`, and `revise --refresh-units` runs for `v1.0.0`
- **THEN** the revision records `units` `0.1.2`

#### Scenario: A branch of another major
- **WHEN** `origin/v2` exists, `origin/v1` does not, and `revise --refresh-units` runs for `v1.0.0`
- **THEN** the values are read from the checkout of `main`

#### Scenario: The declaration stays that of main
- **WHEN** the config on `origin/v1` declares no `units` and the config of `main` declares one
- **THEN** that unit is read from the tree of `origin/v1`

### Requirement: revise --refresh-units refuses a unit it cannot read on the branch
When `origin/v<major>` exists and a declared unit's file, key or value cannot be read from its tree, `revise --refresh-units` SHALL exit 2 naming the branch, and SHALL NOT read that unit from `main`.

#### Scenario: The unit file is missing on the branch
- **WHEN** `origin/v1` has no file that the unit names, and `main` has it
- **THEN** `revise` exits 2 naming `origin/v1` and the file
