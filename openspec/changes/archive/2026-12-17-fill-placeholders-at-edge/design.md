# Design

## Context

`opm-docs pull` fills `{{opm:<name>.version}}` in the pages of each site version, after the
overlap checks and before any tree is swapped in. A bundle name (`cli`, `core`, `library`,
`opm-controller`, `catalog-opm`) takes the `version` of the docs bundle of its project. A unit name
(`opm-controller-module`) takes the `units` entry that a bundle records.

The manifest of an edge build holds `"version": "edge"`. The fill tells an edge build from a
release in one place, and refuses the name there: the pull exits 2 with "the value is edge, not a
version". A unit name is not refused: an edge build records its units as a release does.

Two kinds of pull take a site version from edge builds:

- The site's build of every `main`. Its pull config puts the anchor and every other docs project
  at the tag `edge`. The job publishes nothing, is no required check, and uploads only its lock.
- A preview of a local build tree, `--local <project>@<site version>=<dir>`. A tree that
  `opm-docs build` wrote without `--release` is an edge build.

The published site names release tags for every project of a site version, so its pulls do not
change.

No open pull request of the repository touches the fill or its tests.

## Goals / Non-Goals

**Goals:**

- A pull of a site version whose bundles are edge builds succeeds with pages that hold
  placeholders.
- The page states only what the bundle records.
- The log of a pull shows each fill with the word `edge`.

**Non-Goals:**

- The newest release of a project in a page of `main`. No edge bundle records it.
- A fill in `opm-docs build` or `opm-docs serve`. A local preview of one repository still shows
  the placeholder as written.
- A change to the lint, to the leftover check, or to a pull of releases.
- A change to the site. Its task for every `main` needs no new option.

## Research & Decisions

The decisions stand in `decisions.md`. This section holds what the research found. The runs are in
`evidence/01-edge-pull-refusal/README.md`.

### The refusal as it runs today

**Context**: The refusal was known from the source only.
**Explored**: A scratch repository with one page that holds `{{opm:cli.version}}`, built with
`opm-docs build`, and a pull config with one site version whose anchor is at the tag `edge`.
**Finding**: The pull prints one line on standard error and exits 2:
`opm-docs: v1.0: cli edge: start/install.md: placeholder "{{opm:cli.version}}": the value is edge, not a version (cli edge was pulled at tag edge); pull a release of it`.
Nothing is unpacked. A second run with a bundle that records a unit and a page that holds only
`{{opm:opm-controller-module.version}}` exits 0 with the page filled with `0.1.1`.
**Decision**: The change touches the bundle names only. A unit name keeps its behaviour.
**Rationale**: The unit name works at edge already.

### What an edge build can supply

**Context**: The fill needs a value for a bundle name of an edge build.
**Explored**: The manifest schema, the build that writes the manifest, and the readers of the
pulled pages in the site's repository.
**Finding**: The manifest of an edge build holds the `version` `edge`, the commit and the branch.
Its `pins` name other projects and its `units` name units. It holds no release of its own
project. The manifest schema is closed, so a new field is refused by every older `opm-docs`. No
check of the site reads a version out of a page or follows a link to another host, and nobody
reads the output of the build of every `main`.
**Options considered**:

1. The word `edge`, as the manifest holds it. `v{{opm:cli.version}}` becomes `vedge`. A download
   link and an install command are plainly no release, and do not work.
2. The newest release of the project. The link and the command work, and install a release from
   a page that describes `main`. It needs a new manifest field, which every publishing repository
   must pick up after the site, or a read of the registry, which an offline pull and a local tree
   do not have. A bundle with no recorded release still needs another answer.
3. A made-up version that is marked, such as `0.0.0-edge`. The link and the command do not work.
   The value has valid version syntax, which nothing reads, and looks like a release that exists.
4. The name of the branch, `main`. It reads no better than `edge`.

**Decision**: The word `edge`.
**Rationale**: The rule of the fill stays one sentence: a bundle name takes the `version` of its
bundle. The page states what the bundle proves. The newest release can be added later with a
manifest field, with no break for a page.

### The stop as a guard

**Context**: Until now a placeholder of an edge build stopped the pull. A site version that names
`edge` by mistake would now pass.
**Explored**: What the stop guarded.
**Finding**: The stop fired only for a page with a placeholder. A site version at `edge` with no
such page always passed. The pull has a warning channel: the command prints
`opm-docs pull: warning: <text>` on standard error and keeps its exit code.
**Decision**: The pull warns, once for each site version and name, and needs no option.
**Rationale**: A warning shows the case in the log. An option would be a new contract of the pull
for builds that publish nothing.

## Decisions

The decisions stand in `decisions.md`.

## The form in files

### The command

`opm-docs pull [flags]`. No flag changes: `--config`, `--out`, `--lock`, `--frozen`, `--offline`
and `--local` keep their types and defaults.

Exit codes: 0 for success, a fill with the word `edge` included; 1 for a usage error; 2 for an
execution error, the refusals of the fill and the leftover check included.

### The value

In `internal/pull/placeholders.go`, the function that collects the values of a site version SHALL
give a bundle name of an edge build the value `edge`, and SHALL remember the name and the bundle.
The fill SHALL then give one warning for each remembered name that a page of the site version
holds, in the order of the list of names in `internal/placeholder`. The message of the refusal at
edge is removed.

The warning, as the command prints it:

```text
opm-docs pull: warning: v1.0: cli edge: placeholder "{{opm:cli.version}}" is filled with edge: the bundle is an edge build, not a release
```

The fix it names: pull a release of the project when the site version is to be published.

### The contract text

`docs/contracts.md`, C16, paragraph "Version placeholders". The sentence on the refusals becomes:

```text
A bundle name whose bundle is an edge build (`version` `edge`) takes the word `edge`, so
`v{{opm:cli.version}}` becomes `vedge`; `pull` then prints one warning for each site version and
name, `<site version>: <bundle>: placeholder "{{opm:<name>.version}}" is filled with edge: the
bundle is an edge build, not a release`, and goes on. The pull exits `2`, naming the site version,
the bundle, the page and the placeholder, when the site version pulls no bundle for the name or
when no bundle records the unit.
```

`docs/contracts.md`, C11. The sentence on the value becomes:

```text
The value is the bare version with no `v`, or the word `edge` for an edge build (C16); the page
writes any `v`.
```

## Risks / Trade-offs

- A page of `main` shows `vedge` in a command. A writer may read it as a fault. The warning and
  the contract text say what it is.
- A site version that names `edge` by mistake now publishes such pages. The warning is the only
  signal. The published site names release tags, and the site's own stamp records each bundle's
  version.
- No test proves what the command prints or its exit code. One task runs the two commands of the
  evidence with the built binary.

## Durable decisions

- The value of a bundle name for an edge build, and the warning: `docs/contracts.md`, C16 and C11.
- The order of adoption for the build of every `main`: `docs/orchestration.md`, paragraph
  "Version placeholders".
- Why the fill does not write the newest release: stays with the change.

## Seam map

Settled at Architecture design.

| Part | Its tests go through | Catches | Misses | Outside systems |
| --- | --- | --- | --- | --- |
| The fill of the pull | `pull.Run` with a pull config of the test, bundles published to the registry of the test, and local trees; the warnings through the `Warn` function of the options | A wrong value in a pulled page, a stop for an edge build, a lost or a repeated warning, a warning for a unit name or a release, a changed refusal for a name with no bundle | What the command prints on standard error and its exit code; the words of the contract text | The registry and the signature check: the in-process registry and the virtual Sigstore of the tests. Local trees: real files in a folder of the test |

## Interface sheet

Settled at Program design.

### The fill of the pull

- Names: the command `opm-docs pull` with its flags; in Go, `pull.Run` and the `Warn` field of
  `pull.Options`.
- A caller must know: a placeholder of a bundle name whose bundle is an edge build is filled with
  the word `edge`, from a pulled bundle and from a `--local` tree alike. The pull then gives one
  warning for each site version and name, and succeeds. A unit name is filled with its recorded
  version and gives no warning. The command prints a warning on standard error after
  `opm-docs pull: warning: ` and exits 0.
- Errors: a placeholder whose name has no bundle in the site version stops the pull with exit
  code 2, as before.
- Hidden: how the pull collects the values of a site version, and where it remembers a fill with
  the word `edge`.

## Libraries

Settled at Program design.

none

## Docs

Settled at Slices and tests.

### New

- A reader of the contracts must learn that a bundle name of an edge build is filled with the word
  `edge`, and that the pull warns. `docs/contracts.md` says it in C16, paragraph "Version
  placeholders".
- A maintainer must learn that the site's build of every `main` needs this release of `opm-docs`
  before a page on a `main` holds a placeholder. `docs/orchestration.md` says it in the paragraph
  "Version placeholders".

### Changed

- The pull no longer stops for an edge build. Search for `the value is` and for
  `a bare version is promised`. It stands in `docs/contracts.md`, C16.
- The value of a placeholder can be the word `edge`. Search for
  `The value is the bare version with no`. It stands in `docs/contracts.md`, C11.

### Retired

- The message `the value is edge, not a version`.

### Removed

none

## Slices

### S1: A pull fills a placeholder of an edge build

Delivers: An edge bundle; Every bundle of a site version is an edge build; A release and an edge build in one site version; A local tree of an edge build; Two pages, one warning; No warning without a filled bundle name
Seam: The fill of the pull
May affect: internal/pull/placeholders_test.go
Depends on: none
Done when: `task check` passes, and a pull of a site version whose docs bundles are all edge builds returns no error and leaves no `{{opm:` in a pulled page.
Evidence: `evidence/01-edge-pull-refusal/README.md` (the refusal as it runs today, the unit name at edge, and who pulls a site version at edge)
