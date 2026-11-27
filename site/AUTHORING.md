# Writing a topic guide

Every guide is one Markdown file in `src/content/topics/`, named after the Go
module it describes (for example `01-hello-world.md`). The filename becomes the
URL: `/golang-journey/topics/01-hello-world/`.

The shape is the same for every topic — that is what makes the site easy to
follow and easy to finish.

## Frontmatter

| Field         | Type                                      | Required | Purpose |
| ------------- | ----------------------------------------- | -------- | ------- |
| `title`       | string                                    | yes      | Page and card title |
| `description` | string                                    | yes      | One-line summary, also used as meta description |
| `order`       | positive integer                          | yes      | Position in the journey and prev/next links |
| `level`       | `beginner`, `intermediate`, `advanced`    | yes      | Badge on the card |
| `tags`        | string[]                                  | no       | Small keyword chips |
| `module`      | string                                    | yes      | Folder name of the Go module, used for the "View code" link |
| `outcomes`    | string[]                                  | no       | Shown as "What you'll be able to do" |
| `updated`     | date (`YYYY-MM-DD`)                       | no       | Shown in the page header |

Astro validates these fields at build time. A missing or malformed field fails
`npm run check` and the Pages build, so fix it before pushing.

## Sections

Use this structure, in order:

```markdown
---
title: "Topic title"
description: "One sentence about what it is."
order: 2
level: beginner
tags: ["concepts"]
module: "02-topic-name"
outcomes:
  - "I can do this"
---

Short intro: why this topic matters and what the reader will have at the end.

## The big picture

Where this topic sits in the wider journey. Optional, but useful.

## Learn

Ordered list of the new ideas and links to primary sources (go.dev docs first).
The reader should gather vocabulary here, not memorise it.

## Understand

The actual code, walked through line by line or idea by idea. Explain the mental
model, then list common confusions and their answers.

## Practice

Numbered exercises that get progressively harder: run it, change it, add to it,
break it, fix it. Include the exact commands to run.

## Checkpoint

A tick-list of things the reader must be able to do before moving on.

## Go further

Links to deeper reading and the GitHub folder for the code.
```

## Rules of thumb

- Write for someone one step behind you. Define a term the first time it appears.
- Prefer official docs over blog posts for the Learn links.
- Exercises must be doable in the matching module folder without special setup.
- If you introduce a dependency, add it to that module's `go.mod` with `make tidy`.
- Keep `order` unique so prev/next navigation is unambiguous.

## Adding one

```bash
make new-topic NAME=concurrency
```

This creates `02-concurrency/` with `go.mod` and `main.go`, adds it to
`go.work`, and writes `site/src/content/topics/02-concurrency.md` with a stub
frontmatter block. Fill in the sections, then preview locally:

```bash
cd site && npm run dev
```
