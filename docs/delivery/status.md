---
type: Status Report
title: Delivery status
description: What the agent team is doing now, the story board, and what waits for the owner.
tags: [delivery, status]
status: stable
generated: { by: claude-code/claude-opus-5-6, at: "2027-01-02T12:52:54Z" }
---

# Delivery status

The team lead updates this page at every step. Each story's file has its full checklist, test
results and discussion. See [how the team works](../decisions/0010-agent-delivery-team.md).

## Now

- **Active story:** [S-011](./stories/S-011-parallel-worktrees.md) on branch `story/s-011-parallel-worktrees`
- **Step:** Dev fixes two small bugs of S-011 and adds the memory numbers to the guide.
- **Next:** The SA reviews the changes; QA repeats the checks that need more memory.

## Board

| Story | Epic | State | Depends on | Pull request |
|---|---|---|---|---|
| [S-001: web tests run locally and in CI](./stories/S-001-web-tests-in-ci.md) | E01 | done | - | [pull request 3](https://github.com/buidangkhoa05/dseller/pull/3) |
| [S-002: design tokens and page layout](./stories/S-002-design-tokens-and-layout.md) | E01 | done | S-001 | [pull request 4](https://github.com/buidangkhoa05/dseller/pull/4) |
| [S-003: Vietnamese and English interface](./stories/S-003-vietnamese-and-english.md) | E01 | done | S-002 | [pull request 5](https://github.com/buidangkhoa05/dseller/pull/5) |
| [S-004: one API contract for Go and TypeScript](./stories/S-004-api-contract.md) | E01 | done | - | [pull request 6](https://github.com/buidangkhoa05/dseller/pull/6) |
| [S-005: the web app calls the API](./stories/S-005-web-calls-api.md) | E01 | done | S-003, S-004 | [pull request 7](https://github.com/buidangkhoa05/dseller/pull/7) |
| [S-006: module rules are checked automatically](./stories/S-006-module-import-check.md) | E01 | done | - | [pull request 8](https://github.com/buidangkhoa05/dseller/pull/8) |
| [S-007: migrations at startup and background jobs](./stories/S-007-startup-migrations-and-jobs.md) | E01 | done | - | [pull request 9](https://github.com/buidangkhoa05/dseller/pull/9) |
| [S-008: jobs survive errors and restarts](./stories/S-008-job-retry-and-recovery.md) | E01 | done | S-007 | [pull request 10](https://github.com/buidangkhoa05/dseller/pull/10) |
| [S-009: the backend stores files in object storage](./stories/S-009-object-storage-adapter.md) | E01 | done | - | [pull request 11](https://github.com/buidangkhoa05/dseller/pull/11) |
| [S-010: unsafe or oversized images are refused](./stories/S-010-image-upload-limits.md) | E01 | done | S-009 | [pull request 12](https://github.com/buidangkhoa05/dseller/pull/12) |
| [S-011: two worktrees run side by side](./stories/S-011-parallel-worktrees.md) | E01 | building | S-005, S-009 | |

## Waiting for the owner

- Review and merge [pull request 3](https://github.com/buidangkhoa05/dseller/pull/3) (S-001).
- Review and merge [pull request 4](https://github.com/buidangkhoa05/dseller/pull/4) (S-002) after pull request 3.
- Review and merge [pull request 5](https://github.com/buidangkhoa05/dseller/pull/5) (S-003) after pull request 4.
- Review and merge [pull request 6](https://github.com/buidangkhoa05/dseller/pull/6) (S-004) after pull request 5.
- Review and merge [pull request 7](https://github.com/buidangkhoa05/dseller/pull/7) (S-005) after pull request 6.
- Review and merge [pull request 8](https://github.com/buidangkhoa05/dseller/pull/8) (S-006) after pull request 7.
- Review and merge [pull request 9](https://github.com/buidangkhoa05/dseller/pull/9) (S-007) after pull request 8.
- Review and merge [pull request 10](https://github.com/buidangkhoa05/dseller/pull/10) (S-008) after pull request 9.
- Review and merge [pull request 11](https://github.com/buidangkhoa05/dseller/pull/11) (S-009) after pull request 10.
- Review and merge [pull request 12](https://github.com/buidangkhoa05/dseller/pull/12) (S-010) after pull request 11.
- Before the first pilot shop: listen to the home page with a real screen reader and try Firefox. The agents could test neither.
- Recommended: enable the ruleset for `main` and require the `quality` check. Today GitHub still allows merging
  when it fails.

The plan lists the known
[owner dependencies](../product/plan-2027.md); marketplace templates (D-001) block epic E02.

## Activity

Newest first, one line per step.

- 2027-01-02T12:52:54Z: S-011: QA found no fault in the scripts, but CI failed on one test and two checks need more memory
- 2027-01-02T12:21:37Z: S-011: the SA approved the code without changes; QA tests
- 2027-01-02T12:14:46Z: S-011: Dev built T1 to T6; the SA reviews
- 2027-01-02T11:49:21Z: S-011: the SA confirmed Dev's approach; Dev builds
- 2027-01-02T11:47:12Z: S-011: Dev proposed an approach in five commits
- 2027-01-02T11:42:18Z: S-011: PO, SA and QA agree on the design; Dev analyses
- 2027-01-02T11:40:09Z: S-011: the PO agreed to the changed design
- 2027-01-02T11:39:11Z: S-011: the SA closed QA's four gaps with one rule: a worktree never takes its name from the shell
- 2027-01-02T11:32:27Z: S-011: QA found four gaps in the design and added EC13 to EC25
- 2027-01-02T11:27:33Z: S-011: the SA designed the protection; PO and SA agree
- 2027-01-02T11:21:43Z: S-011: the PO added AC9: commands stop when the set-up was forgotten
- 2027-01-02T11:20:03Z: S-011: the SA wrote the design, tasks and edge cases
- 2027-01-02T11:03:15Z: S-011: branch created; the SA designs
- 2027-01-02T11:02:26Z: S-010 done: QA passed it, the PO accepted it and [pull request 12](https://github.com/buidangkhoa05/dseller/pull/12) is ready for review
- 2027-01-02T10:55:32Z: S-010: QA passed the second round; the memory bug is fixed
- 2027-01-02T10:30:02Z: S-010: the SA approved the memory fix; QA tests again
- 2027-01-02T10:28:43Z: S-010: Dev built the memory limit of the server
- 2027-01-02T10:23:44Z: S-010: the PO agreed to the fix and added AC13, a limit for the server's memory
- 2027-01-02T10:22:07Z: S-010: the SA proved the cause of B1; the server will limit its own memory
- 2027-01-02T10:02:50Z: S-010: QA failed it for one bug: too much memory for different large images
- 2027-01-02T09:38:24Z: S-010: the SA approved the code without changes; QA tests
- 2027-01-02T09:28:37Z: S-010: Dev built T1 to T5; the SA reviews
- 2027-01-02T08:58:13Z: S-010: the SA confirmed Dev's approach; Dev builds
- 2027-01-02T08:55:13Z: S-010: Dev proposed an approach and found one wrong sentence in the edge cases
- 2027-01-02T08:50:38Z: S-010: PO, SA and QA agree on the design; Dev analyses
- 2027-01-02T08:48:53Z: S-010: the PO confirmed the order of the refusal codes
- 2027-01-02T08:48:15Z: S-010: the SA settled QA's four gaps
- 2027-01-02T08:41:03Z: S-010: QA found four gaps in the design and added EC23 to EC40
- 2027-01-02T08:27:21Z: S-010: the PO agreed to the design and added AC12, a time limit for decoding
- 2027-01-02T08:25:41Z: S-010: the SA wrote the design, tasks and edge cases
- 2027-01-02T08:12:37Z: S-010: branch created; the SA designs
- 2027-01-02T08:11:50Z: S-009 done: QA passed it, the PO accepted it and [pull request 11](https://github.com/buidangkhoa05/dseller/pull/11) is ready for review
- 2027-01-02T08:04:49Z: S-009: QA passed all criteria and edge cases, no bugs
- 2027-01-02T07:44:43Z: S-009: the SA approved the code; QA tests
- 2027-01-02T07:43:31Z: S-009: Dev made the three changes; two test runs at once pass
- 2027-01-02T07:37:42Z: S-009: the SA found no bug in the storage code and asks for three small changes, so that two test runs at once work
- 2027-01-02T07:20:59Z: S-009: Dev built T1 to T5; two `pnpm test` runs at once still fail for lack of database connections
- 2027-01-02T06:34:16Z: S-009: the SA confirmed Dev's approach; Dev builds
- 2027-01-02T06:31:49Z: S-009: Dev found one gap in the design (shortened files) and proposed an approach
- 2027-01-02T06:27:51Z: S-009: PO, SA and QA agree on the design; Dev analyses
- 2027-01-02T06:26:02Z: S-009: the PO settled the last gap
- 2027-01-02T06:25:37Z: S-009: the SA settled three of QA's gaps; the PO decides the fourth
- 2027-01-02T06:20:09Z: S-009: QA found four gaps in the design and added EC21 to EC36
- 2027-01-02T06:12:32Z: S-009: the PO agreed to the design and added AC8
- 2027-01-02T06:11:21Z: S-009: the SA wrote the design, tasks and edge cases
- 2027-01-02T04:09:20Z: the owner merged [pull request 2](https://github.com/buidangkhoa05/dseller/pull/2), the plan for E01
- 2027-01-02T05:59:51Z: S-009: branch created; the SA designs
- 2027-01-02T05:59:03Z: S-008 done: QA passed it, the PO accepted it and [pull request 10](https://github.com/buidangkhoa05/dseller/pull/10) is ready for review
- 2027-01-02T05:53:01Z: S-008: QA passed all criteria and edge cases, no bugs
- 2027-01-02T04:47:26Z: S-008: the SA approved the code without changes; QA tests
- 2027-01-02T04:41:18Z: S-008: Dev built T1 to T5; the SA reviews
- 2027-01-02T01:46:12Z: the SA confirmed Dev's approach; Dev building S-008
- 2027-01-02T01:44:47Z: Dev analysed S-008 and asked five small design questions
- 2027-01-02T01:41:51Z: QA agreed to the corrected S-008 design; Dev analysing
- 2027-01-02T01:41:13Z: the SA settled all four gaps in the S-008 design and tried the riskier fixes; QA confirming
- 2027-01-02T01:22:07Z: QA found four gaps in the S-008 design before the build; SA answering
- 2027-01-02T01:12:02Z: the PO confirmed the S-008 design and made six criteria more exact; QA checking the design on paper
- 2027-01-02T01:10:35Z: the SA designed S-008 and tried it with real crashes in a prototype; PO confirming
- 2027-01-02T00:52:47Z: S-008 started, stacked on pull request 9; SA designing
- 2027-01-02T00:52:00Z: S-007 done: QA passed it, the PO accepted it and [pull request 9](https://github.com/buidangkhoa05/dseller/pull/9) is ready for review
- 2027-01-02T00:50:29Z: QA passed S-007 after one fix round; CI passed on the fix
- 2027-01-02T00:40:06Z: the SA approved the fix for B1; QA retesting
- 2027-01-02T00:39:07Z: Dev fixed B1; SA checking
- 2027-01-02T00:36:50Z: the SA found the cause of B1: the design relied on a Docker default that is shorter on this computer; Dev fixing
- 2027-01-02T00:32:16Z: QA failed S-007 on AC9: Docker on this computer stops the local server after 1 second, so a running job is cut off (B1); CI passed on the draft [pull request 9](https://github.com/buidangkhoa05/dseller/pull/9)
- 2027-01-02T00:06:56Z: the SA approved S-007; QA testing started
- 2027-01-02T00:03:01Z: Dev corrected the unreliable test and three similar ones in S-007; SA checking
- 2027-01-01T23:53:31Z: the SA approved the S-007 application code; one more unreliable test needs a correction
- 2027-01-01T23:49:01Z: Dev made the three changes for S-007; SA checking them
- 2027-01-01T23:30:09Z: the SA reviewed S-007 and asked for three changes: no job may start after the stop, and two unreliable tests
- 2027-01-01T23:14:52Z: Dev finished S-007; SA review started
- 2027-01-01T22:39:16Z: the SA confirmed Dev's approach; Dev building S-007
- 2027-01-01T22:37:44Z: Dev analysed S-007, tried the risky parts and asked six design questions
- 2027-01-01T22:33:44Z: QA agreed to the corrected S-007 design; Dev analysing
- 2027-01-01T22:33:23Z: the SA settled all five gaps in the S-007 design; QA confirming
- 2027-01-01T22:29:27Z: QA found five gaps in the S-007 design before the build; SA answering
- 2027-01-01T22:20:02Z: the SA settled the PO's points on S-007; QA checking the design on paper
- 2027-01-01T22:18:05Z: the PO confirmed the S-007 design and asked that no job data can reach the log through a crash report
- 2027-01-01T22:16:35Z: the SA designed S-007 after trying it in a prototype; PO confirming
- 2027-01-01T22:03:41Z: S-007 started, stacked on pull request 8; SA designing
- 2027-01-01T22:02:56Z: S-006 done: QA passed it, the PO accepted it and [pull request 8](https://github.com/buidangkhoa05/dseller/pull/8) is ready for review
- 2027-01-01T22:02:08Z: QA passed S-006 with no bugs; CI passed on the draft [pull request 8](https://github.com/buidangkhoa05/dseller/pull/8)
- 2027-01-01T21:52:56Z: the SA approved S-006; QA testing started
- 2027-01-01T21:51:36Z: Dev split the file in S-006; SA checking it
- 2027-01-01T21:50:13Z: the SA reviewed S-006 and asked to split one long file; no change in behaviour
- 2027-01-01T21:47:33Z: Dev finished S-006; SA review started
- 2027-01-01T21:43:38Z: the SA closed the gaps Dev found; Dev building S-006
- 2027-01-01T21:42:23Z: Dev found a way around the S-006 rules before the build; SA answering
- 2027-01-01T21:40:48Z: the PO confirmed the S-006 design and widened AC1: only modules and `cmd/server` may import a module; Dev analysing
- 2027-01-01T21:39:58Z: the SA designed S-006 as one small Go test without a new tool; PO confirming
- 2027-01-01T21:33:41Z: S-006 started, stacked on pull request 7; SA designing
- 2027-01-01T21:32:56Z: S-005 done: QA passed it, the PO accepted it and [pull request 7](https://github.com/buidangkhoa05/dseller/pull/7) is ready for review
- 2027-01-01T21:31:23Z: QA passed S-005 with no bugs; CI passed on the draft [pull request 7](https://github.com/buidangkhoa05/dseller/pull/7)
- 2027-01-01T21:08:24Z: the SA approved S-005; QA testing started
- 2027-01-01T21:07:09Z: Dev made the change for S-005; SA checking it
- 2027-01-01T21:05:57Z: the SA reviewed S-005 and asked for one small simplification
- 2027-01-01T20:57:17Z: Dev finished S-005; SA review started
- 2027-01-01T20:26:47Z: the SA confirmed Dev's approach; Dev building S-005
- 2027-01-01T20:25:30Z: Dev analysed S-005 and asked four design questions
- 2027-01-01T20:21:12Z: QA agreed to the corrected S-005 design; Dev analysing
- 2027-01-01T20:20:37Z: the SA settled all six gaps in the S-005 design; QA confirming
- 2027-01-01T20:16:20Z: QA tried the S-005 design in a prototype and found six gaps before the build; SA answering
- 2027-01-01T20:07:54Z: the PO confirmed the S-005 design and improved two texts; QA checking the design on paper
- 2027-01-01T20:06:30Z: the SA designed S-005; PO confirming
- 2027-01-01T19:56:07Z: S-005 started, stacked on pull request 6; SA designing
- 2027-01-01T19:55:03Z: S-004 done: QA passed it, the PO accepted it and [pull request 6](https://github.com/buidangkhoa05/dseller/pull/6) is ready for review
- 2027-01-01T19:53:49Z: the PO confirmed the corrected edge case and accepted S-004
- 2027-01-01T19:53:03Z: the SA corrected an edge case that promised too much (B1, no code change); PO deciding
- 2027-01-01T19:51:49Z: QA: all seven criteria of S-004 pass, one minor bug in an edge case (B1); CI passed on the draft [pull request 6](https://github.com/buidangkhoa05/dseller/pull/6)
- 2027-01-01T19:36:54Z: the SA approved S-004; QA testing started
- 2027-01-01T19:35:29Z: Dev replaced the vulnerable packages; SA checking the fix
- 2027-01-01T19:33:59Z: the SA reviewed S-004 and asked for one change: repaired versions of three vulnerable packages
- 2027-01-01T19:27:33Z: Dev finished S-004; SA review started
- 2027-01-01T19:16:53Z: the SA confirmed Dev's approach; Dev building S-004
- 2027-01-01T19:16:30Z: Dev analysed S-004 and asked one design question
- 2027-01-01T19:12:02Z: the SA corrected the S-004 design and briefed Dev; Dev analysing
- 2027-01-01T19:03:38Z: the owner asked the team to keep building stories (`/team all`), also above the limit of three unmerged story pull requests
- 2027-01-01T19:03:04Z: the owner asked the team to continue, so S-004 started above the limit, stacked on pull request 5; SA briefing Dev
- 2027-01-01T16:20:32Z: S-003 done: PO accepted it and [pull request 5](https://github.com/buidangkhoa05/dseller/pull/5) is ready for review; run paused at three unmerged story pull requests
- 2027-01-01T16:19:07Z: the PO accepted B4 as an exception, and S-003 if QA confirms EC25
- 2027-01-01T16:17:39Z: the SA recommends accepting B4; PO deciding
- 2027-01-01T16:16:22Z: QA passed S-003, with one minor bug open (B4); CI passed on the fix
- 2027-01-01T16:12:36Z: the SA approved the S-003 fixes; QA retesting
- 2027-01-01T16:09:57Z: Dev fixed the text check and the language request; SA reviewing
- 2027-01-01T16:01:43Z: the PO confirmed the fix; Dev building it
- 2027-01-01T16:00:58Z: the SA wrote the fix brief for S-003
- 2027-01-01T15:55:17Z: QA failed S-003 on AC7: the text check misses text inside templates (fix round 1); CI passed
- 2027-01-01T15:45:31Z: the SA approved S-003; QA testing started
- 2027-01-01T15:42:17Z: Dev made the two required changes; SA checking them
- 2027-01-01T15:40:44Z: the SA reviewed S-003 and asked for two small changes in the text check
- 2027-01-01T15:36:50Z: Dev finished S-003; SA review started
- 2027-01-01T15:17:24Z: the SA confirmed Dev's approach; Dev building S-003
- 2027-01-01T15:16:07Z: Dev analysed S-003 and asked four small questions
- 2027-01-01T15:10:10Z: the S-003 design is final; Dev analysing
- 2027-01-01T15:08:26Z: the PO accepted the revised S-003 design, with one addition
- 2027-01-01T15:06:50Z: the SA revised the S-003 design with a simpler text check; PO deciding
- 2027-01-01T14:58:13Z: QA checked the S-003 design on paper and found gaps before the build
- 2027-01-01T14:51:54Z: the PO confirmed S-003 except for two points; QA checking the design
- 2027-01-01T14:49:47Z: the SA designed S-003; PO confirming
- 2027-01-01T14:33:04Z: S-003 started, stacked on pull request 4; SA designing
- 2027-01-01T14:32:04Z: S-002 done: PO accepted it and [pull request 4](https://github.com/buidangkhoa05/dseller/pull/4) is ready for review
- 2027-01-01T14:30:38Z: QA passed S-002 after two fix rounds
- 2027-01-01T14:28:07Z: the SA approved the redesigned colour check; QA retesting
- 2027-01-01T14:26:24Z: Dev built the redesigned colour check; SA reviewing
- 2027-01-01T14:23:21Z: the redesign is final; Dev building it
- 2027-01-01T14:20:52Z: QA found one gap in the redesigned colour check before it was built
- 2027-01-01T14:18:33Z: the PO accepted the limits of the redesigned colour check
- 2027-01-01T14:17:42Z: the SA redesigned the colour check instead of adding another pattern
- 2027-01-01T14:14:14Z: QA retest: two bugs fixed, one new major bug in the colour check (fix round 2); CI passed
- 2027-01-01T14:11:06Z: the SA approved the colour check fix; QA retesting
- 2027-01-01T14:09:30Z: Dev fixed the colour check; SA reviewing the fix
- 2027-01-01T14:07:15Z: the fix brief is complete; Dev fixing the colour check
- 2027-01-01T14:04:33Z: the PO wants the colour check to cover multi-line CSS values too
- 2027-01-01T14:03:49Z: the SA wrote the fix brief for the colour check
- 2027-01-01T14:00:32Z: QA failed S-002 on AC2: the colour check misses some hex colours (fix round 1)
- 2027-01-01T13:51:55Z: the SA approved S-002 with no required changes; QA testing started
- 2027-01-01T13:47:17Z: Dev finished S-002; SA review started
- 2027-01-01T13:32:58Z: the PO confirmed the page text; Dev building S-002
- 2027-01-01T13:32:23Z: the SA answered Dev's questions and confirmed the approach
- 2027-01-01T13:30:59Z: Dev analysed S-002 with a prototype and asked five design questions
- 2027-01-01T13:25:30Z: the PO confirmed the S-002 design; Dev analysing
- 2027-01-01T13:24:51Z: the SA designed S-002; PO confirming
- 2027-01-01T13:16:53Z: S-002 started, stacked on pull request 3; SA designing
- 2027-01-01T13:15:56Z: S-001 done: PO accepted it and [pull request 3](https://github.com/buidangkhoa05/dseller/pull/3) is ready for review
- 2027-01-01T13:14:41Z: QA passed S-001 with no bugs
- 2027-01-01T13:12:48Z: the SA judged the CI evidence for S-001 sufficient
- 2027-01-01T13:10:24Z: QA found no bugs in S-001; CI passed on the draft pull request
- 2027-01-01T13:02:59Z: the SA approved S-001 with no required changes; QA testing started
- 2027-01-01T12:59:12Z: Dev finished S-001; SA review started
- 2027-01-01T12:50:37Z: the SA confirmed Dev's approach; Dev building S-001
- 2027-01-01T12:48:54Z: Dev analysed S-001 and asked the SA four design questions
- 2027-01-01T12:40:00Z: the owner asked the team to continue with the next stories after S-001 (`/team all`)
- 2027-01-01T12:39:55Z: SA briefed Dev on S-001
- 2027-01-01T12:37:34Z: S-001 started, stacked on the E01 planning pull request
- 2027-01-01T12:32:03Z: opened [pull request 2](https://github.com/buidangkhoa05/dseller/pull/2) with the E01 plan
- 2027-01-01T12:30:48Z: PO and SA agreed on 11 stories for E01; S-001 and S-004 are ready
- 2027-01-01T12:28:51Z: PO accepted all requested changes; SA confirming
- 2027-01-01T12:27:04Z: SA reviewed all 11 stories and designed S-001 and S-004; PO answering
- 2027-01-01T12:09:06Z: PO drafted S-001 to S-011; SA review started
- 2027-01-01T12:04:41Z: planning of E01 started; PO drafting stories
- 2027-01-01T11:32:58Z: team set up; no work started
