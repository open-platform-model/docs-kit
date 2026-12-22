## ADDED Requirements

### Requirement: Revision mode gives revise the branch refs
In `mode: revision`, `publish.yml` SHALL check out `main` with every branch fetched (`fetch-depth: 0`), so that `revise --refresh-units` finds `origin/v<major>` when the repository has that branch. The run itself SHALL stay on `refs/heads/main`.

#### Scenario: A release of an older major
- **WHEN** a run on `main` refreshes `tag: v1.0.1` and the repository has the branch `v1`
- **THEN** the checkout holds `origin/v1` and the revision records the `units` of that branch
