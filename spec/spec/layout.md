---
title: Layout
includes: [RFC-0001, RFC-0007, RFC-0010, RFC-0011, RFC-0013, RFC-0017, ADR-0017]
---

# Layout

A specification repository is a directory containing `archdoc.json` and, under `root`, the document directories. `init` creates `rfc/`, `adr/`, `ref/` and `term/`. It does not create `spec/`, which is created with the first spec page, or `group/`, which is optional.

## With `root` of `.`

```
<repo>/
├── archdoc.json
├── README.md
├── PROCESS.md
├── INDEX.md              generated
├── GLOSSARY.md           generated
├── LICENSE               optional
├── AGENTS.md             optional
├── agents/               optional
├── .github/workflows/archdoc-lint.yml
├── rfc/
├── adr/
├── spec/
├── ref/
├── term/
└── group/                optional
```

## With `root` of `docs`, inside a code repository

```
<repo>/
├── .github/workflows/archdoc-lint.yml
├── archdoc.json          root: "docs"
├── README.md             the code repository's own
└── docs/
    ├── README.md
    ├── PROCESS.md
    ├── INDEX.md          generated
    ├── GLOSSARY.md       generated
    ├── rfc/
    ├── adr/
    ├── spec/
    ├── ref/
    ├── term/
    └── group/            optional
```

## With `archdoc.json` below the repository root, as scaffolded before ADR-0017

```
<repo>/
├── .github/workflows/archdoc-lint.yml    working-directory: spec
├── README.md             the code repository's own
└── spec/
    ├── archdoc.json      root: "."
    ├── README.md
    ├── PROCESS.md
    ├── INDEX.md          generated
    ├── GLOSSARY.md       generated
    ├── rfc/
    ├── adr/
    ├── spec/
    ├── ref/
    └── term/
```

`init` does not write this shape. It writes `archdoc.json` at the git repository root, with `root` naming the path down to the directory it was run in, so the second arrangement above is what running `init` inside `docs/` produces. A repository scaffolded before that keeps this one, and works unchanged: every command finds the configuration by walking up, and the workflow's `working-directory` is the path from the repository root to the directory holding it.

`root` is relative to `archdoc.json` and defaults to `.`. The document directories, `README.md`, `PROCESS.md`, `INDEX.md`, `GLOSSARY.md`, `LICENSE`, `AGENTS.md` and `agents/` are all resolved under it. `root` names the directory holding `archdoc.json` or one below it; an absolute `root`, or one leading outside that directory, is a configuration error. The check is applied to the spelling and again to the resolved path.

`.github/workflows/archdoc-lint.yml` is written at the root of the git repository, never under `root`. Where there is no git repository it is written in the current directory.

`README.md`, `PROCESS.md`, `INDEX.md`, `AGENTS.md` and the files under `agents/` are not documents and no lint rule examines them.

## Configuration

```json
{
  "name": "TheGamePanel",
  "branch": "main",
  "root": ".",
  "strict": true,
  "ref_stale_days": 180
}
```

- `$schema`: the address of the schema the file is written against, as in `"$schema": "https://archdoc.dev/schema/config/v1.json"`. It is optional. Any string is accepted, and no command reads it. Anything else is a configuration error. `archdoc init` does not write it, and the export's `config` does not carry it.
- `name`: the project name, used in the README and INDEX headings.
- `branch`: the branch frozen documents are compared against. It must be a name `git check-ref-format --branch` accepts.
- `root`: as above.
- `strict`: `true` keeps the transition graph as PROCESS.md gives it; `false` additionally permits `draft → accepted` and `draft → rejected`.
- `ref_stale_days`: refs whose `verified` date is older than this produce a lint warning, except a ref carrying `as_of`. `0` disables the check; a negative value is a configuration error.
- `acknowledged`: an object naming frozen documents, by path within `root` as lint prints it, and for each a list of the rule codes whose warnings on it [Lint](lint.md) leaves out, as in `"acknowledged": {"adr/0003-storage-engine.md": ["L07"]}`. Each list holds at least one code, each once. Anything else, `null` in a list included, is a configuration error. Which paths are documents and which codes are rules is not checked when the file is read; L22 reports both. `archdoc init` does not write it.

A key not spelled exactly as shown is an error, and so is `null` for any key. A missing key takes the default shown, except `name`, which is required, `acknowledged`, which is empty, and `$schema`, which has no default. The file is decoded onto a struct already holding the defaults, and the decoder must reach the end of the file.

The file has a JSON Schema, embedded in the binary and published at `schema/config/v1.json` in the source repository. Its `$id` is `https://archdoc.dev/schema/config/v1.json`. The published copy is generated from the embedded one by `go test ./internal/config -update-schema`, and a test compares them byte for byte.

A file that loads passes the schema, read as the loader reads it. A validator that reads a repeated key, or bytes that are not Unicode text, another way can refuse it. The schema states less than loading checks. It passes a `branch` git refuses, and a `root` that is absolute or leads outside the directory holding `archdoc.json`. It passes a `ref_stale_days` that is a whole number written with a fraction or an exponent, such as `180.0`. It passes one too large for the integer the loader holds.

The schema's number is `1`, held in its `$id` and its path. At each tagged release, pre-releases included, the schema is compared with that of the tagged release before it.

| Rule | Detail |
|---|---|
| Under one number | The later schema accepts every file the earlier one accepts |
| The next number | Where the later schema would refuse a file the earlier one accepts, it takes the next number. The number moves at most once between two tagged releases |
| Published | The schema of each number stays published at `schema/config/v<n>.json` |

The rule is applied when the schema is changed, and no test holds it.

Tests hold the schema to the rest of the binary:

- the schema declares every key in the table of keys and no other, and requires the keys the table requires
- each key has the table's type and default, and each default passes the schema of its key
- each file in a list of accepted files loads and passes the schema, and each file in a list of refused files fails both
- the export schema describes each setting as the config schema does, except that its description of `acknowledged` goes on to say what the export holds
- the reference lists `$schema` first, and takes each key's description from the config schema
- the exported `config` does not carry `$schema`, and the file `init` writes holds none

The files are evaluated against the schema by code in the test, written against the standard library. A keyword that code does not handle, or one it handles written in a form it does not read, fails a test.

## Templates

Embedded under `internal/template`: `rfc.md`, `adr.md`, `ref.md`, `PROCESS.md`, `README.md`, `AGENTS.md`, `archdoc-lint.yml`, `LICENSE.mit`, and the guides under `agents/`. Rendered templates substitute `.ID`, `.Title`, `.Date`, `.Name`, `.Version`, `.Status`, `.Decided`, `.Backfilled`, `.AsOf`, `.Year`, `.WorkingDirectory` and `.Branch` as applicable, through `text/template`. `AGENTS.md`, `PROCESS.md` and everything under `agents/` ship verbatim. Only `agents/` sits outside the parse glob, so a brace there is literal text; every other embedded `.md` file is parsed as a template whether or not it carries substitutions, and one that does not parse fails the build.

Two template functions are registered. `yaml` encodes a value as a YAML scalar, quoting and escaping only where the encoding requires it. `expr` quotes a value as a GitHub Actions expression string literal, writing a single quote twice, and refuses an empty value; the workflow compares the pull request's base branch against `{{ expr .Branch }}`. Front matter uses `title: {{ yaml .Title }}`. The H1 uses `.Title` raw and is read back by splitting on the first `": "`.

Each guide under `agents/` carries `name` and `description` front matter and is a valid skill file as written. The same files are written into a repository by `init --agents`, refreshed by `agents` and `update`, and published by each stable release to `skills/<name>/SKILL.md` in `archdochq/skills`, copied byte for byte by `plugin/build.go`. A test checks each guide's front matter against the Agent Skills rules: only the keys the specification defines, a `name` of 1 to 64 lowercase letters, digits and single inner hyphens that no other guide declares, and a `description` of 1 to 1024 characters that is not whitespace alone. Each guide cites `PROCESS.md` by section name, and a test resolves every citation against the headings present.
