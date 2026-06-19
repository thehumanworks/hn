---
name: hn-feeds
description: >-
  Choose the correct HN feed command for the user's intent before filtering.
  Use when deciding between top, new, best, show, ask, or jobs.
---

# hn-feeds — pick the right feed

Firebase feeds return **ID lists** (optionally hydrated). Each feed covers a different slice of HN and has different depth limits.

## Feed map

| User intent | Command | API path | Max IDs |
|-------------|---------|----------|---------|
| Front page / trending | `hn top` | `/topstories` | 500 |
| Newest submissions | `hn new` | `/newstories` | 500 |
| Best / high signal | `hn best` | `/beststories` | 500 |
| Product launches | `hn show` | `/showstories` | 200 |
| Questions / advice | `hn ask` | `/askstories` | 200 |
| Jobs / hiring | `hn jobs` | `/jobstories` | 200 |

Aliases exist (`topstories`, `show-hn`, etc.) — see `hn <cmd> --help`.

## Commands

```bash
# Hydrated stories (default): fetches each item, returns summaries
hn top --limit 30
hn show --limit 50

# IDs only (fast, one HTTP call): use before selective hydration
hn show --ids-only --limit 100
hn best --ids-only
```

## Feed window limitation

Feeds reflect **current rankings**, not history. In practice you get roughly the **last several days** of activity, not a full month. For 30-day (or custom) windows, chain with **hn-search**.

## Multi-feed gathering

For broad discovery, pull several feeds and dedupe in **hn-filter**:

```bash
hn top --limit 100 --ids-only   > /tmp/top.json
hn show --limit 100 --ids-only  > /tmp/show.json
hn new --limit 100 --ids-only   > /tmp/new.json
```

Then merge IDs and hydrate only candidates passing filters.

## When feeds are enough

- "What's on HN right now?"
- "Latest Show HN posts"
- Quick snapshot without historical search

## When to escalate to hn-search

- "Last month"
- "Past 30 days"
- Topic not visible on current front page
- Need more than ~200 Show HN entries
