# ADR 0001: Use an operator, not a pipeline script, to coordinate rollouts

- Status: Proposed
- Date: 2026-12-29

## Context

A release is promoted across several clusters in stages. Between stages we check
SLO queries in Prometheus, wait for bake time and sometimes for a person's
approval, and roll back on a breach. A rollout can outlive the job that started it.

## Options

| Option | For | Against |
|---|---|---|
| Pipeline script | Quick to build, easy to read and change | State lives in the job. A lost runner leaves a partial rollout to untangle by hand. Long approvals are tied to one run. |
| Argo Rollouts in each cluster, plus a script across clusters | Mature canary and analysis support inside a cluster | It works within a single cluster, so ordering and gating between clusters still sits in the script. |
| Custom operator | State is stored on the resource. Reconciliation resumes after a restart. Pause and approval are API fields. | Weeks of work, a service to run, and a new failure point for releases. |

## Decision

Build an operator that coordinates promotion between clusters.

## Consequences

- We own CRD design, upgrades, access to every target cluster and the operator's availability.
- If the operator is down, promotion and automatic rollback both stop. Operators need a documented manual rollback.
- Traffic shifting inside a cluster is out of scope. Argo Rollouts could later handle it beneath this operator.

## When to revisit

Use a script instead if rollouts stay short, need no waiting and cover very few
clusters. Before building further, survey other multi-cluster promotion tools:
only Argo Rollouts has been checked
(https://github.com/argoproj/argo-rollouts/blob/master/docs/best-practices.md).
