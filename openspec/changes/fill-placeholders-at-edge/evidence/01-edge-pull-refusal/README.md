# A pull at edge with a placeholder: what `opm-docs` does today

Two runs of `opm-docs`, built from `main` of this repo at commit `bf62fde` (the code of release
0.12.0), on 2026-12-17. Both use a scratch source repo and a local bundle tree, with no registry
and no network.

## Run 1: a bundle name at edge is refused

The files of this folder are the inputs:

- `docs-kit.cue`: one docs project, `cli`, with one Markdown source.
- `install.md`: the page, stored in the scratch repo as `docs/site/start/install.md`. It holds
  `{{opm:cli.version}}` in a sentence and in a download link.
- `bundles.cue`: the pull config. One site version, `v1.0`, with its anchor `cli` at tag `edge`.

The commands, run in the scratch repo after one commit on `main`:

```sh
opm-docs build --out <out>
opm-docs pull --config bundles.cue --out <bundles> --local cli@v1.0=<out>/cli
```

`build` exits 0 and writes a manifest with `"version":"edge"`, `"revision":0` and
`"source":{"repo":"example/cli","commit":"<sha>","ref":"main"}`. The manifest holds no other
version of the project.

`pull` prints nothing on standard output, prints this one line on standard error, and exits 2:

```text
opm-docs: v1.0: cli edge: start/install.md: placeholder "{{opm:cli.version}}": the value is edge, not a version (cli edge was pulled at tag edge); pull a release of it
```

Nothing is unpacked: the output folder holds no `_versions/` tree.

The test of the repo for the same case, `TestFillRefusesEdge` in
`internal/pull/placeholders_test.go`, passes at this commit: it expects the refusal.

## Run 2: a unit name at edge is filled already

The same scratch repo, with two changes. `docs-kit.cue` records a unit:

```cue
bundles: cli: {
	placement: {kind: "docs", root: "/docs/"}
	version: {from: "tag", prefix: "v"}
	sources: [{kind: "markdown", dir: "docs/site"}]
	units: "opm-controller-module": {key: "modules/opm_controller"}
}
```

The repo holds `.release-please-manifest.json` with `"modules/opm_controller": "0.1.1"`, and the
page holds only `Module version {{opm:opm-controller-module.version}}.`

`build` writes `"version":"edge"` and `"units":{"opm-controller-module":"0.1.1"}`. The same
`pull` command exits 0, prints `opm-docs pull: v1.0 cli (anchor) edge (local)`, and the pulled
page holds `Module version 0.1.1.`

So at edge a unit name has a value today, and only the five bundle names are refused.

## Who pulls a site version at edge

Read in the site's repo, open-platform-model/opmodel.dev, at commit `ca150c0` of its `main`:

- The task `build:edge` of `Taskfile.yml` runs `site/scripts/edge-config.sh`, which writes a pull
  config with the one site version `v1.0`: the anchor `cli` at tag `edge`, every other docs
  project at tag `edge` under `tags`, and no `pinned` list. Then it pulls and builds.
- The job `sources-main` ("Source pages on main (not published)") of
  `.github/workflows/site.yml` runs that task. It is no required check, it publishes nothing, and
  it uploads only the lock of the pull. It fails when a docs bundle of the stamp is not at
  `edge`.
- `site/scripts/check-pages.sh` checks the URLs that the site serves itself. It reads no version
  out of a page and follows no link to another host.
- `site/scripts/run-in-image.sh` passes a local bundle tree of a writer to the pull as
  `--local <project>@<site version>=<dir>`. A tree that `opm-docs build` wrote is an edge build,
  so this preview meets the refusal of run 1 too.

At the same date no page of cli, opm-controller, opm or opmodel.dev holds a placeholder on its
`main`, so the refusal has not fired in a real build yet.
