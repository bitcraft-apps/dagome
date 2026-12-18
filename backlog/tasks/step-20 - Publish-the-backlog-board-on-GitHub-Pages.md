---
id: STEP-20
title: Publish the backlog board on GitHub Pages
status: Done
assignee:
  - '@claude'
created_date: '2026-12-18T07:02:08Z'
updated_date: '2026-12-18T07:27:46Z'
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
- [x] #1 Every pull request runs the board export without deploying, and the check turns red if the export fails or writes no backlog/index.html
- [x] #2 A push to main deploys the export to GitHub Pages under /dagome/backlog/, and a failed export deploys nothing
- [x] #3 The exported board, served locally under /dagome/backlog/, shows every task in backlog/tasks with its status and opens a task
- [x] #4 The workflow pins the Backlog.md version
- [x] #5 The Process section of AGENTS.md links to the published board
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add .github/workflows/pages.yml: on pull_request and push to main, export the board with a pinned backlog.md into _site/backlog and fail if _site/backlog/index.html is missing.
2. On push to main only, upload _site as the Pages artifact and deploy it with actions/deploy-pages; the deploy job needs the build job, so a failed export deploys nothing.
3. Link the board from the Process section of AGENTS.md.
4. Verify locally: export with the pinned version, serve it under /dagome/backlog/, check the board lists every task with its status and opens one.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Added .github/workflows/pages.yml. The export job runs on every pull request and push to main: npx -y backlog.md@1.57.4 browser export _site/backlog, then test -s _site/backlog/index.html. Only on push it uploads _site with actions/upload-pages-artifact; the deploy job runs only on push, needs export, and uses actions/deploy-pages, so a failed export deploys nothing. Pull request runs cancel older ones; main deploys are never cancelled mid-way.

Verified locally: the pinned export writes index.html with relative asset paths; served with python3 -m http.server under /dagome/backlog/, Playwright shows the board with all 21 tasks in To Do and Done columns and no page errors, and clicking STEP-13 opens its dialog with status, description and acceptance criteria. An export into an unwritable path exits 1, and test -s on a missing index.html exits 1. actionlint passes on both workflows.

Not verifiable before the merge: the first real deploy. A repo admin must set the Pages source to GitHub Actions.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Publishes the read-only Backlog.md board of main to GitHub Pages at https://bitcraft-apps.github.io/dagome/backlog/. A new workflow exports the board with pinned backlog.md 1.57.4 on every pull request (red if the export fails or writes no index.html) and deploys it from main only after a successful export. AGENTS.md links the board. Verified locally that the export works under the /dagome/backlog/ subpath, lists every task and opens a task. Follow-up outside the commit: set the Pages source to GitHub Actions, then check the live board after the first deploy.
<!-- SECTION:FINAL_SUMMARY:END -->
