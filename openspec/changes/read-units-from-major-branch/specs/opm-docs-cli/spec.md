## MODIFIED Requirements

### Requirement: revise can refresh the units of a release
`opm-docs revise --project P --tag T --refresh-units`, exclusive with `--fix`, SHALL build the next revision of T's version with the newest published revision's `source.patches` unchanged. It SHALL take which units P declares, with their `file` and `key`, from the config of the checkout of `main`. When the remote-tracking ref `origin/v<major>` exists, where `<major>` is the major of T's version (T after P's tag prefix), it SHALL read the values of the units from the tree of that ref, else from the checkout of `main`. Every fix in `source.patches` SHALL still be on `main`. It SHALL push nothing.

#### Scenario: A module release
- **WHEN** `main` holds module `0.2.0`, revision 0 of the controller release recorded `0.1.1`, there is no `origin/v1`, and `revise --refresh-units` runs for `v1.0.0`
- **THEN** revision 1 is built with the same pages and `units` `0.2.0`

#### Scenario: A module release on the branch of the major
- **WHEN** `origin/v1` holds module `0.1.2`, `main` holds `0.2.0`, and `revise --refresh-units` runs for `v1.0.0`
- **THEN** the revision records `units` `0.1.2`

#### Scenario: A branch of another major
- **WHEN** `origin/v2` exists, `origin/v1` does not, and `revise --refresh-units` runs for `v1.0.0`
- **THEN** the values are read from the checkout of `main`

#### Scenario: The declaration stays that of main
- **WHEN** the config on `origin/v1` declares no `units` and the config of `main` declares one
- **THEN** that unit is read from the tree of `origin/v1`

### Requirement: revise --refresh-units refuses what cannot be refreshed
`revise --refresh-units` SHALL exit 2 when the newest published revision is not signed, when `main`'s `docs-kit.cue` declares no `units` for the project, or when the values equal the newest revision's ("units already current in V.n"). It SHALL exit 2 naming the branch when `origin/v<major>` exists and a declared unit's file, key or value cannot be read from its tree, and SHALL NOT then read it from `main`. Given with `--fix`, it SHALL exit 1.

#### Scenario: Nothing to refresh
- **WHEN** the newest revision already records `0.2.0` and the tree the values are read from holds `0.2.0`
- **THEN** `revise` exits 2 saying the units are already current in that revision

#### Scenario: The unit file is missing on the branch
- **WHEN** `origin/v1` has no file that the unit names, and `main` has it
- **THEN** `revise` exits 2 naming `origin/v1` and the file

#### Scenario: Both a fix and a refresh
- **WHEN** `revise` gets `--fix` and `--refresh-units`
- **THEN** it exits 1 saying the two are exclusive
