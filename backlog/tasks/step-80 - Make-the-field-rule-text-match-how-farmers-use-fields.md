---
id: STEP-80
title: Make the field rule text match how farmers use fields
status: Done
assignee:
  - '@pi'
created_date: '2026-12-21T12:51:46Z'
updated_date: '2026-12-21T13:24:35Z'
labels: []
dependencies: []
ordinal: 75000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The field rule says each farmer works one placed field and worn-out fields renew automatically, but a farmer works any free placed field before renewing on grass, and when a field wears out the notice does not say which field the farmer moves to. The rule should say placed fields are worked first and a worn-out field renews only when no placed field is free, and the renewal notice should name the next field. Visible in the help, selected-house rule, notices and textplay.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestFieldRuleMatchesBehavior: the rule says placed fields are worked first and renewal happens only when none is free
- [x] #2 When a field wears out the notice names the field the farmer moves to or the new tilled field
- [x] #3 docs/history.md matches the field rule wording
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Change sim.FieldRule to say free placed fields are worked first and a worn-out field renews only when no placed field is free, with TestFieldRuleMatchesBehavior.
2. Name the next placed field in the wear-out notice when the farmer moves to one, and keep naming the new tilled field.
3. Update docs/history.md to match the rule and notice wording.
4. Run go vet, go test, balance comparison, and take a window picture.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Changed sim.FieldRule wording, added the next field name to the wear-out notice, updated docs/history.md, and added TestFieldRuleMatchesBehavior and TestWornFieldNoticeNamesNextField. Verified with go vet ./..., go test ./..., identical go run ./balance output against HEAD, and a window picture showing the move notice and farmer rule.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The field rule now says each farmer works any free placed field first and a worn-out field renews only when no placed field is free. A wear-out notice names the field the farmer moves to or the new tilled field. Updated docs/history.md, help/panel text via sim.FieldRule, and tests. go vet ./..., go test ./..., and the balance comparison passed; window picture verified.
<!-- SECTION:FINAL_SUMMARY:END -->
