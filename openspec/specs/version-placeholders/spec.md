# version-placeholders Specification

## Purpose
The version placeholder of a docs page, `{{opm:<name>.version}}`: the list of names, what each name takes as its value, and how `opm-docs pull` fills and checks it for each site version.

## Requirements

### Requirement: A page names a project's version with a placeholder
A page SHALL name the version of an OPM project with `{{opm:<name>.version}}`, where `<name>` is one of `cli`, `core`, `library`, `opm-controller`, `opm-controller-module` and `catalog-opm`. The value SHALL be the bare version with no `v`, or the word `edge` when the bundle of the name is an edge build. The list SHALL live in docs-kit; a new name is a docs-kit change.

#### Scenario: A command with a version
- **WHEN** a page holds `opm controller install --version v{{opm:opm-controller.version}}` and the site version's `opm-controller` bundle is `1.0.0-beta.10`
- **THEN** the pulled page holds `opm controller install --version v1.0.0-beta.10`

### Requirement: A name maps to one value
A bundle name SHALL take the `version` of the site version's docs bundle of that name's project: `cli`, `core`, `library` and `opm-controller` map to the docs projects of the same name, and `catalog-opm` maps to `catalog-opm-docs`. The unit name `opm-controller-module` SHALL take the `units` entry of that name in the manifest of a docs bundle of the site version; if two bundles of one site version record it, the pull SHALL fail naming both.

#### Scenario: The module version
- **WHEN** the `opm-controller` bundle of a site version records `units: {"opm-controller-module": "0.1.1"}` and a page holds `{{opm:opm-controller-module.version}}`
- **THEN** the pulled page holds `0.1.1`

#### Scenario: Two bundles record one unit
- **WHEN** two docs bundles of `v1.0` both record `opm-controller-module`
- **THEN** the pull exits 2 naming both bundles

### Requirement: A value the site version cannot supply fails the fill
When a page names a placeholder whose value the site version cannot supply, the pull SHALL exit 2 naming the site version, the page and the placeholder. A value cannot be supplied when the site version pulls no bundle for the name, or when no bundle records the unit. An edge build supplies a value, so the pull SHALL NOT stop for it.

#### Scenario: No bundle for the name
- **WHEN** a page of `v1.0` holds `{{opm:core.version}}` and `v1.0` pulls no `core` bundle
- **THEN** the pull exits 2 naming `v1.0`, the page and `{{opm:core.version}}`

#### Scenario: An edge bundle
- **WHEN** the `cli` bundle of a site version was pulled at tag `edge` and a page holds `releases/download/v{{opm:cli.version}}/`
- **THEN** the pull succeeds and the pulled page holds `releases/download/vedge/`

### Requirement: Each site version keeps its own numbers
The fill SHALL use only the versions collected for the site version being pulled. Two site versions pulled together SHALL each get the values of their own bundles.

#### Scenario: Two site versions
- **WHEN** `v1.0` collects `cli` `1.0.2` and `v1.1` collects `cli` `1.1.0`, and both carry a page holding `{{opm:cli.version}}`
- **THEN** the `v1.0` page holds `1.0.2` and the `v1.1` page holds `1.1.0`

### Requirement: A leftover placeholder fails the pull
After the fill and before any tree is swapped in, `pull` SHALL scan every page of every staged tree (tabs, sections and site versions) for `{{opm:` and SHALL exit 2 naming the page if one is left, swapping nothing in.

#### Scenario: A placeholder in a tab bundle
- **WHEN** a page of a tab bundle holds `{{opm:cli.version}}`
- **THEN** the pull exits 2 naming that page and the previous trees stay as they were

### Requirement: An edge build takes the word edge
For a bundle name whose docs bundle is an edge build, a bundle whose manifest holds the `version` `edge`, the fill SHALL write the word `edge`, whether the bundle was pulled at the tag `edge` or taken from a `--local` tree. A unit name SHALL take its `units` entry also from an edge build.

#### Scenario: Every bundle of a site version is an edge build
- **WHEN** every docs bundle of `v1.0` was pulled at tag `edge`, the `opm-controller` bundle records `units: {"opm-controller-module": "0.1.1"}`, and a page holds `--version v{{opm:opm-controller.version}}` and `{{opm:opm-controller-module.version}}`
- **THEN** the pull succeeds and the pulled page holds `--version vedge` and `0.1.1`

#### Scenario: A release and an edge build in one site version
- **WHEN** the anchor `cli` of `v1.0` is the release `1.0.2`, `v1.0` pulls `catalog-opm-docs` at tag `edge`, and a page holds `{{opm:cli.version}}` and `{{opm:catalog-opm.version}}`
- **THEN** the pulled page holds `1.0.2` and `edge`

#### Scenario: A local tree of an edge build
- **WHEN** a pull takes the `cli` bundle of `v1.0` from a `--local` tree that `opm-docs build` wrote without `--release`, and a page of it holds `{{opm:cli.version}}`
- **THEN** the pull succeeds and the pulled page holds `edge`

### Requirement: The pull reports a fill with the word edge
When the fill writes the word `edge` for a bundle name, `pull` SHALL give one warning for each site version and name, however many pages hold the placeholder. The warning SHALL name the site version, the bundle and the placeholder. The command SHALL print it on standard error and SHALL NOT change its exit code. A unit name and a name whose bundle is a release SHALL give no warning.

#### Scenario: Two pages, one warning
- **WHEN** the `cli` bundle of `v1.0` is an edge build and two pages of `v1.0` hold `{{opm:cli.version}}`
- **THEN** the pull succeeds and gives the one warning `v1.0: cli edge: placeholder "{{opm:cli.version}}" is filled with edge: the bundle is an edge build, not a release`

#### Scenario: No warning without a filled bundle name
- **WHEN** every docs bundle of `v1.0` is an edge build and the pages of `v1.0` hold no placeholder but `{{opm:opm-controller-module.version}}`
- **THEN** the pull gives no warning on a placeholder

### Requirement: A local build shows the raw placeholder
`build` and `serve` SHALL NOT fill placeholders. A page built locally keeps the text as written.

#### Scenario: A preview
- **WHEN** `opm-docs build` packs a page holding `{{opm:cli.version}}`
- **THEN** the page in the bundle holds `{{opm:cli.version}}`
