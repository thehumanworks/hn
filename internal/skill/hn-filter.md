---
name: hn-filter
description: >-
  Rank, dedupe, and filter HN JSON results to match user criteria such as topic,
  upvotes, comment count, and recency. Use after hn-feeds, hn-show, or hn-search.
---

# hn-filter — rank and filter results

Raw `hn` output is unfiltered. After gathering entries from feeds or search, apply user intent here before presenting picks.

## Composite ranking

When the user cares about **upvotes, comments, and recency** (as in "most interesting picks"), rank with a weighted score:

```
rank = points + (num_comments × 1.5) + recency_bonus
```

Recency bonus (optional, cap at ~3):

```
recency_bonus = min(3, 168 / age_hours)   # boost items from last 7 days
```

For hydrated feed stories, use `score` and `descendants` instead of `points` and `num_comments`.

## Dedupe by ID

Multi-query search and multi-feed pulls produce duplicates. Always dedupe on `id` / `story_id`:

```bash
# Example: merge two search outputs (agent-side or jq)
jq -s '[.[].stories[]] | unique_by(.story_id // .id)' top.json search.json
```

Track **exclude lists** when presenting follow-up batches ("20 more" → skip IDs already shown).

## Topic filtering

Filter title, url, and (after hydration) `text` for user keywords:

```bash
# Platform example (agent applies user's topic, not hardcoded)
hn search "show hn" --tag show_hn --days 30 | \
  jq '[.stories[] | select(.title | test("mac|iOS|Swift|macOS"; "i"))]'

# Category example
hn show --limit 100 | \
  jq '[.stories[] | select(.title | test("CLI|terminal|command"; "i"))]'
```

Run **multiple keyword patterns** (synonyms, related terms) and union results.

## Quality gates

Common filters before presenting "picks":

| Gate | Hydrated feed field | Search field |
|------|---------------------|--------------|
| Min upvotes | `score >= N` | `points >= N` or `--min-points` |
| Min discussion | `descendants >= N` | `num_comments >= N` |
| Must be Show HN | title matches `Show HN:` | `--tag show_hn` |
| Exclude jobs | `type != "job"` | tag not `job` |
| Has URL | `url != ""` | `url != ""` |

## Exclude noise

Drop items that match user intent poorly:

- Pure news/opinion (no product/tool/library) when user asked for apps
- Ask HN threads when user asked for Show HN
- Duplicates cross-posted under different IDs (rare; dedupe by normalized URL)

## Exclude list for follow-ups

Maintain a set of presented IDs:

```json
{ "exclude": [48521236, 48584135, 48490024] }
```

Filter: `select(.id as $id | $exclude | index($id) | not)`

## Presenting results

For each pick, include:

1. **Title** + link (HN discussion + external URL)
2. **Score** and **comment count**
3. **Age** (from `time` or `created_at_i`)
4. **Why it ranked** (1 sentence tied to user criteria)
5. **HN discussion link**: `https://news.ycombinator.com/item?id=<id>`

## Full pipeline example

User: *"Top 10 interesting Show HN tools from the last month, good comments matter"*

```bash
# 1. Gather
hn show --limit 100
hn search --tag show_hn --days 30 --limit 100
hn search "open source" --tag show_hn --days 30 --limit 50

# 2. Dedupe + filter (agent/jq): min 20 points, min 10 comments, topic keywords

# 3. Rank by composite score

# 4. Hydrate top 10
hn item <id1> <id2> ...

# 5. Sample comments for top picks
hn item <id1> --with-kids
```

## Output format

Prefer structured JSON internally; present human-readable summaries to the user with links.
