---
id: STEP-41
title: Harden the field renewal test and placement
status: To Do
assignee: []
created_date: '2026-12-18T11:56:20Z'
labels: []
dependencies:
  - STEP-34
references:
  - https://github.com/bitcraft-apps/dagome/pull/49
ordinal: 41000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Review leftovers from STEP-34 (PR #49). TestFarmerRenewsField requires at least 10 renewals in 20000 ticks, landing only about 308 ticks before the limit, so a change to harvest or travel timing can fail the test without any behavior regression. The renewal path also discards its field-placement error after the tile was already checked free. Make the renewal test tolerant of timing changes while still proving repeated renewals, and make renewal placement handle its error explicitly instead of dropping it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestFarmerRenewsField: the renewal-count threshold keeps a wider margin below 20000 ticks and still requires repeated renewals and continuous harvests
- [ ] #2 Field renewal placement handles any placement error explicitly instead of discarding it
<!-- AC:END -->
