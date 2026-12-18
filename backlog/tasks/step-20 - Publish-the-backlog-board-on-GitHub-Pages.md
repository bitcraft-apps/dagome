---
id: STEP-20
title: Publish the backlog board on GitHub Pages
status: To Do
assignee: []
created_date: '2026-12-18T07:02:08Z'
updated_date: '2026-12-18T07:13:44Z'
labels: []
dependencies: []
references:
  - https://github.com/MrLesk/Backlog.md#publish-a-read-only-snapshot
  - .github/workflows/ci.yml
ordinal: 21000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The visual backlog board is only visible on a machine that runs backlog browser, so progress cannot be checked from a phone or shared as a link. Backlog.md can already write the board as a read-only static site with backlog browser export, so no custom page or server is needed; GitHub Pages can host it from GitHub Actions.

Decisions:
- The board shows main only. Work on open branches does not show, so In Progress stays mostly empty; the open pull requests cover that.
- The board lives at https://bitcraft-apps.github.io/dagome/backlog/. A repo has one Pages site, and the main address stays free for a later web build of the game. Until then /dagome/ is a 404.
- The step closes on checks that can run before the merge, because the site deploys only from main.

Outside the commit: before the merge, a repo admin sets the Pages source to GitHub Actions. After the first deploy, open the live board and a task on it once, and note the result on the PR.

The repo is already public, so the published tasks expose nothing new. An editable hosted board is out of scope. This is developer tooling, not a game element, so docs/history.md needs no entry.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Every pull request runs the board export without deploying, and the check turns red if the export fails or writes no backlog/index.html
- [ ] #2 A push to main deploys the export to GitHub Pages under /dagome/backlog/, and a failed export deploys nothing
- [ ] #3 The exported board, served locally under /dagome/backlog/, shows every task in backlog/tasks with its status and opens a task
- [ ] #4 The workflow pins the Backlog.md version
- [ ] #5 The Process section of AGENTS.md links to the published board
<!-- AC:END -->
