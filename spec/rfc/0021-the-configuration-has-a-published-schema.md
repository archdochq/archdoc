---
id: RFC-0021
title: The configuration has a published schema
status: proposed
created: 2026-12-12
decided:
depends: [ADR-0005, ADR-0022]
updates: [RFC-0006, RFC-0014]
obsoletes: []
---

# RFC-0021: The configuration has a published schema

## Abstract

`archdoc.json` gains a JSON Schema, embedded in the binary and published at `schema/config/v1.json` with the `$id` `https://archdoc.dev/schema/config/v1.json`. The file may name a schema in an optional `$schema` key, whose value is checked to be a string and changes nothing. The reference takes each key's description from the new schema.

## Motivation

`archdoc.json` is edited by hand. `archdoc init` writes it once, and every later change to it is typed into the file. Until `v0.6.0` every key was one `init` writes. `acknowledged`, added under [RFC-0017](0017-warnings-on-frozen-documents-can-be-acknowledged.md), is typed by hand and holds an object of lists. A key misspelt or given the wrong type is reported when a command next loads the file.

Nothing an editor or a validator reads describes the file. The reference of [RFC-0014](0014-lint-rules-and-the-command-reference-are-published-as-data.md) publishes its keys, their types and their defaults as data, in a shape of ArchDoc's own. The export schema's `config` definition is a JSON Schema, and it describes the configuration as exported. There every setting is present with its default applied, and the file has to hold only `name`.

By a convention among editors, a `$schema` key in a JSON file gives the address of the schema to check it against. `archdoc.json` cannot carry one. The decoder refuses every key it does not know, so a file naming a schema fails to load.

## Proposal

### Concepts

| Concept | Meaning |
|---|---|
| Config schema | The JSON Schema describing `archdoc.json`, embedded in the binary and published |
| Setting | Any key of `archdoc.json` but `$schema`, which is `name`, `branch`, `root`, `strict`, `ref_stale_days` or `acknowledged` |
| Configuration table | Each key of `archdoc.json` as data in `internal/config`, with its JSON type, whether it is required and its default, as [RFC-0014](0014-lint-rules-and-the-command-reference-are-published-as-data.md) introduced it |
| `$schema` | A key of `archdoc.json` for the address of the schema the file is written against. It is the one key of the file the exported `config` does not carry |

### Components

| Component | Responsibility |
|---|---|
| `internal/config` | The embedded config schema, `internal/config/schema.json`. `$schema` as the first entry of the configuration table and as a key `Load` accepts. The tests under Agreement that read the schema, the table and `Load` |
| `internal/reference` | Each key's description, taken from the config schema, and `$schema` as the first key it lists |
| `internal/export` | The test holding the descriptions in the export schema's `config` definition to the config schema's. The test that the exported `config` does not carry `$schema`. The export and its schema are unchanged |
| `cmd/archdoc` | The test that the file `init` writes holds no `$schema` |
| Published schemas | `schema/config/v1.json`, generated from the embedded schema |
| Specification pages | `layout.md` gains the `$schema` key, and that `init` does not write it. It gains the schema's address, the rule for its number, how the schema is published and the tests that hold it. Its account of a missing key excepts `$schema`, which has no default. `commands.md` names the config schema as the source of the descriptions in the reference's `config`. `architecture.md` names the config schema in `schema/`, beside `internal/config`, and among what `internal/reference` builds the reference from. `export.md` states that `config` does not carry `$schema`, and lists the two tests `internal/export` gains |
| `PROCESS.md` | The embedded copy gains the `$schema` key and the schema's address, under Configuration. `init` and `update` write that copy, and `spec/PROCESS.md` in this repository is refreshed from it |
| Documentation | `docs/guides/concepts.md` gains the key and the schema's address, and its account of a missing key excepts `$schema`. `docs/EXPORT.md` states that `config` does not carry `$schema`. `docs/DECISIONS.md` records why the config schema is not the export's `config` definition, and why the value of `$schema` is checked only to be a string. It records how the schema is held to `Load`, and why its number moves by what the schema refuses. Its account of the test of the defaults names `$schema` as excepted. |
| The site | Serving each config schema at its `$id`. The site is held in another repository |

### The schema

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://archdoc.dev/schema/config/v1.json",
  "title": "archdoc.json",
  "description": "The configuration of a specification repository managed with ArchDoc. From one tagged release to the next the schema accepts every file it accepted before, or takes the next number.",
  "type": "object",
  "required": ["name"],
  "additionalProperties": false,
  "properties": {
    "$schema": {
      "type": "string",
      "description": "The schema this file is written against. Any string is accepted, and it changes nothing ArchDoc does."
    },
    "name": {
      "type": "string",
      "minLength": 1,
      "description": "The project name, used in the headings of the README and INDEX.md."
    },
    "branch": {
      "type": "string",
      "default": "main",
      "description": "The branch frozen documents are compared against."
    },
    "root": {
      "type": "string",
      "default": ".",
      "description": "The directory holding the document directories and the files archdoc generates, relative to the directory holding archdoc.json."
    },
    "strict": {
      "type": "boolean",
      "default": true,
      "description": "True keeps the transition graph as PROCESS.md gives it. False also permits draft to accepted and draft to rejected."
    },
    "ref_stale_days": {
      "type": "integer",
      "minimum": 0,
      "default": 180,
      "description": "How old a ref's verified date may be. 0 disables the check."
    },
    "acknowledged": {
      "type": "object",
      "additionalProperties": {
        "type": "array",
        "items": {"type": "string"},
        "minItems": 1,
        "uniqueItems": true
      },
      "default": {},
      "description": "Frozen documents, by path within root, and the rules whose warnings on each are accepted and left out of lint."
    }
  }
}
```

Each key is a property carrying its type, its description, and its default where the configuration table gives one. The description of each setting is the one the export schema's `config` definition gives it, less what is true only of the export. That definition's description of `acknowledged` goes on to say the value is empty where the file names none.

A file `Load` accepts passes the schema, read as `Load` reads it. `Load` reads through Go's JSON decoder, which keeps the last of a repeated key, and joins the paths of a repeated `acknowledged`. It also puts U+FFFD in place of bytes and escapes that are not Unicode text. A validator that reads such a file another way can refuse it.

The reverse does not hold. `Load` refuses files the schema passes, among them:

- a `branch` git would refuse as a branch name
- a `root` that is absolute, or that leads outside the directory holding `archdoc.json` as written or as resolved
- a `ref_stale_days` written with a fraction or an exponent, such as `180.0`, or too large for the integer `Load` holds

### Publication

The schema is embedded in the binary and published at `schema/config/v1.json` in the source repository. `go test ./internal/config -update-schema` generates the published copy from the embedded one. A test compares the two byte for byte, as one does for the export's and the reference's. The schema's `$id` follows the identification [ADR-0022](../adr/0022-the-export-schemas-are-identified-by-archdoc-dev-urls.md) gives the export's schemas from v3.

The project's site, `archdoc.dev`, serves each config schema at its `$id`, as the latest tagged release publishes it. Nothing in this repository holds the site to that.

The docs bundle of [RFC-0016](0016-a-release-carries-its-documentation-and-an-install-script.md) holds every file under `schema/`, so it carries the config schema with no change to its shape. The `schemas` field of its manifest holds the export's number and the reference's, each taken from the reference, and is unchanged.

### The number

The schema's number is `1`. It is held in the schema's `$id` and in its published path, and no setting holds it. A file naming the `$id` in `$schema` carries the number there, and no command compares it. A release embeds one config schema. A schema's `$id` changes only when its number does.

The rule is applied at each tagged release, to its schema and the schema of the tagged release before it. Pre-releases are tagged releases. A change made and undone between two of them is not counted.

| Rule | Detail |
|---|---|
| Under one number | The later schema accepts every file the earlier one accepts |
| The next number | Where the later schema would refuse a file the earlier one accepts, it takes the next number. The number moves at most once between two tagged releases |
| Published | The schema of each number stays published at `schema/config/v<n>.json` in the source repository |

Each change below is the difference between those two schemas.

| Change | Number |
|---|---|
| A key of `archdoc.json` added as optional | Stays |
| A key of `archdoc.json` added as required | Moves |
| A key of `archdoc.json` removed | Moves |
| A constraint loosened, such as an empty list permitted under `acknowledged` | Stays |
| A type widened, such as `integer` to `number` | Stays |
| A type narrowed or replaced, or a constraint tightened | Moves |
| A description or a default changed | Stays |

The rows for a key hold because the schema permits no key it does not declare. A keyword whose effect depends on the validator, such as `format`, counts as a constraint.

The rule compares two schemas. A constraint added to the schema moves the number even where `Load` already refuses every file it refuses. A default changed leaves the number, though it changes what a repository holding no such key does.

The schema's `description` states the first two rules, as the export's and the reference's each state theirs. No test holds the rule.

### The `$schema` key

```json
{
  "$schema": "https://archdoc.dev/schema/config/v1.json",
  "name": "Example"
}
```

| Rule | Detail |
|---|---|
| Optional | A file without it loads as before |
| Value | A string. Anything else, `null` included, is a configuration error |
| No effect | No command fetches, resolves or compares the value. A file naming any other address loads as one naming the config schema's `$id` does |
| Not exported | The exported `config` does not carry it |
| Not written | `init` does not write it, and no command adds it to a file |
| Listed | The configuration table and the reference's `config` list it first, as a string that is not required and has no default |

This amends [RFC-0006](0006-the-export-publishes-what-it-parsed.md), which has `config` publish every setting `archdoc.json` holds. `$schema` is the one exception. `config` publishes every other key of the file.

### The reference

The reference takes each key's description from the config schema. This replaces the source [RFC-0014](0014-lint-rules-and-the-command-reference-are-published-as-data.md) gives, the `config` definition of the embedded export schema, in its account of the reference's `config` and of `internal/export`. The rest of that design stands.

The export schema's `config` definition holds no `$schema`, and the reference describes every key.

### Agreement

| Test | Holds |
|---|---|
| Published copy | `schema/config/v1.json` is the embedded schema, byte for byte, and its `$id` is `https://archdoc.dev/schema/config/v1.json` |
| Configuration table | The schema declares every key in the table and no other. Each has the table's type and default, and `required` names the keys the table requires. Each default passes the schema of its key |
| Defaults | The test [RFC-0014](0014-lint-rules-and-the-command-reference-are-published-as-data.md) gave `internal/config` stands. A file holding only `name` loads with each default the table gives. It excepts `$schema`, which has no default |
| Accepted files | Each file in a list loads, and passes the schema |
| Refused files | Each file in a list fails the schema, and is refused by `Load` |
| Export descriptions | For each setting but `acknowledged`, the export schema's `config` definition gives the config schema's description. Its description of `acknowledged` opens with the config schema's |
| Reference | The reference's `config` lists `$schema` first, and gives each key the config schema's description |
| Export | The exported `config` of a file holding `$schema` is that of the same file without it |
| `$schema` | A file whose `$schema` is a string loads, with every setting as it would be without the key. A file whose `$schema` is anything else is refused |
| `init` | The file `init` writes holds no `$schema` |

The accepted files sit at the edge of each constraint:

- the file `init` writes
- a file holding only `name`, and one whose `name` is one character
- a `ref_stale_days` of `0`
- an empty `root`, and an empty `$schema`
- an empty `acknowledged`, one holding a path with one rule, and a rule that is an empty string

The refused files break one constraint each:

- a file that is not an object
- a file without `name`, and one whose `name` is empty
- an unknown key, and a known key in another case
- for each key, a value of another type, and `null`
- a negative `ref_stale_days`
- in `acknowledged`, a value that is not a list, an empty list, and a rule listed twice
- in a list under `acknowledged`, a number, and `null`

### Dependencies

Evaluating a file against the schema takes a JSON Schema validator. Under [ADR-0005](../adr/0005-the-dependency-list-is-closed.md), as [ADR-0025](../adr/0025-the-dependency-list-adds-pflag-and-x-text.md) and [ADR-0026](../adr/0026-documents-are-read-with-goldmark.md) amend it, a need that would take another library is met with the standard library or not met. That holds in a test as in the binary.

The tests of files evaluate the schema with code of their own, written against the standard library. It applies the keywords the schema uses to refuse a file, which are `type`, `required`, `properties`, `additionalProperties`, `minLength`, `minimum`, `items`, `minItems` and `uniqueItems`. It reads `$schema`, `$id`, `title`, `description` and `default` and applies none of them. It walks the whole schema before evaluating, and the test fails on any other keyword. It reads a number as JSON Schema does, so `180.0` is an integer to it.

### Errors

| Condition | Result |
|---|---|
| `$schema` holds anything but a string | A configuration error naming the key, with exit code `1`, as for any other fault in `archdoc.json` |

### Examples

Each file below holds a `name` beside what is shown.

A file holding `"$schema": "https://archdoc.dev/schema/config/v1.json"` and `"ref_stale_day": 90` fails the schema, which permits no property of that name. `Load` refuses it for the same key.

A file holding `"$schema": "./schema/config/v1.json"`, naming a copy of the schema on disk, loads. A file holding `"$schema": 1` is a configuration error.

A file holding `"ref_stale_days": 180.0` passes the schema and is a configuration error.

### Out of scope

- **An entry in a schema catalogue.** A catalogue matches a schema to a file by the file's name, and is held outside this repository.

## Alternatives considered

The design rests on two ADRs. Under [ADR-0005](../adr/0005-the-dependency-list-is-closed.md) no validator is added as a library. The schema's `$id` follows the identification [ADR-0022](../adr/0022-the-export-schemas-are-identified-by-archdoc-dev-urls.md) gives the export's schemas.

- **Publishing the schema and leaving `$schema` refused.** Lost because a file could then not name the schema that describes it.
- **Measuring a refusal against what `Load` accepts.** Lost because that depends on how a file is read, as a repeated key shows. Two schemas can be compared with nothing else.
- **Stating no rule for the number.** Lost because nothing would then say whether the schema of a number stays published.

## Backwards compatibility

No file that loads today is refused. A file holding `$schema` fails to load today, as one holding any unknown key does. From the release carrying this design it loads where the value is a string.

A file holding `$schema` still fails to load under an earlier release, whether that release is pinned in CI or installed. The copy of the file on the configured branch, and at the merge base, is read for `root` and `strict` alone. A `$schema` key there changes nothing.

`PROCESS.md` changes, so `archdoc update` shows a difference in a repository scaffolded earlier. `update --check` exits `2` there until the difference is applied.

The reference's `config` gains an entry for `$schema`, as its first. It is the first key that is neither required nor given a default, and the first with no property in the export schema's `config` definition. The description of `acknowledged` loses the sentence saying the value is empty where `archdoc.json` names none. No field of the reference changes type, and its `schema` stays `1`.

The export, its schema and the shape of the docs bundle are unchanged. The bundle holds one more schema, and its manifest's `schemas` still names the export and the reference alone.

Until the site serves the schema, a file naming its `$id` names an address that reaches nothing.

## Open questions

## Changelog
