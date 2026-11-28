# Tasks

> How work on the twins is tracked: task cards as Markdown files, moved between folders.

| Folder     | What                                                                     |
| ---------- | ------------------------------------------------------------------------ |
| `ready/`   | Numbered cards, ready to work on, in order                               |
| `done/`    | Finished cards, with their outcome                                       |
| `backlog/` | Unnumbered ideas, not yet specified; the human promotes them to `ready/` |

## Picking up the next task

1. Take the lowest-numbered card in `ready/` whose `Depends on` cards are all in `done/`.
2. Read it, and the docs it links. If it's unclear or no longer makes sense given what's in `done/`, stop and ask before starting.
3. Do the work. Stay inside the card's scope; put anything else you think of in `backlog/` as a new idea.
4. Finish: run `devbox run verify`, add an `## Outcome` section to the card, `git mv` it to `done/`, and commit the work and the card together with the number in the message (e.g. `006: Add the simulated clock`).

## Rules

- Cards are named `NNN-three-word-name.md`. A number is given when a card enters `ready/` and never changes or gets reused.
- Agents may add ideas to `backlog/`, but only the human adds or reorders cards in `ready/`.
- If your work makes a later card wrong or out of date, say so in your Outcome; don't edit other cards.
- Backlog ideas are named `three-word-name.md`, with no number and no fixed format.

## Card template

```markdown
# NNN: Title

Depends on: NNN, NNN (or none)

## Goal

One or two sentences: the outcome, not the steps.

## Context

Why, and links to docs, specs and earlier cards.

## In scope

## Out of scope

## Done when

- [ ] Checkable conditions.
```

The Outcome, added when finishing: what was built, decisions made (and where they're recorded), anything deferred or found to be wrong, and new backlog ideas.
