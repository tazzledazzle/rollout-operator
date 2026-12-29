# rollout-operator: progressive delivery with SLO gates

## What it is

A Kubernetes operator (kubebuilder) with a Rollout custom resource. It promotes a release across multiple clusters in stages, checks Prometheus SLO queries between stages, and rolls back automatically on a breach.

## What makes it stand out

- Heterogeneous targets (cluster A and B have different capacity and labels)
- pause/resume
- a manual approval stage
- a clear status condition model

Add an ADR explaining why you built an operator and not a pipeline script.
Script for one-shots, operators for memory and walkaway reactions.
Argo Rollouts when you need controls inside a cluster, but not the ordering and gating between clusters.

## Main skill shown

Kubernetes controller design and progressive delivery at scale.
## Prior experience to cite

The canary instrumentation and telemetry-gated promotion you built for Bazel adoption at Tableau.