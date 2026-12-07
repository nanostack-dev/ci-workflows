# Architecture decisions

The code is the source of truth. Each record here is a dated snapshot of a plan Alexis agreed before the work. It explains why; it stays as written after its change merges. When a record and the code disagree, the code wins.

This directory records consequential decisions for ci-workflows. Existing rationale remains in the linked technical/component guides.

- [0001](0001-lint-migrations-with-squawk-and-custom-checks.md): lint migrations with squawk and a small custom check.

For a new decision, use the next available `NNNN-<decision>.md` number and include status, context, decision, alternatives and consequences. Link the owning implementation and verification. A reversal creates a new record and marks the previous decision superseded. Domain definitions belong in [CONTEXT.md](../../CONTEXT.md).
