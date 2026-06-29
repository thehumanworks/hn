---
name: hackernews-cli
description: >-
  Index of modular hn CLI agent skills. Load this first, then pull focused skills
  with `hn skills get <name>`. Use whenever exploring Hacker News for a user.
---

# Hacker News CLI — skill index

Modular agent skills for extracting and filtering Hacker News entries. Each skill covers one workflow; combine them for tasks like "top Show HN tools this month matching X".

## Install

```bash
bunx github:thehumanworks/hn --help
```

`bunx` builds and caches the Go CLI on first run, so Go 1.22+ must be on `PATH`.

For local development:

```bash
go build -o hn ./cmd/hn
```

## Global flags

| Flag | Default | Purpose |
|------|---------|---------|
| `--format`, `-f` | `json` | `json` (agents) or `table` (humans) |
| `--limit`, `-n` | `30` | Cap results on feed commands |

## Available skills

List and fetch skills:

```bash
hn skills list
hn skills get hn-show
hn skills get hn-filter --output ~/.cursor/skills/hn-show/SKILL.md
```

| Skill | When to load |
|-------|----------------|
| `hn-feeds` | Pick the right feed (top/new/best/show/ask/jobs) |
| `hn-show` | Extract Show HN launches and products |
| `hn-search` | Go beyond ~7 days using Algolia date search |
| `hn-filter` | Rank, dedupe, and filter JSON results for user intent |
| `hn-discuss` | Deep-dive threads, comments, authors |

## Typical multi-skill pipeline

```
1. hn-feeds   → choose feed(s) or hn-search for wider window
2. hn-show    → pull Show HN entries (or other feed)
3. hn-search  → extend date range + topic queries
4. hn-filter  → apply user criteria (topic, score, comments, recency)
5. hn-discuss → hydrate winners with hn item / --with-kids
```

## Output conventions

- stdout: data (JSON default)
- stderr: errors and hints
- Feed endpoints cap at 500 IDs (top/new/best) or 200 (show/ask/jobs) — use `hn-search` for 30-day windows

## Help

```bash
hn --help
hn skills list
hn show --help
hn search --help
```
