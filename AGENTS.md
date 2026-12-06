# Agent guide for finneycurves

This file is the schema for the repo's documentation wiki, plus the few rules
that apply to the code. Read it before touching `docs/`.

## Layout

The docs follow the "LLM wiki" pattern: raw sources that never change, a wiki
of pages the agent maintains, and this schema.

```text
README.md        Short entry point for humans. Summarizes the wiki.
AGENTS.md        This file.
docs/
  index.md       Catalog of every wiki page, one line each. Read this first.
  log.md         Append-only record of ingests, queries and lint passes.
  raw/           Sources. Read them, never edit them.
    data/        Search output, one prime-order curve per row.
  wiki/          Pages maintained by the agent.
    overview.md
    open-questions.md
    curves/          One page per candidate curve.
    concepts/        One page per idea or technique.
    implementation/  Pages about the Go code.
    verification/    What was checked, by which tool.
    sources/         One summary page per raw source.
```

Four things outside `docs/` also count as ground truth: the Go code, the Lean
projects in `lean/` and `lean-goose/`, and `verify.gp`. A wiki page that disagrees with any of
them is wrong.

## Page conventions

Every wiki page starts with YAML frontmatter:

```yaml
---
title: Short title
type: overview | curve | concept | implementation | verification | source | questions
updated: YYYY-MM-DD
sources: [paths relative to the repo root]
---
```

Pages link to each other with relative markdown links, so they render on
GitHub and in Obsidian alike. Every page has at least one inbound link, and
`docs/index.md` lists all of them. Keep a page to one subject. When a page
grows a second subject, split it and link the halves.

Numbers and hex constants are copied from tool output, never retyped from
memory. Each claim says how it's known: proven in Lean, checked by `k384`,
tested, measured, or argued in prose. If something wasn't run, say so.

Prose is plain and direct. No em dashes. Paragraphs over bullet lists, and
tables for anything with more than two columns of facts.

## Workflows

**Ingest.** A new source (a paper, a review, a fresh scan, a transcript)
lands in `docs/raw/` under a dated name. Read it, then write a summary page
in `docs/wiki/sources/`, update every curve and concept page it touches, flag
any claim it contradicts, update `docs/index.md`, and append an entry to
`docs/log.md`.

**Query.** Read `docs/index.md`, then the pages it points to, then the raw
sources and code where the page isn't enough. If the answer is something a
future reader would want, file it as a wiki page (or a section of one) and log
it.

**Lint.** Check for contradictions between pages, claims that newer sources
or code changes have made stale, pages with no inbound links, concepts that
are mentioned but have no page, and links that don't resolve. Re-run
`go run ./cmd/k384 verify` and `go test ./...`, since a page that quotes
their results is only as current as the last run. Log the pass.

Log entries use this heading so they can be grepped:

```text
## [YYYY-MM-DD] ingest | Title
```

with `ingest`, `query`, `lint` or `change` as the kind.
`grep "^## \[" docs/log.md | tail -5` shows the last five.

## Code rules

Comments are complete sentences ending with a period. Every arithmetic
routine in the root package is tested against `math/big` through
`curvesearch`, and a new routine needs the same before it lands. Constants
come from `go run ./cmd/k384 params`, and `TestConstants` re-derives them.
None of the code is constant time, and no page or comment should suggest
otherwise.

When a change alters a fact the wiki states (a constant, a benchmark, what is
or isn't implemented), update the affected pages and the log in the same
commit.
