---
type: Decision
title: Agent delivery team
description: Four agents (PO, SA, Dev, QA) deliver stories without the owner, up to an open pull request.
tags: [decision, delivery, agents]
status: draft
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-01T11:54:30Z" }
---

# Agent delivery team

**Decided** by the developer on 2027-01-01: the four roles and how they work together, a lead that
relays messages, an open pull request as the finish line, and one story per run by default. The
detailed limits below are proposals.

| Role | Decides | Works with |
|---|---|---|
| PO | What is built, priority, acceptance | SA, Dev |
| SA | Design, edge cases, cause of bugs | PO, Dev, QA |
| Dev | Code and tests within the design | SA, and PO on scope |
| QA | Whether the story passes | SA |

The roles are in `.claude/agents/` and the workflow in `.claude/skills/team/`.

## How it runs

- `/team` finishes one story. `/team 3`, `/team all`, `/team plan` and `/team status` also work.
- With no ready story, the PO and SA plan the next epic of the
  [delivery plan](../product/plan-2027.md) first.
- Before coding, Dev analyses the story with the brainstorming skill and checks open questions with
  the SA or PO, for at most three rounds. Then the SA or PO makes the final call.
- When Dev is done, the SA does one full code review and then checks only the required fixes. No
  pull request is opened for the owner without the SA's approval of the final code.
- A failed test goes from QA to the SA to Dev and back to QA until it passes. After six fix rounds
  the story is marked blocked and reported.
- Progress is saved in [delivery status](../delivery/status.md) and the story files, so a new
  session can continue.
- Agents push story branches and open pull requests. Only the owner merges. The team stops at three
  unmerged pull requests.

## Why a lead instead of a Claude Code agent team

Agent teams let agents message each other directly, but they are experimental, teammates stop when
the session exits, and skills listed in agent files are not loaded. The cost of a lead is that
agents work one at a time, while the delivery plan assumes three in parallel. Measure the real rate
on the first stories before relying on the plan's dates.
