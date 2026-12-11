---
name: go-review
description: How to review Go code and report findings. Every suspected bug is confirmed or refuted by a test before it is reported as fact. Load when reviewing, auditing, or discussing existing Go code.
---

# Reviewing Go code

## Confirm with a test

Every finding or suspicion is confirmed by a test before it is reported as a fact:

- Write the smallest test that would fail if the suspicion is right, in the
  normal test files, and run it with `-race`.
- **Fails:** the finding is confirmed. Report it with the test. Fix the code
  only when asked.
- **Passes:** the suspicion is refuted. Say so. Keep the test only if it pins
  behaviour nothing else covers.
- **Can't be tested** (naming, structure, docs): report it as an opinion, not a
  confirmed bug.

## What to look for

Check in this order; stop and report before moving on if earlier items fail.

1. **Correctness:** unhandled or double-handled errors, nil dereferences,
   off-by-one errors, wrong `errors.Is`/`As` targets, ignored `ctx`
   cancellation.
2. **Concurrency:** data races, goroutines without an owner or stop path, a
   receiver closing a channel, locks held across blocking calls.
3. **Design:** the `go-design` checklist (consumer-owned interfaces, concrete
   returns, no hidden inputs, no factories).
4. **Tests:** each changed behaviour has a test that fails without the change.
5. **Style:** only what `gofmt`, `go vet`, and the linter don't already catch.

Don't report formatting, import order, or anything a tool enforces.

## Reporting

For each finding: the location (`file:line`), what goes wrong and when, the
test that shows it (or "opinion"), and the smallest fix.
