# ArchDoc

A CLI that manages a specification repository: a directory of Markdown documents
with YAML front matter, a fixed lifecycle, and cross-references the tool derives
rather than asks you to maintain.

There are five types of document, and a glossary of terms. An **RFC** proposes
how something should work. Once that thing is built, the spec has a page for it.
An **ADR** records a decision that constrains designs but is not itself
something the spec has a page for. The **spec** describes how the project works
now. It is edited whenever that behaviour changes. A **ref** holds research and
background, and is never normative. A **group** is optional. It lists documents
that belong together, such as those concerning one application in a repository
that describes several.

RFCs and ADRs are frozen once they reach a terminal status: `accepted`,
`rejected` or `withdrawn`. To change what an accepted document says, you write a
new one that updates or obsoletes it. The tool enforces that with twenty-three
lint rules, four more for pull requests, and a CI workflow it scaffolds for you.
It also generates an index of every derived relationship.

ArchDoc is pre-1.0. The document format and the process are settled. The
commands and flags may still change.

## Installing

ArchDoc needs git on `PATH`. It compares frozen documents with a branch of your
repository, which `archdoc.json` names.

With Homebrew, on macOS or Linux:

```
brew install archdochq/tap/archdoc
```

With the install script, on macOS or Linux:

```
curl -fsSL https://github.com/archdochq/archdoc/releases/latest/download/install.sh | sh
```

The script checks the download against the release's `checksums.txt`.

With Go, on any platform Go supports:

```
go install archdoc.dev/cmd/archdoc@latest
```

`go install` puts the binary in `$(go env GOPATH)/bin`, which is often not on
`PATH`. If `archdoc` is not found afterwards, add that directory to `PATH`.

Or download a binary for your platform, Windows included, from the
[releases page](https://github.com/archdochq/archdoc/releases).

[Installing ArchDoc](docs/guides/installing.md) covers each method in full,
including Windows and upgrading.

## Getting started

Create a directory, make it a git repository, and scaffold it:

```
mkdir myproject-spec && cd myproject-spec && git init
archdoc init
```

On a terminal, `archdoc init` asks for each setting below, pre-filled with its
default. A setting given as a flag is not asked for, and `--no-interaction`
takes every default without asking.

| Setting | Flag | Default |
| --- | --- | --- |
| Project name | `--name` | The directory name without a trailing `-spec`, so `myproject` here |
| Branch frozen documents are compared against | `--branch` | The current git branch, or `main` |
| Directory holding the document directories | `--root` | `.` |
| Strict lifecycle | `--strict`, `--no-strict` | Strict. `--no-strict` also permits draft to accepted and draft to rejected |
| Days before a ref's verified date is stale | `--ref-stale-days` | `180`. `0` disables the check |
| Licence for the new repository | `--license` | `none`. `mit` writes an MIT `LICENSE` |
| Guides for coding agents | `--agents` | Off |

`archdoc init` scaffolds the repository and writes `PROCESS.md`, which describes
the process ArchDoc enforces. It also writes a GitHub workflow that runs
`archdoc lint`, `archdoc index --check` and `archdoc glossary --check` on every
push and pull request.

On a pull request into the configured branch, the workflow runs
`archdoc lint --merge`. The flag adds the four merge rules, which check the
documents the pull request changes against that branch. The workflow then
writes those changes to the run's summary page, with `archdoc changes`.

Then commit the scaffold, write a first document and check it:

```
git add -A && git commit -m "Scaffold the specification"
archdoc new rfc "The first design"
archdoc lint
```

Commit before you write a document, because `archdoc lint` compares frozen
documents with the configured branch and warns while that branch has no
commits.

[Five minutes with ArchDoc](docs/guides/five-minutes.md) continues from here. It
takes an RFC to `accepted` and shows what happens when you edit it afterwards.

## Checking before you commit

To run the same checks before each commit, use
[pre-commit](https://pre-commit.com). Add this to `.pre-commit-config.yaml`:

```yaml
repos:
  - repo: https://github.com/archdochq/archdoc
    rev: v0.6.0
    hooks:
      - id: archdoc-lint
      - id: archdoc-index
      - id: archdoc-glossary
```

`archdoc-index` and `archdoc-glossary` regenerate `INDEX.md` and `GLOSSARY.md`
rather than only checking them. When either file changes, the commit stops. Add
the regenerated file and commit again.

The hooks build `archdoc` from source at `rev`, so `rev` pins the version the
hooks run, as `version` pins it in the workflow. Keep the two the same. If
`archdoc.json` is not at the root of the repository, add
`args: [-C, <directory>]` to each hook.

## Commands

| Command | What it does |
| --- | --- |
| `init` | Scaffold a repository. `--agents` adds guidance for coding agents |
| `new rfc\|adr\|ref "Title"` | Create the next-numbered document, in draft |
| `propose`, `accept`, `reject`, `withdraw` | Move a document through its lifecycle |
| `lint [--merge]` | Check every rule. `--merge` also checks a pull request against the configured branch |
| `changes [--json]` | List the documents the working tree adds, changes or removes, compared with the configured branch |
| `index [--check]` | Regenerate `INDEX.md`, or verify it is current |
| `glossary [--check]` | Regenerate `GLOSSARY.md` from `term/`, or verify it is current |
| `link [--suggest]` | Resolve `[[...]]` links, or offer new ones |
| `term add\|rename\|remove\|list\|show` | Maintain the glossary |
| `renumber <id\|path> [new-id]` | Change a document's number, following every reference to it but not the text of a link |
| `export [--out <dir>]` | Write the repository as JSON |
| `agents` | Install or refresh the guides for coding agents |
| `update` | Refresh what ArchDoc generates, after upgrading it |

No command creates a spec page or a group. Write them by hand, as
`spec/<path>.md` and `group/<name>.md`, in directories you create when you
first need them. [Concepts](docs/guides/concepts.md) describes each.

`-C <dir>` runs a command as if it had started in another directory. Use it
when the specification is in a repository beside the code, such as
`archdoc -C ../myproject-spec lint` from inside `myproject/`.

## Exporting as JSON

`archdoc export` writes the repository as JSON: every document with its front
matter, its parsed sections, its resolved links, and the relationships ArchDoc
derives. `--schema` prints the JSON Schema the output conforms to.
[`docs/EXPORT.md`](docs/EXPORT.md) describes the output.

The export exists so that a site rendering your specification does not
reimplement the front matter schema, the identifier rules or the derived
relationships. Bodies are raw Markdown. ArchDoc has no renderer and is not
acquiring one.

## Working with coding agents

`archdoc init --agents` writes `AGENTS.md` and a set of guides into the
repository, covering classification, authoring, backfilling, lint triage and
contributing by pull request. `archdoc agents` installs or refreshes them later.

The same guides are published as skills in
[archdochq/skills](https://github.com/archdochq/skills), for Claude Code,
Copilot CLI, Codex, Cursor, Gemini CLI and any agent `npx skills` supports. In
Claude Code:

```
/plugin marketplace add archdochq/skills
/plugin install archdoc@archdoc
```

The skills repository's README has the install line for each of the others.
Each stable release of ArchDoc writes that repository, so an installed copy
holds the guides from one release. They are the same files that release's binary
writes.

[Working with coding agents](docs/guides/coding-agents.md) covers both ways of
giving an agent the guides.

## Documentation

The guides are in `docs/guides/`:

- [Installing ArchDoc](docs/guides/installing.md)
- [Five minutes with ArchDoc](docs/guides/five-minutes.md)
- [Concepts](docs/guides/concepts.md)
- [Backfilling](docs/guides/backfilling.md)
- [A spec repository beside the code](docs/guides/beside-the-code.md)
- [Checking in CI: GitHub, GitLab and pre-commit](docs/guides/ci.md)
- [Working with coding agents](docs/guides/coding-agents.md)
- [Contributing by pull request](docs/guides/pull-requests.md)

The rest of the repository's documentation:

- [`spec/`](spec/) is ArchDoc's own specification, written with ArchDoc.
  `spec/spec/` describes what the tool does, and the RFCs and ADRs beside it
  record why.
- [`internal/template/PROCESS.md`](internal/template/PROCESS.md) specifies the
  process ArchDoc enforces, and is authoritative where anything else disagrees
  with it. It is also the copy shipped inside the binary and written by
  `archdoc init`.
- [`docs/DECISIONS.md`](docs/DECISIONS.md) records why the tool works the way it
  does, grouped by subject, including the alternatives that were tried and
  rejected.
- [`docs/TESTING.md`](docs/TESTING.md) covers how the suite is built and how to
  run it.
- [`docs/EXPORT.md`](docs/EXPORT.md) describes the JSON `archdoc export`
  produces.

## Licence

GNU AGPLv3. The full text is in `LICENSE`.

Use it however you like, including inside a company and including commercially.
Running it on your own documents creates no obligation.

The obligations apply when you pass ArchDoc on. If you distribute it, modified
or not, you must keep the licence with it and make the source available under
the same licence. If you run a modified version as a network service, you must
offer its users that version's source.

`archdoc init --license=mit` scaffolds an MIT licence for the spec repository
you are creating. That covers your documents and is unrelated to ArchDoc's own
licence.
