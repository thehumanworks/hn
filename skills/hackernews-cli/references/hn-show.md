---
name: hn-show
description: >-
  Extract Show HN entries from Hacker News and narrow them to what the user wants.
  Use when the user asks for tools, apps, libraries, launches, or "Show HN" picks.
---

# hn-show — extract Show HN entries

Show HN is the primary feed for **products, apps, libraries, and demos**. This skill covers pulling those entries and preparing them for topic filtering (see **hn-filter**).

## Step 1 — current Show HN feed

```bash
# Hydrated: title, score, url, author, comment count
hn show --limit 50

# Fast ID list only
hn show --ids-only --limit 200
```

Response shape (hydrated):

```json
{
  "feed": "show",
  "count": 50,
  "stories": [
    { "id": 48521236, "title": "Show HN: ...", "score": 205, "descendants": 83, "url": "...", "by": "..." }
  ]
}
```

## Step 2 — extend the time window

Feeds cap at ~200 Show HN IDs (~days, not weeks). For "this month" or older launches:

```bash
# All Show HN posts matching a query in the last 30 days
hn search --tag show_hn --days 30 --limit 100

# Topic-specific queries (run several, dedupe in hn-filter)
hn search "show hn" --tag show_hn --days 30 --limit 100
hn search "open source" --tag show_hn --days 30 --limit 50
hn search "cli" --tag show_hn --days 30 --limit 50
```

## Step 3 — apply user topic filters

The CLI returns raw entries; **you** (the agent) filter for user intent:

- **Platform**: grep/jq title+url for `mac`, `iOS`, `Swift`, `Linux`, etc.
- **Category**: `library`, `CLI`, `SaaS`, `game`, `API`
- **Quality bar**: min score, min comments (see **hn-filter**)

Example jq filter on hydrated output:

```bash
hn show --limit 100 | jq '[.stories[] | select(.title | test("CLI|terminal"; "i"))]'
```

Example on search output:

```bash
hn search "database" --tag show_hn --days 30 | jq '[.stories[] | select(.num_comments >= 10)]'
```

## Step 4 — hydrate details for finalists

```bash
hn item 48521236
hn item 48521236 --with-kids   # story + top-level comments
hn item 48521236 48575878      # batch fetch
```

Story `text` field contains the Show HN body (HTML) — read it for platform, pricing, and links.

## Step 5 — read discussion quality

High `descendants` (comments) with strong top-level replies signals HN validated the post. Use:

```bash
hn item <id> --with-kids
```

Traverse `kids` recursively for deeper threads (**hn-discuss**).

## Show HN vs Launch HN

Both appear in feeds/search results. Launch HN posts often have `Launch HN:` prefix — include in search queries if user wants startups:

```bash
hn search "launch hn" --days 30 --limit 50
```

## Anti-patterns

- Don't assume `hn show --limit 30` covers a month — it doesn't.
- Don't skip `hn search` when the user specifies a date range.
- Don't present results without filtering — Show HN is broad; apply **hn-filter** for user intent.
```