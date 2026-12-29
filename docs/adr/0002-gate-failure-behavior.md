# ADR 0002: What happens when a gate fails or cannot be evaluated

- Status: Proposed. Revisit after observing real failed rollouts.
- Date: 2026-12-29

## Assumption

Adjacent releases are backward compatible: old and new versions can run side by
side. The defaults below are unsafe for releases that break this.

## Decision

1. **Breach on a stage:** roll back that stage's cluster and halt. Clusters that
   already passed stay on the new version until a person decides.
2. **Three verdicts:** a gate is Pass, Fail or Unknown (no data, query error, NaN).
   Unknown never promotes and never rolls back. It restarts the bake timer.
   Across a stage's gates, one Fail wins over any Unknown, so a breach that was
   measured is acted on. A stage with no results is Unknown.
3. **Unknown past a deadline:** mark the rollout as needing attention and keep retrying.
4. **Unhealthy workload:** if the Deployment exceeds its progress deadline, roll
   back, with or without metrics.
5. **Pause:** stops new deploys and promotion. It does not stop rollback.

## Alternatives

| Alternative | Choose it if |
|---|---|
| Roll back every promoted cluster | Mixed versions are a fault, or a later breach shows earlier passes cannot be trusted |
| Per-rollout policy field | Different services need different answers |
| Treat Unknown as Fail | Missing metrics are rare and a false rollback is cheap |

## Consequences and open questions

- A person must resolve a halted rollout while the fleet runs mixed versions.
- A release that emits no metrics but has ready pods stays up past the deadline.
- Only the current stage is watched. A later breach on an earlier cluster is missed.
- If the image changes mid-rollout, a cluster left on the abandoned version is not
  watched until the new rollout reaches it.
