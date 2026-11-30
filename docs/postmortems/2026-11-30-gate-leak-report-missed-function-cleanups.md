# Green echopoint gate left a dev org behind: its leak report skipped function cleanups

## TL;DR

- **What happened:** On 2026-11-29 a green echopoint gate left a throwaway Anchor org on the dev product. The gate printed no leak.
- **Impact:** 1 dev org stayed live for 4 h 49 min. Prod had 0 errors. Customers saw 0 errors.
- **Cause:** A request timeout stopped the `cleanup-org` function call of one gate flow. The gate leak filter selected only `request` nodes, and cleanups are function nodes since 2026-11-21.
- **Fix:** The routine deleted the org at 00:33Z on 2026-11-30. ci-workflows#64 makes the gate report every `always` node except waits.
- **Still open:** A4: infra will find why the runner path to the Cloudflare edge stalls (human, due 2026-11-27, overdue, row 70 A5).

```mermaid
flowchart LR
  E0["Change: ci-workflows#42: gate TRANSPORT-LEAK for always request nodes<br/><small>~00:45</small>"]
  E1["Trigger: eff9d23c cleanup-org times out before Anchor<br/><small>~19:44 · T+0s</small>"]
  E2["Detected: runsuites.sh prints GATE-LEAK for cleanup-org<br/><small>~00:28 · T+4h 43m</small>"]
  E3["Mitigated: Temp flow deletes the org (DELETE 204)<br/><small>00:33:03 · T+4h 48m</small>"]
  E4["Resolved: GET on the org answers 404<br/><small>00:33:04 · T+4h 48m</small>"]
  E0 --> E1
  E1 --> E2
  E2 --> E3
  E3 --> E4
  O0["OPEN: A4 Find why the gate runner path to the Cloudfla... (infra maintainers (human))"]
  E4 -.-> O0
  class E1 problem
  class E4 root
  class O0 open
  classDef problem fill:#fdecea,stroke:#c2362f,stroke-width:2px,color:#4a1210
  classDef root fill:#e7f5ec,stroke:#1f7a45,stroke-width:2px,color:#0f3a20,font-weight:bold
  classDef open fill:#fff4d9,stroke:#9a6200,stroke-dasharray:5 4,color:#3f2a00
```

| | |
|---|---|
| **Date** | 2026-11-29 |
| **Severity** | SEV4 |
| **Status** | Draft |
| **Service** | ci-workflows echopoint-test (post-deploy gate) |
| **Authors** | Nanostack routine (echopoint-investigation) |
| **Duration** | 4h 48m (trigger to resolution) |
| **Time to detect** | ~4h 43m |
| **Time to mitigate** | 4h 48m |

> Blameless: this document names systems, processes and missing guards, not people.

## Summary

On 2026-11-29 the echopoint post-deploy gate of echopoint#1038 (infra run 46302362314) lost three flows to request timeouts from its runner to `apidev.tryanchor.dev`. It reran them green and promoted, as designed. One lost request was the `cleanup-org` function call of `License gauges under concurrent creates`, so a throwaway Anchor org stayed live on the shared dev product for 4 h 49 min. The gate printed TRANSPORT-LEAK only for `always` nodes of type `request`; since 2026-11-21 the throwaway-org cleanups are function (`module`) nodes, so the gate reported nothing. The routine's `run_suites.sh`, whose filter selects every `always` node except waits, printed GATE-LEAK at the next run, and the org was deleted at 00:33Z. The gate now selects every `always` node except waits, and the routine checks the gate's filter each run.

## Impact

Dev only. One throwaway Anchor org (`org_3MnLUzwT…`) stayed live on the shared Nanostack dev product, and Echopoint's hourly license sync kept posting usage for it. Its product key was already deleted. Prod and customers saw nothing. A second leaked org from 2026-11-20 (`epcur-collections-…`) was found by the same check and deleted too.

- **4 h 49 min** leaked org live, unreported by the gate
- **1** leaked dev org from this gate
- **0** prod or customer errors

## Trigger

The `cleanup-org` function call of flow `eff9d23c` timed out (`Request to apidev.tryanchor.dev timed out: context deadline exceeded`) before its DELETE reached Anchor, during a request stall between the gate runner and the dev edge.

## Detection

The routine's `run_suites.sh` reads every gate attempt of the last 6 h and printed `GATE-LEAK run 46302362314 attempt 1: eff9d23c… cleanup-org failed` at the 00:08Z run. The gate itself printed TRANSPORT-LEAK only for three skipped request cleanups of `ce39b646`, which owned nothing. Detection waited for the next routine run (up to 6 h).

## Resolution

A temporary flow deleted the org (GET 200, DELETE 204, GET 404) at 00:33:03Z. ci-workflows#64 changes the gate filter to every `always` node except `webhook_wait` and `email_wait`, the same rule `run_suites.sh` uses. `run_suites.sh` now prints GATE-LEAK-FILTER-DRIFT when the gate's filter misses a function cleanup in a fixture.

## Timeline (UTC)

| Time | | Event |
|---|---|---|
| ~00:45 | T−23d 18h | **ci-workflows#42: gate TRANSPORT-LEAK for always request nodes** At that time every throwaway-org cleanup was a `request` node. ([link](https://github.com/nanostack-dev/ci-workflows/pull/42)) |
| ~06:14 | T−8d 13h | **Throwaway-org cleanups move into function calls** Function `Delete throwaway organization` (`e3a0993a`); callers run it as a `module` node named `cleanup-org`. |
| 19:42:09 | T−2m 21s | **Deploy Router 46302362314 starts (echopoint#1038)** ([link](https://github.com/nanostack-dev/infra/actions/runs/46302362314)) |
| 19:44:29 | T−1s | **`1342edd0` cleanup DELETE lands 204, response lost** Anchor logged `DELETE …/organizations/org_3MnLVCJ… -> 204`; the flow saw a timeout. No leak. |
| ~19:44 | T+0s | **`eff9d23c` cleanup-org times out before Anchor** No DELETE for `org_3MnLUzwT…` in Anchor logs until 00:33Z. |
| 19:48:32 | T+4m 02s | **Gate prints TRANSPORT-LEAK for ce39b646 only** Three skipped request cleanups whose creates never ran. The failed `cleanup-org` module nodes are not listed. ([link](https://github.com/nanostack-dev/infra/actions/runs/46302362314)) |
| 19:49:27 | T+4m 57s | **Reruns green; gate passes and promotes prod** |
| 23:40:40 | T+3h 56m | **License sync still posts usage for the leaked org** |
| ~00:28 | T+4h 43m | **run_suites.sh prints GATE-LEAK for cleanup-org** |
| 00:33:03 | T+4h 48m | **Temp flow deletes the org (DELETE 204)** |
| 00:33:04 | T+4h 48m | **GET on the org answers 404** |
| 00:36:47 | T+4h 52m | **Older leak `epcur-collections` (2026-11-20) deleted** |
| 00:41:55 | T+4h 57m | **ci-workflows#64 merged: filter selects all but waits** ([link](https://github.com/nanostack-dev/ci-workflows/pull/64)) |

## Root cause analysis: the five whys

Start at the impact and ask why until the answer is something the team can change. Solid edges ask why it happened; dashed edges ask why the impact was as large as it was.

```mermaid
flowchart TD
  P["A throwaway Anchor org stayed live on the shared dev product for 4 h 49 min after a green gate that reported no leak"]
  W1["The `cleanup-org` call of `eff9d23c` timed out before its DELETE reached Anchor"]
  W2["Requests from the gate runner to the dev Anchor edge stalled for about a minute; 3 flows failed, Anchor itself logged no error"]
  W3["The runner path to the Cloudflare edge stalls or resets now and then, and a stalled DELETE without a response is not replayed"]
  R2["R2 · The cause of the runner-to-edge stalls is unknown and owned by infra (row 70 A5); the gate can only rerun and report"]
  W4["The gate did not report the failed cleanup, so the org stayed until the routine's next run"]
  W5["The gate leak filter selects `always` nodes with `.type == #quot;request#quot;`; `cleanup-org` is a `module` node"]
  W6["The filter was written on 2026-11-06 when every cleanup was a request; on 2026-11-21 the cleanups moved into function calls"]
  W7["Nothing checks that the gate's leak filter covers every node type that can own a resource; the drift check covers only the transport regex"]
  R1["R1 · The gate leak report used an allow-list of node types with no test, so a new resource-owning node type fell out of it silently"]
  W8["An older leaked org from 2026-11-20 (`epcur-collections-…`) sat 10 days unnoticed"]
  P -->|why?| W1
  W1 -->|why?| W2
  W2 -->|why?| W3
  W3 -->|why?| R2
  P -.->|why so bad?| W4
  W4 -->|why?| W5
  W5 -->|why?| W6
  W6 -->|why?| W7
  W7 -->|why?| R1
  P -.->|why so bad?| W8
  class P problem
  class R2,R1 root
  class W8 open
  classDef problem fill:#fdecea,stroke:#c2362f,stroke-width:2px,color:#4a1210
  classDef root fill:#e7f5ec,stroke:#1f7a45,stroke-width:2px,color:#0f3a20,font-weight:bold
  classDef open fill:#fff4d9,stroke:#9a6200,stroke-dasharray:5 4,color:#3f2a00
```

- **Problem:** A throwaway Anchor org stayed live on the shared dev product for 4 h 49 min after a green gate that reported no leak
  - **Why?** The `cleanup-org` call of `eff9d23c` timed out before its DELETE reached Anchor _Evidence: Gate log 19:48:30Z `Node Delete throwaway organization (cleanup-org) failed: Request to apidev.tryanchor.dev timed out`; no Anchor DELETE line for the org before 00:33Z_
    - **Why?** Requests from the gate runner to the dev Anchor edge stalled for about a minute; 3 flows failed, Anchor itself logged no error _Evidence: Anchor dev logged normal traffic 19:44-19:52Z; one DELETE landed 204 with its response lost_
      - **Why?** The runner path to the Cloudflare edge stalls or resets now and then, and a stalled DELETE without a response is not replayed _Evidence: Ledger row 70 (gate transport resets): recurrences logged since 2026-11-05_
        - **Why?** The cause of the runner-to-edge stalls is unknown and owned by infra (row 70 A5); the gate can only rerun and report → **Root cause R2** (fixed by A4)
  - **Why so bad?** The gate did not report the failed cleanup, so the org stayed until the routine's next run _Evidence: Gate TRANSPORT-LEAK lines name only `ce39b646` request nodes; `run_suites.sh` GATE-LEAK names `eff9d23c` and `1342edd0` cleanup-org_
    - **Why?** The gate leak filter selects `always` nodes with `.type == "request"`; `cleanup-org` is a `module` node _Evidence: ci-workflows `echopoint-test.yml` line 216 before #64; flow exports of eff9d23c, 1342edd0, ce39b646 show `cleanup-org module always`_
      - **Why?** The filter was written on 2026-11-06 when every cleanup was a request; on 2026-11-21 the cleanups moved into function calls
        - **Why?** Nothing checks that the gate's leak filter covers every node type that can own a resource; the drift check covers only the transport regex _Evidence: `run_suites.sh` compared the gate's transport samples since ci-workflows#51, not its leak filter; its own filter (`!= webhook_wait`) already differed_
          - **Why?** The gate leak report used an allow-list of node types with no test, so a new resource-owning node type fell out of it silently → **Root cause R1** (fixed by A1, A2, A3)
  - **Why so bad?** An older leaked org from 2026-11-20 (`epcur-collections-…`) sat 10 days unnoticed _Evidence: Anchor org search on the dev product 00:35Z; org created 2026-11-20T00:48:36Z during a soak that hit 5 host transport failures_ → _open, still investigating_

## Root causes

- **R2** The cause of the runner-to-edge stalls is unknown and owned by infra (row 70 A5); the gate can only rerun and report
- **R1** The gate leak report used an allow-list of node types with no test, so a new resource-owning node type fell out of it silently

## Contributing factors

- A request whose response is lost can still apply: the `1342edd0` DELETE landed 204 while the flow saw a timeout, so a leak list overstates and needs a GET before a delete.
- Only the routine reads gate attempts for leaks, every 6 h; nothing alerts between runs.

## Lessons learned

### What went well

- The gate reran the three transport failures and promoted on schedule.
- `run_suites.sh` had the broader filter and printed GATE-LEAK for both failed cleanups.
- Echopoint's hourly license sync names every live org on the dev product, so a before/after diff found the leak set fast.

### What went wrong

- A refactor of flows (cleanups into functions) changed what the gate must report, and no check tied the two.
- The routine's own manual reruns are not leak-checked, which likely let the 2026-11-20 org through.

### Where we got lucky

- The leaked org held a throwaway workspace only, and its product key was already deleted.
- Dev only: the same gap on a prod-side flow would leave prod data with no report.

## Action items

| ID | Action | Type | Owner | Due | Status | Ticket | Fixes |
|---|---|---|---|---|---|---|---|
| A1 | Gate TRANSPORT-LEAK selects every `always` node except `webhook_wait`/`email_wait` | prevent | Nanostack routine (echopoint-investigation) | 2026-11-30 | done | [ci-workflows#64](https://github.com/nanostack-dev/ci-workflows/pull/64) | R1 |
| A2 | `run_suites.sh` prints GATE-LEAK-FILTER-DRIFT when the gate filter misses a function cleanup in a fixture | detect | Nanostack routine (echopoint-investigation) | 2026-11-30 | done |  | R1 |
| A3 | ci-workflows AGENTS.md line: keep the leak report on every resource-owning node and test filter edits on a real export | process | Nanostack routine (echopoint-investigation) | 2026-11-30 | done | [ci-workflows#64](https://github.com/nanostack-dev/ci-workflows/pull/64) | R1 |
| A4 | Find why the gate runner path to the Cloudflare edge stalls or resets (row 70 A5; overdue since 2026-11-27) | prevent | infra maintainers (human) | 2026-11-27 | open |  | R2 |

## Responders

- **Detection and fix**: Nanostack routine (echopoint-investigation)

## Messaging

### Internal

SEV4 dev: the 19:42Z echopoint gate (green) left one throwaway Anchor org on the dev product because its leak report skipped function cleanups. Org deleted 00:33Z; ci-workflows#64 widens the filter.

### Customers

None: dev only.

## Supporting information

- [Atelier](http://nanostack-dev-1340p:4320/postmortems/01a229e5-dc9f-78d1-8c49-e7ba77a3c4ae)
- [Gate run 46302362314](https://github.com/nanostack-dev/infra/actions/runs/46302362314)
- [First postmortem: gate transport resets](http://nanostack-dev-1340p:4320/postmortems/01a1ae3d-6e68-7cfc-9fcd-d5a3847a180b)
- [ci-workflows#64](https://github.com/nanostack-dev/ci-workflows/pull/64)
