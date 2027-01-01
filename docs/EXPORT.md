# Export format

`archdoc export` writes a repository as JSON so that a website, a search index
or anything else can render it without reimplementing the front matter schema,
the identifier rules or the reverse-relationship graph.

```
archdoc export                    everything, one document, stdout
archdoc export --out dist/        a tree of files
archdoc export --no-bodies        metadata and structure, no prose
archdoc export --all-headings     contents keeps the questions, Changelog and rationale
archdoc export --source           adds each document's file as it is on disk
archdoc export --commit <rev>     records the revision this describes
archdoc export --schema           the JSON Schema, no repository needed
```

The schema is the contract. It is embedded in the binary, published at
[`schema/export/v3.json`](../schema/export/v3.json), and printed by `--schema`.
Its `$id` is `https://archdoc.dev/schema/export/v3.json`, the published copy's
path on the project's site. This page is the guided tour; where the two
disagree, the schema is right.

## The envelope

```json
{
  "schema": 3,
  "commit": "49a14a5c2d3f9ac640bf7db8d88208254b9af105",
  "config": {"name": "ArchDoc", "branch": "main", "root": ".",
             "strict": true, "ref_stale_days": 180, "acknowledged": {}},
  "has_glossary": true,
  "documents": [],
  "groups": [],
  "glossary": []
}
```

`config` is every setting `archdoc.json` holds, so you can explain what frozen
means, which transitions exist, when a ref goes stale, and which warnings lint
leaves out, rather than choosing your own answers. A ref carrying `as_of`, a
record of an exchange, never goes stale, whatever its `verified` date. The
location the configuration was read from is not among them: it describes the
machine that ran the command. Nor is `$schema`, which names the schema the file
is written against and changes nothing.

`commit` appears only when `--commit` was given, and is taken as written.
ArchDoc does not ask git, because a revision read from a working tree holding
uncommitted edits would describe something other than the output.

`has_glossary` is true where `term/` exists, and `glossary` is then present,
empty where `term/` holds no terms. `has_glossary` is present even when
`glossary` is not, because `index.json` carries no glossary and a consumer
reading only that still has to know.

## One document

Bodies elided, everything else as it comes out:

```json
{
  "type": "rfc",
  "id": "RFC-0004",
  "number": 4,
  "path": "rfc/0004-database-component-on-postgresql.md",
  "title": "Database component on PostgreSQL",
  "status": "accepted",
  "created": "2026-04-01",
  "decided": "2026-05-02",

  "depends":   ["RFC-0002", "ADR-0001"],
  "updates":   [],
  "obsoletes": ["RFC-0001"],
  "includes":  [],

  "updated_by":     [],
  "obsoleted_by":   [],
  "depended_on_by": ["RFC-0005", "RFC-0007"],
  "included_in":    ["database"],

  "effectively_obsolete": false,
  "implemented": true,
  "stale": false,

  "required_sections": [
    {"title": "Abstract",   "anchor": "abstract"},
    {"title": "Motivation", "anchor": "motivation"}
  ],
  "contents": [
    {"level": 1, "text": "RFC-0004: Database component on PostgreSQL",
     "anchor": "rfc-0004-database-component-on-postgresql", "line": 12, "body": "..."},
    {"level": 2, "text": "Abstract",   "anchor": "abstract",   "line": 14, "body": "..."},
    {"level": 3, "text": "The rule",   "anchor": "the-rule",   "line": 20, "body": "..."},
    {"level": 2, "text": "Motivation", "anchor": "motivation", "line": 25, "body": "..."}
  ],
  "questions": {"open": [], "resolved": []},
  "changelog": [],

  "links": []
}
```

## The fields you could not compute yourself

Everything above the blank line is in the document. Everything below it is
derived by walking the whole repository, and is the reason this command exists.

| Field | Meaning |
| --- | --- |
| `updated_by`, `obsoleted_by`, `depended_on_by` | Identifiers of the documents naming this one. Nothing inside a document records what happened to it later |
| `included_in` | Names of the spec pages listing this document in `includes` |
| `groups` | Slugs of the groups listing this document, in order of slug |
| `effectively_obsolete` | An **accepted** document obsoletes this one. A claim by a draft or rejected document does not count |
| `implemented` | An accepted RFC or ADR that some spec page includes. A `spec/glossary.md` left from before terms were files, which L19 reports, does not count: it names terms rather than describing behaviour |
| `stale` | A spec page including something effectively obsolete |

## Contents

`contents` is the document's design as a flat list of its headings, in the
order they are written: every top-level heading, one held by no blockquote,
list item or footnote definition, outside the question sections, the
Changelog and the rejection rationale, which are published as data of their
own (see Questions, the Changelog and the rejection rationale below). A
heading inside a container is part of the body holding it, and renders there.
Rendering it renders the design:

```js
for (const e of doc.contents) {
  emit(`<h${e.level} id="${e.anchor}">${escape(e.text)}</h${e.level}>`)
  emit(markdown(e.body))
}
```

Four things about it are worth knowing.

**A body runs to the next top-level heading of any level**, not to the next one of equal
or higher level. So no entry holds another entry's prose, and walking the list
reads every line of the document once, apart from the sections left out of it.
With `--all-headings` nothing is left out. The body is the lines as written and is
not trimmed, so `line` plus one is its first line, or for a setext heading,
written over a line of `=` or `-`, the line after that underline.

**`level` is carried rather than implied by position.** Heading levels need not
descend one at a time, and a document going from `#` to `###` has no honest
depth. Use `level` for the tag and the nesting; do not infer either from the
order.

**Set your heading ids from `anchor`.** They are computed the way GitHub does,
and a repeat within a document takes a numbered suffix, so two `## Abstract`
headings become `abstract` and `abstract-1`. If you let your own renderer
generate ids, every link the export resolved to an anchor will miss.

**`body` is absent when bodies were excluded, and empty when one heading
directly follows another.** Those are different things, which is why it is
absent rather than `""` in the first case.

**A section in `required_sections` may be missing from `contents`.** Those are
checked by lint, not guaranteed, and a draft part-way through being written is
the ordinary case. The anchor is given either way so you can render a heading
and say it is not written yet. A rejected document's `Rejection rationale` is
not in `contents` unless `--all-headings` was given: look for it in
`rejection_rationale`, under the same anchor, before saying it is missing.

```js
const byAnchor = new Map(doc.contents.map(e => [e.anchor, e]))
for (const s of doc.rejection_rationale) byAnchor.set(s.anchor, s)
for (const {title, anchor} of doc.required_sections) {
  render(title, byAnchor.get(anchor)?.body ?? null)
}
```

A contents entry is not a section. A section is an H2 and everything under it,
subsections included, which is the unit `required_sections` names and the unit
lint checks. Anything not in `required_sections` is a heading the author added;
the process permits them.

Anything before the first heading belongs to no entry, and appears only in
`source`. In practice that is a blank line.

A document whose body is longer than 131,072 bytes is not read, so its
`contents`, `questions`, `changelog`, `rejection_rationale` and `links` are
empty, and lint reports it as L23. `source`, where asked for, still holds it.

## Questions, the Changelog and the rejection rationale

A document's questions and its Changelog record its process rather than its
design, so they are published as data of their own and left out of `contents`:
the `Open questions`, `Resolved questions` and `Changelog` headings, and every
heading beneath them, with their bodies. Render `contents` and you have the
design; render these where they belong in your interface. `--all-headings`
puts the sections back into `contents` for a consumer rendering the document as
written, and publishes them as data as well.

```json
"questions": {
  "open": [
    {"text": "Does a withdrawn document's question survive?",
     "anchor": "does-a-withdrawn-documents-question-survive", "line": 98, "body": ""}
  ],
  "resolved": [
    {"text": "Should `index.json` carry the questions?",
     "anchor": "should-indexjson-carry-the-questions", "line": 102,
     "body": "\nRaised in review.\n",
     "answer": {"line": 106, "body": "Yes, without the bodies."}}
  ]
},
"changelog": [
  {"line": 141, "date": "2026-09-02", "body": "Moved the question on `index.json` to Resolved\nquestions, with its answer."}
]
```

A question's `body` is its detail as written. Its `answer.body` is the
blockquote without its `>` markers, so it is Markdown you can render as it
stands. An entry's `body` is its text without the marker and date. `date` is
absent from an undated entry, which lint reports on any document still being
edited and which a frozen document may carry. `answer` is absent from a
resolved question that does not end with one. Both arrays hold what was parsed,
whatever lint reports; a line belonging to no question or entry is only in
`source`.

Link to a question by its `anchor`. An answer has no anchor of its own: it is
reached through its question.

A rejected document's `Rejection rationale` records the verdict rather than the
design, and is published the same way, as `rejection_rationale`: every section
of that title on any document, whatever its status or type, in document order,
and empty where there is none. `--all-headings` puts it back into `contents`
too. Like the other two, it holds what was parsed, whatever lint reports.

```json
"rejection_rationale": [
  {"anchor": "rejection-rationale", "line": 41,
   "body": "\nA second index of the same documents would drift from `INDEX.md`.\n"}
]
```

A section's `body` is everything after its heading up to the next heading of
level one or two, subsections included, as written. `reject` appends the
section with a prompt in it, and an unreplaced prompt is published as it
stands.

## Links

Bodies are raw Markdown. ArchDoc has no renderer and is not acquiring one, so
rendering and sanitising are yours. What it does give you is every relative link
already resolved, which is the one job that would otherwise force you to parse
Markdown:

```json
{
  "text": "RFC-0001",
  "type": "inline",
  "destination": "0001-database.md#abstract",
  "path": "rfc/0001-database.md",
  "resolves_to": "RFC-0001",
  "anchor": "abstract",
  "line": 14
}
```

`destination` is as written, inside any `<...>`, with its escapes, entities and
percent-encoding kept, so a consumer can find it in the file and replace it. `anchor` and
`path` are decoded, as a reader follows the link. `path` is resolved against the document's directory
and given relative to the root, and `resolves_to` is the identifier, or a spec
page's name, of whatever is there.
Both are absent for a bare `#anchor`, for a destination carrying a URI scheme
or beginning with `/`, and for one leading outside the root. `resolves_to` is
absent too where `path` holds no document.

`type` is `inline` for `[text](destination)`, `image` for
`![text](destination)`, and `definition` for a link reference definition
`[label]: destination`, whose `text` is the label. Check it before you rewrite:
an image destination becomes an `<img>` source and an inline one becomes an
anchor, and a list of a document's outgoing links should not include its
diagrams.

A reference *use*, `[text][label]`, is not listed. It carries a label rather
than a destination, so rewriting the definition carries every use with it.

`--source` adds the file exactly as it is on disk, front matter included. It is
the only field that reproduces the document, because `contents` discards a
heading's raw spelling and everything before the first heading. It reproduces only
a file that is valid UTF-8: JSON holds nothing else, so any other byte is written as
U+FFFD.

## Groups

A group names documents that belong together, such as the ones concerning one
application in a repository describing several. Groups are published once, in
the envelope's `groups`, and never among the documents. Each document's
`groups` names the ones it belongs to, by slug.

```json
{
  "slug": "storage",
  "title": "Storage",
  "path": "group/storage.md",
  "description": "\nWhere the data lives and how it is reached.\n",
  "documents": ["ADR-0001", "RFC-0001", "RFC-0004", "database"],
  "links": []
}
```

`documents` is the members as the group writes them, whether or not each one
resolves: an identifier names an RFC, ADR or ref, anything else a spec page.
Look a spec page up by its `page`. `description` is the group's body after its
H1, or the whole body where its first heading is not an H1, and is absent
wherever bodies are. `groups` is always present, and empty where a
repository has none, which is most of them.

## The glossary

Terms are emitted only in `glossary`, one object per file under `term/`, never
among the documents.

```json
{"name": "Binding", "anchor": "binding", "path": "term/binding.md",
 "definition": "...", "formerly": ["Registration"], "named_by": "RFC-0004"}
```

## `--out`

```
dist/
├── index.json                    every document, no bodies
├── glossary.json                 the terms, where term/ exists
├── groups.json                   every group, where there are groups
├── rfc/0004-database-....json    one file per document, bodies included
└── spec/database.json
```

`index.json` never carries bodies or source, whatever else was asked, because a
page rendering one RFC should not fetch the whole specification. It keeps the
full outline, so a sidebar or a search index still works from it alone. It
carries the groups too, without their descriptions, so a sidebar can group the
documents it lists. Each
document's file sits at the document's own path with `.md` swapped for `.json`.

Exporting into a directory that already holds an export removes what that
export wrote and this one does not, so a document deleted from the repository
stops being served. The manifest is the `index.json` already there, read before
it is overwritten, which means the command only ever removes files an ArchDoc
export wrote. Point `--out` somewhere unexpected and it removes nothing, because
there is no index there to read, and it says so.

Removals are reported on stderr, so stdout stays the list of files that now
exist. Directories left empty are not removed.

## Stability

`schema` is `3`. Before ArchDoc 1.0 the shape may break: a change that removes
a field, or changes a field's type or meaning, moves `schema` to the next
integer, at most once between two tagged releases. A number a release has
emitted is never given to another shape. From 1.0 the shape only gains
**optional** fields.

Version 3 took the question sections, the Changelog and the rejection
rationale out of `contents` and published them as `questions`, `changelog` and
`rejection_rationale`. An RFC's `required_sections` no longer names the
question sections or the Changelog; a rejected document's still names
`Rejection rationale`.

Version 2 replaced the anchor-keyed `sections` object,
which could not carry the order a document was written in and named level two
headings only, and removed a `body` that was neither the structure nor the file.
It was taken while the export was six days old and nothing consumed it.
[`v1.json`](../schema/export/v1.json) and [`v2.json`](../schema/export/v2.json)
stay published: each describes output that was real, and its URL is the one a
consumer of that shape holds.

Every array is an array and never `null`, so `included_in` on a document nothing
references is `[]`. A date or status that is not valid is omitted rather than
published, and so is an entry of `depends`, `updates`, `obsoletes` or
`includes` that is not an identifier. The output is deterministic and records no generation time,
so it can be cached, diffed and committed.
