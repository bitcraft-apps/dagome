---
id: STEP-80
title: Make the field rule text match how farmers use fields
status: To Do
assignee: []
created_date: '2026-12-21T12:51:46Z'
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
- [ ] #1 TestFieldRuleMatchesBehavior: the rule says placed fields are worked first and renewal happens only when none is free
- [ ] #2 When a field wears out the notice names the field the farmer moves to or the new tilled field
- [ ] #3 docs/history.md matches the field rule wording
<!-- AC:END -->
