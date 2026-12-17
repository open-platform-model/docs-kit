# Decisions

The ledger tool printed this file from questions.yaml. Do not edit it: the next print writes it again.

## Least confident

### What does the pull write for a placeholder of a bundle name when that bundle is an edge build?

> The word edge, as the manifest holds it: v{{opm:cli.version}} becomes vedge

**Doubt:** The owner may read a build of every main, or a preview, as the page a reader will get; then an install command with vedge reads as a fault, where the newest release would read as true.

### Does the pull say that it wrote the word edge into a page, or does the fill at edge need a switch?

> The pull succeeds and prints one warning for each site version and name that it filled with edge

**Doubt:** A site version that names edge for a project by mistake now publishes pages with vedge and only a warning in the log, where the pull stopped before.

### Where do the tests of the fill at edge go?

> The Run function of the pull, with the registry inside the test process and with local trees, as every test of the fill does

**Doubt:** No test proves what the command itself prints and that it exits 0; a fault in that wiring would pass the tests.

## Product design

| Decision | Decided | By |
| --- | --- | --- |
| What does the pull write for a placeholder of a bundle name when that bundle is an edge build? | The word edge, as the manifest holds it: v{{opm:cli.version}} becomes vedge | agent |
| Does the pull say that it wrote the word edge into a page, or does the fill at edge need a switch? | The pull succeeds and prints one warning for each site version and name that it filled with edge | agent |
| What stays as it is? | Everything but the bundle name of an edge build: a release fills its version; a name with no bundle, a unit that no bundle records and a leftover placeholder stop the pull; a unit name takes its recorded version, also from an edge build; the lint is unchanged; build and serve fill nothing | rule |
| Which type does the title take, and what does the change release? | feat with no breaking mark: opm-docs 0.13.0 | agent |

### What does the pull write for a placeholder of a bundle name when that bundle is an edge build?

> The word edge, as the manifest holds it: v{{opm:cli.version}} becomes vedge

**Why:** The rule of the fill stays one sentence with no exception: a bundle name takes the version that its bundle records, and for an edge build that is the word edge. The page then states only what the bundle proves. The build of every main is read by no one and no check reads a version out of a page, so a value that looks like a version buys nothing there, and a download link or an install command with vedge is plainly not a release to a writer who previews a page.

**Not chosen:**

- The newest released version of that project: v{{opm:cli.version}} becomes v1.0.0-beta.18: No edge bundle holds it. From a new manifest field it is a change of the bundle contract that every publishing repo must pick up, after the site; from the registry it fails for an offline pull and for a local tree. Either way a bundle with no recorded release still needs one of the other answers, and the command would install the last release from a page that describes main.
- A made-up version that is marked as no release: v{{opm:cli.version}} becomes v0.0.0-edge: The version is invented: no source proves it, and it reads like a release that exists. Its one gain, valid version syntax, has no reader, because nothing parses the value.
- The name of the branch, as the manifest holds it: v{{opm:cli.version}} becomes vmain: It reads no better than edge in a link or a command, and the word of the site and of the tags for a build of main is edge.

---

### Does the pull say that it wrote the word edge into a page, or does the fill at edge need a switch?

> The pull succeeds and prints one warning for each site version and name that it filled with edge

**Why:** The warning costs one line in a log and shows a site version that names edge by mistake. The refusal was never a guard against a published edge build: a page with no placeholder always passed it.

**Not chosen:**

- The pull succeeds and prints nothing: A site version that names edge by mistake would show vedge with no trace in the log of its build.
- The refusal stays the default, and a new option of the pull allows the fill at edge: A new option is a new contract of the pull that the site's task for every main and each preview script must pass, for builds that publish nothing.

---

### What stays as it is?

> Everything but the bundle name of an edge build: a release fills its version; a name with no bundle, a unit that no bundle records and a leftover placeholder stop the pull; a unit name takes its recorded version, also from an edge build; the lint is unchanged; build and serve fill nothing

**Why:** The spec of the placeholders states each of these, and the idea asks for the fill at edge only.

---

### Which type does the title take, and what does the change release?

> feat with no breaking mark: opm-docs 0.13.0

**Why:** The pull gains a behaviour: a config that stopped now gives pages. No consumer must change anything to keep working.

**Not chosen:**

- fix: opm-docs 0.12.1: The refusal was specified and tested, so the change corrects no fault of a promise; it changes the promise.
- feat with a breaking mark and a migration note: opm-docs 0.13.0: No consumer relies on the refusal: the one pull at edge publishes nothing, and no page of any repo holds a placeholder yet.

---

### Critical behaviours

| Behaviour | Criterion | Why | Marked by |
| --- | --- | --- | --- |
| An edge build takes the word edge | public-contract | Pages of other repos and the builds of the site rely on what the pull writes for a name, and docs/contracts.md states it as a contract. | agent |

## Architecture design

| Decision | Decided | By |
| --- | --- | --- |
| Which parts of opm-docs change? | Only the fill inside the pull: no manifest field, no schema, no key of the pull config, no option of a command | agent |
| Where do the tests of the fill at edge go? | The Run function of the pull, with the registry inside the test process and with local trees, as every test of the fill does | agent |
| Which contract text changes, and which repo must act? | The paragraph on version placeholders of the pull contract in docs/contracts.md and the adoption note in docs/orchestration.md change. opmodel.dev moves its pin of opm-docs to get the fill at edge; cli, opm-controller and opm need nothing for this change; no bundle changes, so no repo republishes | rule |

### Which parts of opm-docs change?

> Only the fill inside the pull: no manifest field, no schema, no key of the pull config, no option of a command

**Why:** The word edge is in the manifest of every edge build already, so the fill has all it needs.

**Not chosen:**

- The fill, and a new manifest field that the build writes with the last release of the project: It belongs to the answer of the newest release, which was not chosen: a contract change for every publishing repo.

---

### Where do the tests of the fill at edge go?

> The Run function of the pull, with the registry inside the test process and with local trees, as every test of the fill does

**Why:** Every test of the fill goes there: it shows the pulled pages, the error and the warning that the pull hands to its warning function.

**Not chosen:**

- The opm-docs command as a process: No test of the repo runs the pull command against a registry. It would add only the printed form of the warning and the exit code, which the command wires the same way for every pull.

---

### Which contract text changes, and which repo must act?

> The paragraph on version placeholders of the pull contract in docs/contracts.md and the adoption note in docs/orchestration.md change. opmodel.dev moves its pin of opm-docs to get the fill at edge; cli, opm-controller and opm need nothing for this change; no bundle changes, so no repo republishes

**Why:** The constitution of the repo says that a change to a contract names every repo that consumes it and what each must do.

## Program design

| Decision | Decided | By |
| --- | --- | --- |
| What does the warning say, and how often? | One line for each site version and name that a page of it holds, in the order of the list of names: <site version>: <bundle>: placeholder "{{opm:<name>.version}}" is filled with edge: the bundle is an edge build, not a release | agent |
| Which files hold the change? | The file of the fill, internal/pull/placeholders.go, and its test file; the test of the refusal at edge gives way to tests of the fill at edge | agent |

### What does the warning say, and how often?

> One line for each site version and name that a page of it holds, in the order of the list of names: <site version>: <bundle>: placeholder "{{opm:<name>.version}}" is filled with edge: the bundle is an edge build, not a release

**Why:** The line names what a reader of the log must act on, the site version and the bundle; the pages follow from the name.

**Not chosen:**

- One line for each page that holds such a placeholder: The build of every main would print a line for each page, and other warnings would drown.

---

### Which files hold the change?

> The file of the fill, internal/pull/placeholders.go, and its test file; the test of the refusal at edge gives way to tests of the fill at edge

**Why:** The change is one branch of the function that collects the values and one message; the message that says the value is edge, not a version, goes away with the refusal.

**Not chosen:**

- A new file for the edge case: It would split code that reads as one function.

## Slices and tests

| Decision | Decided | By |
| --- | --- | --- |
| How is the change cut into slices? | One slice: the tests of the fill at edge, the fill, and the contract text | agent |

### How is the change cut into slices?

> One slice: the tests of the fill at edge, the fill, and the contract text

**Why:** One scenario group, one part and one seam; the contract text is true only together with the code.

**Not chosen:**

- Two slices: the code, then the contract text: Between the two commits the contract would state a refusal that the code no longer makes.
