# CI workflow agent guide

This repository owns reusable, public-safe GitHub Actions verification/build workflows and dispatch handoffs. Clone it independently; its local documentation supplies the required guidance.

Read [CONTEXT.md](CONTEXT.md) and [docs/README.md](docs/README.md). Before changing workflow contracts, read [architecture](docs/technical/architecture.md); for validation use [testing](docs/development/testing.md). Before publishing a workflow revision or repairing a consumer, read [deployment](docs/runbooks/deployment.md) and [rollback](docs/runbooks/rollback.md).

- Keep deploy execution, preview resources and environment-specific secret orchestration in the caller/control-plane repository. This repository accepts explicit inputs and secrets.
- Preserve reusable input/output contracts and public-safe defaults. A caller can be independently cloned; workflow reuse is a declared GitHub dependency, not a sibling filesystem requirement.
- Treat change-detection outputs as verification and deploy gates: a push diffs from the last green commit (`last-success-sha.yml` into detect-changes' `base_sha`), and an unresolved comparison verifies every surface ([postmortem](docs/postmortems/2026-11-25-per-push-diff-stranded-backend.md)).
- Keep the echopoint gate's TRANSPORT-LEAK report on every `always` node that can own a resource (requests and function calls such as `Delete throwaway organization`; waits own nothing), and test a filter edit on a real flow export before merging, because the gates call `@main` ([postmortem](docs/postmortems/2026-11-30-gate-leak-report-missed-function-cleanups.md)).
- Self-hosted runner diagnosis starts at [runner flakes](docs/self-hosted-runner-flakes.md).
- Read the caller's exact workflow/ref when assessing behavior; changes used at `@main` can affect consumers immediately.

Fetch and edit in an isolated worktree, retain primary checkout changes, and use Conventional Commits with focused PRs. Update the owning contract/development guide in the same PR after a behavior change or verified finding. The code is the source of truth. An [ADR](docs/adr/README.md) is a dated snapshot of a plan Alexis agreed before the work, with a diagram first that reads in 10 seconds; leave it as written after the merge.
