---
name: hn-search
description: >-
  Search Hacker News history by date range and tag using Algolia. Use when feeds
  are too shallow or the user wants "last week/month" or topic queries.
---

# hn-search — historical and topic search

The Firebase API has **no date filter**. Feeds only expose current ranked ID lists (~days). For **30-day** (or custom) windows, use Algolia via `hn search`.

## Basic usage

```bash
# Stories mentioning "postgres" in the last 30 days
hn search postgres --days 30

# Show HN only, last 30 days
hn search --tag show_hn --days 30 --limit 100

# Ask HN questions about Rust, last 14 days
hn search rust --tag ask_hn --days 14 --limit 50

# Minimum upvote threshold
hn search "machine learning" --days 30 --min-points 50
```

## Flags

| Flag | Default | Purpose |
|------|---------|---------|
| `--days`, `-d` | 30 | Lookback window |
| `--tag`, `-t` | (none) | Filter: `story`, `show_hn`, `ask_hn`, `comment`, `poll`, `job` |
| `--limit`, `-n` | 50 | Max hits (max 100) |
| `--page` | 0 | Pagination |
| `--min-points` | 0 | Drop low-scored hits |

## Response shape

```json
{
  "query": "postgres",
  "tag": "show_hn",
  "days": 30,
  "count": 12,
  "stories": [
    {
      "objectID": "48521236",
      "story_id": 48521236,
      "title": "Show HN: ...",
      "url": "https://...",
      "points": 205,
      "num_comments": 83,
      "author": "user",
      "created_at_i": 1781383318
    }
  ]
}
```

## Multi-query strategy

HN search is literal. For broad user requests, run **several queries** and dedupe by `story_id` in **hn-filter**:

```bash
hn search "show hn" --tag show_hn --days 30 --limit 100
hn search "open source" --tag show_hn --days 30 --limit 50
hn search "launch hn" --days 30 --limit 50
hn search "library" --days 30 --limit 50
```

Combine with feed data:

```bash
hn show --ids-only --limit 200
hn search --tag show_hn --days 30 --limit 100
```

## Hydrate search hits

Search returns metadata only. Fetch full items for bodies and comment trees:

```bash
hn item 48521236 48575878 48490024
```

## Tags reference

| Tag | Content |
|-----|---------|
| `story` | All story types |
| `show_hn` | Show HN launches |
| `ask_hn` | Ask HN questions |
| `comment` | Comments (usually skip for discovery) |
| `job` | Job posts |

## When to use vs feeds

| Scenario | Tool |
|----------|------|
| "What's hot right now?" | `hn top`, `hn show` |
| "Last 30 days" | `hn search --days 30` |
| "Show HN this month about X" | `hn search X --tag show_hn --days 30` |
| Incremental sync | `hn updates` + `hn item` |

## Rate and etiquette

Algolia is a public search mirror — no documented hard limit, but batch reasonably. Prefer `--limit` caps and dedupe before hydrating hundreds of items.
