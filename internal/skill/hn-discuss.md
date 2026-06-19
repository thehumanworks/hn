---
name: hn-discuss
description: >-
  Deep-dive HN threads: fetch items, top comments, author history. Use after
  filtering when the user wants discussion quality or full post bodies.
---

# hn-discuss — threads, comments, authors

Use after **hn-filter** selects candidate story IDs.

## Fetch a story or comment

```bash
hn item 8863
```

Returns full item including `kids` (comment IDs in rank order), `text` (HTML body), `url`, `score`, `descendants`.

## Story + top-level replies

```bash
hn item 8863 --with-kids
```

Returns `{ "item": {...}, "kids": [...] }` — one level of replies only.

## Comment trees

The API does not flatten threads. Traverse recursively:

1. `hn item <story_id>` → read `kids`
2. `hn item <kid1> <kid2> ...` → read nested `kids`
3. Repeat until depth sufficient

Batch fetch siblings: `hn item 8952 9224 8917`

## Assess discussion quality

Signals for "good comments":

- High `descendants` relative to `score`
- Top-level comments with substance (hydrate `--with-kids`, read `text`)
- Author replies from the OP (check `by` field)

```bash
hn item 48521236 --with-kids
```

Strip HTML from `text` when summarizing for the user.

## Author research

```bash
hn user dhouston
```

Returns karma, `about`, and `submitted` (all item IDs). Hydrate recent submissions selectively:

```bash
hn item 12345 12346
```

## Live changes

For polling workflows:

```bash
hn updates
hn item <changed-id>
hn user <changed-user>
```

## Other item types

| type | Notes |
|------|-------|
| `story` | May have url, title, kids |
| `comment` | Has parent, text, optional kids |
| `job` | Body in text |
| `poll` / `pollopt` | Use `parts` and poll item IDs |

## Links

Discussion URL pattern: `https://news.ycombinator.com/item?id=<id>`
