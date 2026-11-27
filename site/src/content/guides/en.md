---
title: "How to study here"
description: "The Learn → Understand → Practice method used by every topic in this Go journey."
---

# How to study here

This is a notebook, not a course you passively watch. Every topic follows the same
three passes. Doing them in order is the whole point.

## 1. Learn — collect the new ideas

Open the topic guide and read the **Learn** section first. Follow its links to
the official docs. Don't try to memorise yet; just get the vocabulary in your
head. Write down anything that surprises you.

- Read the guide once, top to bottom, without typing.
- Open every linked doc that is new to you.
- Note two or three terms you could not explain yet.

## 2. Understand — make it yours

Now read the **Understand** section with the code open beside it. Trace a single
input all the way to the output. Explain each line out loud as if teaching
someone else. If you cannot explain a line, that line is your next task.

- Trace one concrete example by hand, including the test.
- Change a comment so it explains the code in *your* words.
- Answer the "common confusions" before reading the answers again.

## 3. Practice — build the reflex

Work through the **Practice** exercises in order. Type the code yourself. Let
tests fail and read the output — a failing test is information, not a verdict.
Finish by checking off the **Checkpoint**. If any box is unticked, go back to
that step rather than starting a new topic.

- Do every exercise, even the ones that feel easy.
- Break the code once on purpose and fix it from the test output.
- Run `make test` from the repository root before moving on.

## Using the repository

Each numbered folder is an independent Go module. The root `go.work` ties them
into one workspace, so you can work in one folder or across all of them.

```bash
make help            # see every available command
make run             # run the default topic
make test            # test every topic
make new-topic NAME=concurrency   # scaffold the next topic + its guide
```

When you add a topic, `make new-topic` creates the module, adds it to
`go.work`, and writes guide stubs in both languages. Fill them in and the new
pages appear on the site automatically.

## Writing a guide

Guides live in `site/src/content/topics/<locale>/` as Markdown. Keep the same
shape for every topic so the site stays predictable. The full template and
frontmatter fields are documented in
[site/AUTHORING.md](https://github.com/mahabubone/golang-journey/blob/main/site/AUTHORING.md).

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

## Learn
## Understand
## Practice
## Checkpoint
## Go further
```

## The loop, in one line

**Read → run → change → break → fix → explain.** Repeat until the checkpoint is
all ticks, then take the next topic.

[Browse the topics →](../topics/)
