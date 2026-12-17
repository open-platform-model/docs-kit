## Why

A docs page names a release with `{{opm:<name>.version}}`, and `opm-docs pull` fills it per site
version. A pull stops when the bundle of the name is an edge build: "the value is edge, not a
version". That was a choice of the change that added the placeholders, and it is a requirement of
the `version-placeholders` spec.

The site builds every repository's `main` together from the edge bundles, in a job that publishes
nothing. With the first placeholder on a `main`, that job stops and stays red, and it is the only
build that shows all pages of `main` together. A writer who previews a local build tree through
the site meets the same stop, because a local build is an edge build. No page of any repository
holds a placeholder yet, so the fault has not fired in a real build; the run under `evidence/`
shows it.

## What Changes

- `opm-docs pull` fills a placeholder of a bundle name whose bundle is an edge build with the word
  `edge`, the `version` that the manifest of that bundle holds. `v{{opm:cli.version}}` becomes
  `vedge`. The pull goes on and exits 0.
- The pull prints one warning for each site version and name that it filled with `edge`, so the
  log of a build shows it.
- Nothing else changes. A release fills its version. A unit name takes its recorded version, also
  from an edge build, as it does today. A name with no bundle, a unit that no bundle records and a
  leftover placeholder still stop the pull. The lint is unchanged. `build` and `serve` fill
  nothing.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `version-placeholders`: the value of a bundle name for an edge build, the list of values that
  stop the fill, and the warning.

## Impact

- Package: `internal/pull` (the fill). No file under `schema/` and none under `cmd/` changes.
- Contract that changes: `docs/contracts.md` C16, the paragraph on version placeholders. The
  bundle format, the tag scheme, the workflow interface, `docs-kit.cue`, the pull config and the
  lock do not change, so no repository republishes a bundle.
- Consumers. opmodel.dev: move the pin of `opm-docs` in `site/Dockerfile`; its build of every
  `main` then fills, with no change to a script. cli, opm-controller and opm: nothing for this
  change; they may write placeholders in their pages once the site has moved its pin. core,
  library, catalog_opm, opm-portal, modules and enhancements: nothing.
- Release class: a minor of `opm-docs` (docs-kit is on 0.x), 0.13.0. Not breaking: a pull that
  stopped now succeeds, and no consumer relies on the stop. Title of the implementing pull
  request: `feat(pull): fill a version placeholder of an edge build`.

## User stories

- As a maintainer of the site, I want the build of every `main` to pass with pages that hold
  placeholders, so that the job stays a true check of all pages together.
- As a writer, I want a preview of my local build tree through the site to render a page with a
  placeholder, so that I can read the page before a release exists.
- As a maintainer of the site, I want the log to say when a page was filled with `edge`, so that
  a site version that names `edge` by mistake is seen.

## Enhancement

None.
