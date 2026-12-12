# Runner tuning hacks: measured, not adopted

Status: rejected 2026-12-12. Re-measure before proposing again.

[lockyer-labs/github-actions-hacks](https://github.com/lockyer-labs/github-actions-hacks)
(commit `d8c6ba0`) bundles five tweaks for GitHub-hosted Linux runners: remount `/`
without `discard`, raise the dirty-page `sysctl` limits, parallel git checkout, a
slimmer `apt-get update`, and Docker restarted with overlay `metacopy` and an
optional RAM disk for its data directory. Its gains come from micro benchmarks
(deleting 100,000 files, writing 3 GB, a 97k-file checkout).

## What we measured

A temporary workflow on a `bench/actions-hacks` branch ran real jobs, same commit and
caches, in three arms: no hacks, the defaults, and the defaults with the Docker RAM
disk. Each job logged its CPU and confirmed the settings took effect (no `discard`,
`vm.dirty_ratio=80`, Docker root `/mnt/docker-ram`).

| Workload (GitHub-hosted `ubuntu-latest`) | Jobs | Defaults vs off | RAM disk vs off |
|---|---|---|---|
| nanostack-framework DB integration (Go `-race`, testcontainers) | 90 | +3% time, p=0.77 | +9% time (slower) |
| design-system `lint typecheck docs-api` (Dagger) | 15 per arm | ±0 | −9.5%, p=0.05 |
| design-system `package` (Dagger) | 15 per arm | ±0 | −12%, p=0.015 |
| design-system `test-components` (Dagger, browser) | 15 per arm | ±0 | +17.5% (slower), p=0.003 |

p is a one-sided permutation test on each job's time over its config's median with no hacks.
The machine a job lands on (EPYC 7763/9V74/9V45, Xeon 8573C/6975P-C) moved times by up
to ±40%, far more than any hack.

## Why not adopted

- The defaults changed nothing measurable: our jobs neither delete many files, nor
  write gigabytes, nor check out large repositories, nor run `apt-get update` on
  hosted runners (frontend-verify already skips it there).
- The RAM disk takes memory from the job. It sped up the two Dagger build checks but
  slowed the browser tests and the Go race suites, and the browser tests are the
  design system's longest job, so wall-clock time would not drop.
- Self-hosted runners are out of scope: the 1340p runner slots share one kernel and a
  host that also runs the dev Swarm ([CI principles](../ci-principles.md)), so a `sysctl`
  change outlives the job and a Docker restart stops other jobs and the Swarm;
  the devbox job VM keeps Docker's data on its persistent cache disk, which a RAM disk
  would bypass.
