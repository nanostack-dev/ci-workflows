# Workflow verification

For docs-only changes, validate affected local links and source references and run `git diff --check`. For YAML/workflow changes, run `actionlint` from this repository and inspect the changed `workflow_call` inputs/outputs and expression contexts.

For behavioral changes, use a caller branch that references the workflow branch or exact commit and exercises the affected case. Verify backend/frontend gating, required permissions, reports and error outcomes in that caller. For change detection include missing/zero base commits and manual dispatch behavior; expected fallback is full verification.

[ci.yml](../../.github/workflows/ci.yml) is the self-test here: it runs the Go tests, `ci-lint` and `actionlint` on this repository, the migration linter's unit tests with the pinned squawk (see [migration lint](../technical/migration-lint.md#tests)), and calls the `migration-lint` and `pr-body-lint` reusable workflows once. No tracked self-test proves the other reusable workflows end to end. Report the concrete caller run and its ref, or state that caller execution was not performed. Keep environment-specific credentials in the caller.
