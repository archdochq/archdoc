---
id: RFC-0020
title: Spec pages and groups are created with archdoc new
status: proposed
created: 2026-12-12
decided:
depends: [ADR-0002]
updates: [RFC-0011, RFC-0013]
obsoletes: []
---

# RFC-0020: Spec pages and groups are created with archdoc new

## Abstract

`archdoc new` creates a spec page and a group, as it creates an RFC, an ADR and a ref. `new spec <title>` writes `spec/<slug>.md` and `new group <title>` writes `group/<slug>.md`, each holding the front matter its type requires and an H1 reading the title. `--path` names a spec page whose path is not the slug of its title.

## Motivation

A specification repository holds RFCs, ADRs, refs, spec pages, groups and terms. `archdoc new` creates the first three, and `archdoc term add` creates a term. A spec page and a group have no command. `archdoc new spec` and `archdoc new group` are refused, saying the type is named by its path, not numbered, and the refusal names nothing to do instead.

Each is written by hand, as a file in a directory `archdoc init` does not create. Its front matter has to hold the keys its type requires, which L01 reports where one is missing. Its H1 has to read the title, which L10 reports where it does not.

A design is recorded as implemented when a spec page includes it, so a repository needs its first spec page as soon as its first design is built. The working guide for coding agents carries the rule that a document is never created by hand, and excepts spec pages and groups from it.

## Proposal

### Concepts

| Concept | Meaning |
|---|---|
| Slug of a title | What `new` derives from a title for a filename: lowercased, runs of anything but ASCII letters and digits collapsed to one hyphen, and the ends trimmed. `HTTP routing` gives `http-routing` |
| Path of a spec page | Its path below `spec/` without the extension, which identifies it under [ADR-0002](../adr/0002-identity-is-the-filename-number.md): `spec/http/routing.md` is `http/routing` |
| Slug of a group | Its filename without the extension, which identifies it under [RFC-0011](0011-groups.md): `group/storage.md` is `storage` |

### Components

| Component | Responsibility |
|---|---|
| `internal/repo` | The path a new spec page or group takes: the slug of its title, or for a spec page the path given, checked segment by segment, and whether a document of the type already holds it. A numbered type's identifier and path as before |
| `internal/template` | `spec.md` and `group.md`. In `PROCESS.md`, Identity, where both types are said to be written by hand, and the entry for `new` under Tooling. In the working guide, the rule against creating a document by hand, which loses its exception, and the command list. In the spec pages guide, how a page and a group are created. The copies `archdoc update` writes follow from these |
| `cmd/archdoc` | `new` accepts `spec` and `group`, takes `--path`, refuses each flag that does not apply to the type, and offers both types where it prompts. Its usage, its short description and its refusals name five types |
| Specification pages | `commands.md`: the heading, account and options of `new`, and the account of its prompt under Interaction. `documents.md`: Identifiers, where `new` is said to refuse both types. `layout.md`: that `new` creates `spec/` and `group/` where they are absent, and Templates, which gains `spec.md` and `group.md` and an H1 that is the title alone |
| Documentation | `README.md`: its account of `new`. `docs/guides/concepts.md`, `docs/guides/five-minutes.md`, `docs/guides/beside-the-code.md` and `docs/guides/coding-agents.md`: where each says a spec page or a group is written by hand. `docs/guides/backfilling.md`: the list of what `new` refuses. `docs/DECISIONS.md`: why `new` creates a document that has no number, and why a path given is made of slugs |

The command reference [RFC-0014](0014-lint-rules-and-the-command-reference-are-published-as-data.md) publishes is read from the command itself, so its entry for `new` follows from the usage, the short description and the flag. No lint rule changes what it reports, and nothing in the index or the export changes.

### The command

```
archdoc new <rfc|adr|ref|spec|group> <title>
```

| Type | File written | Identifier |
|---|---|---|
| `rfc`, `adr`, `ref` | `<type>/<NNNN>-<slug>.md`, as before | The next number of the type, as before |
| `spec` | `spec/<slug>.md`, or `spec/<path>.md` where `--path` is given | None |
| `group` | `group/<slug>.md` | None |

| Flag | Effect |
|---|---|
| `--path <path>` | For a spec page, the path below `spec/` it is written at, without the extension, in place of the slug of its title |

```
archdoc new spec "Database"                          writes spec/database.md
archdoc new spec "Routing" --path http/routing       writes spec/http/routing.md
archdoc new group "Storage"                          writes group/storage.md
```

The short description of `new` reads "Create a document of a type from its template", since the document it creates is no longer always numbered.

| Rule | Detail |
|---|---|
| Title | Required for every type, and refused as a numbered type's is: where it is empty, contains a line break, holds a `[[...]]` wiki link, would be written as a heading that does not read back as the title, or has an empty slug. The last holds under `--path` as well |
| `--path` | One or more segments separated by `/`, each a slug as the slug of a title is, made of lowercase ASCII letters and digits in runs separated by single hyphens. Anything else is refused, naming the segment, which covers an empty segment, `.` and `..`, an absolute path, a backslash, an extension and an uppercase letter. Refused for every type but `spec` |
| A path already taken | Refused where a file is already at the path, naming it. Refused where a document of the type holds the path under another case, or lies in a directory that is one of the path's own under another case, naming that document. A filesystem that ignores case holds the two as one |
| Directories | `spec/`, each directory on the way to a nested page, and `group/` are created where absent. `archdoc init` creates neither, as before. Refused where `spec`, `group` or a directory on the way is a file, naming it |
| Outside the repository | Refused where a directory on the way to the file resolves outside the repository, through a symbolic link, before anything is written, as `new` refuses for a numbered type |
| `--backfill` | Refused for `spec` and `group`, which have no status, as it is for `ref`. `--status`, `--created` and `--decided` apply only with it, as before |
| `--as-of` | Refused for `spec` and `group`, as for every type but `ref` |
| `--path` with `--backfill` or `--as-of` | Refused, since each of those leaves no spec page to create |
| `includes` and `documents` | Written empty. Naming what a page includes, or a group's members, is an ordinary edit, as adding a document to a group is under [RFC-0011](0011-groups.md) |
| A spec page at `glossary` | Written as any other. [RFC-0007](0007-the-glossary-is-a-type-of-its-own.md) releases the name to ordinary spec pages, and L19 reports the page as a warning, as it does however the page was made |
| `term` | Still refused. The refusal names `archdoc term add`, which takes the definition a term needs. That the type is named by its path, not numbered, is no longer the reason given |
| Output | The path written, relative to `root`, as for a numbered type. `INDEX.md` is not regenerated, as `new` regenerates it for no type |
| The branch | Not read. Neither type has a status, so neither is ever frozen |

This amends [RFC-0011](0011-groups.md), under which a group is written by hand, `archdoc new group` is refused, and the working guide says a group is written by hand. It amends the account of `--as-of` in [RFC-0013](0013-a-ref-can-record-an-exchange.md), which is refused for a spec page and a group as it is for an RFC and an ADR.

### What is written

`archdoc new spec "Database"` writes `spec/database.md`:

```markdown
---
title: Database
includes: []
---

# Database
```

`archdoc new group "Storage"` writes `group/storage.md`:

```markdown
---
title: Storage
documents: []
---

# Storage
```

| Rule | Detail |
|---|---|
| `title` | The title as given, written as a YAML string and quoted where YAML would otherwise read it as something else, as every template writes it |
| The H1 | The title alone, as [RFC-0011](0011-groups.md) gives a group's and `markdown.md` a spec page's |
| The body | Nothing after the H1. Neither type has a required section, and neither template carries a comment |
| Lint | Each file is written with no finding under lint, apart from the L19 warning on a spec page at `glossary`. An empty `includes` and an empty `documents` are valid, and a group with nothing after its H1 has an empty description in the export |

### Prompts

With a terminal on stdin, `new` prompts for the type and the title it was not given, in one form, as before.

| Rule | Detail |
|---|---|
| Type | The select offers five types. After the ref come `Spec page: how the project works now` and `Group: documents that belong together` |
| `--backfill` | Offers an RFC and an ADR only, as before |
| `--as-of` | Offers a ref only, as before |
| `--path` | Offers a spec page only |
| `--path` itself | Not prompted for. The rule under Interaction in `commands.md` covers an optional flag whose value is written to a file, and the value of `--path` names a file without being written to one. A spec page chosen in the form is written at the slug of its title |
| `as_of` | Asked for in the same form once the type is a ref, as [RFC-0013](0013-a-ref-can-record-an-exchange.md) describes, and for no other type |
| A prompted title | Checked as it is typed, as before. The path it gives is checked once the form is complete, as a file already at the path is today |

Without a terminal, or with `--no-interaction`, a missing type or title is a usage error naming the five types.

### Errors

| Condition | Result |
|---|---|
| A type that is not a document type | Refused, naming `rfc`, `adr`, `ref`, `spec` and `group` |
| `new term` | Refused, naming `archdoc term add` |
| A missing type or title where nothing can be prompted for | A usage error naming the five types |
| `--backfill` with `spec` or `group` | Refused, saying the type has no status, so it cannot be backfilled |
| `--as-of` with `spec` or `group` | Refused, saying `--as-of` only applies to a ref |
| `--path` with any type but `spec` | Refused, saying `--path` only applies to a spec page |
| `--path` with `--backfill` or `--as-of` | Refused, naming the two flags |
| A title that is empty, contains a line break, holds a wiki link, does not read back as a heading, or has an empty slug | Refused, as for a numbered type |
| A segment of `--path` that is not a slug | Refused, naming the segment and the form a segment takes |
| A file already at the path | Refused, naming the path, as for a numbered type |
| A document of the type at the path under another case, or in one of its directories under another case | Refused, naming that document |
| `spec`, `group` or a directory on the way that is a file | Refused, naming it |
| A directory that resolves outside the repository | Refused, and nothing is written |

Where more than one applies, the first in the order of this table is reported. Every refusal exits 1 and writes nothing, and each is made before anything is prompted for where the command line already decides it.

## Alternatives considered

The design rests on [ADR-0002](../adr/0002-identity-is-the-filename-number.md), under which a spec page is identified by its path below `spec/` and the slug in a filename is derived from the title at creation. Whether `new` is the command at all is a resolved question, below.

- **Lifting the refusal of `term` as well.** Lost because a term is created with a definition and, optionally, the document that named it. `new <type> <title>` has no arguments for either, and `archdoc term add` already takes both.
- **The path as the argument, with the title derived from it.** Lost because a title cannot be read back from a path. `http/routing` does not say whether the page is titled `Routing` or `HTTP routing`.
- **The path as a third argument.** Lost because only a spec page would read it. A value one type reads is a flag here, refused for the others, as `--as-of` is for every type but a ref.
- **`--path` for a group.** Lost because groups sit directly under `group/`, so the flag would have no directory to name. It would only give a group a slug other than its title's, which renaming the file does.
- **Accepting any path under `--path`.** Lost because a path as typed can be absolute, climb with `..`, use a backslash or carry an extension. Each needs a refusal of its own, where requiring slugs is one check. A page whose path is not made of slugs is still written by hand.
- **Creating `spec/` and `group/` in `archdoc init`.** Lost because every repository scaffolded before would still lack them, so `new` creates them either way, and `group/` is optional.

## Backwards compatibility

`archdoc new spec` and `archdoc new group`, each given a title, exit 1 today without writing anything. Each now writes a file and exits 0. Anything relying on the refusal no longer gets it.

`archdoc new term` is still refused and still exits 1, with a different message. The refusal of a type that is not a document type names five types where it named three, as does the usage error for a missing type or title.

`archdoc new rfc`, `new adr` and `new ref` write what they wrote, under the same flags. Where `new` prompts for the type, the select holds two more options, after those it held.

Existing spec pages and groups are read as before, whatever their paths. A page whose path is not made of slugs stays valid and is reported by nothing. No front matter key is added, so no document changes under L01, and the index and the export are unchanged for a repository that creates nothing.

`archdoc init` writes what it wrote. A repository scaffolded by any earlier release gains `spec/` or `group/` when `new` first writes into it.

The entry for `new` in the command reference changes its `use` and `short` and gains the `--path` flag. That is data within the shape `reference/v1.json` describes, which does not change.

The test asserting that a group is given no path, `TestAGroupIsNotCreatedByNumber`, asserts instead the path a group and a spec page take. The test pinning the `use` of `new` in the command reference pins the new usage. The tests of `new` gain a spec page from a title, one under `--path` in a directory that does not exist, a group, and each refusal in the Errors table. They also gain a repository in which `new spec` and `new group` are followed by `lint`, and by `index` then `index --check`, each exiting 0.

## Resolved questions

### Is `new` the command for a document that has no number?

`new` has meant the next-numbered document, and its refusal of `spec`, `term` and `group` says so. The proposal widens it to every type but the term, which changes its short description and the wording of `commands.md`.

Commands of their own, `archdoc spec add` and `archdoc group add`, would leave `new` as it is and add two commands that only create. `archdoc term` is a command of its own, with `add` beside `rename`, `remove`, `list` and `show`.

> Yes. A spec page and a group are each created from a title alone, which is what `new <type> <title>` takes. `archdoc spec` and `archdoc group` would each hold `add` and nothing else. `group add` also reads as adding a member to a group, which [RFC-0011](0011-groups.md) leaves to an ordinary edit. `archdoc term` stays as it is, holding `rename`, `remove`, `list` and `show` beside `add`.

## Changelog
