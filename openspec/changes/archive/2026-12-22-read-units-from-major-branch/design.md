## Context

`revise --refresh-units` builds a new revision of a release with the unit versions of today. It
runs in the checkout of `main`, the only ref that publishes bundles (DESIGN decision 9).

## Decisions

- The branch is `v<major>` of the release's own version, probed as
  `refs/remotes/origin/v<major>`. The full ref name keeps a tag or a local branch of the same name
  out.
- The probe tells an absent ref from a git failure. A failure MUST stop the run, never fall back
  to `main`.
- The branch tree is read through a temporary detached worktree, removed on every path, so the
  values are read by the same code and the same path rules as from a checkout.
- Only the values come from the branch. The declaration (`units` in `docs-kit.cue`) stays that of
  the checkout of `main`.
- No flag and no workflow input names the branch: it follows from `--tag`.
- `publish.yml` needs no new step. `actions/checkout` with `fetch-depth: 0` fetches
  `+refs/heads/*:refs/remotes/origin/*`, at the pinned commit too.

## The form in files

`opm-docs revise --project <project> --tag <tag> --refresh-units`: no flag changes. Exit 2 when a
unit cannot be read from the branch:

```text
opm-docs: units from the branch origin/v1: <project>: unit <name>: <what is wrong with the file>
```

## Durable decisions

- The rule: `docs/contracts.md` "Refreshing units" and C5, `README.md`, the help of `revise`.
