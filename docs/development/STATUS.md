# Development status

**Milestone** M0 Baseline and plan, exit criteria met · **Branch** `feat/argoorbit-initial-release` · **Baseline** `f087746bc7d5513c9111d65b0e14ad95e0916e3f` · [Draft PR #1](https://github.com/soltaninasab/argoorbit/pull/1)

## Completed work

- Reconciled source and Git history with the draft PR, branch-head CI and existing plan. Reviewed Go, frontend, provider configuration, manifests, build and transfer definitions, tests, dependency inputs and repository governance.
- Reproduced locked frontend, preview-browser and chart checks. Recorded the Windows/Ubuntu evidence, limitations, and fourteen baseline scores in [EVIDENCE.md](EVIDENCE.md) and [SCORECARD.md](SCORECARD.md).
- Established the [architecture and trust boundaries](../architecture/BASELINE.md), [compatibility matrix](COMPATIBILITY.md), [quality gates](QUALITY-GATES.md), [prioritized roadmap](ROADMAP.md), and [first decision record](../architecture/adr/0001-require-unambiguous-named-log-destination.md).
- Implemented and locally validated M0-01 in the Go handler with 12 authorization cases plus formatting, vet and build. Log search denies server-address or ambiguous destination contexts and repeated identity headers before contacting Elasticsearch. The configured named grant retains its existing query and output contract. Use the guidance in [README.md](../../README.md) when evaluating an experimental install. [M0-01 source commit](https://github.com/soltaninasab/argoorbit/commit/e9150d2e95b4244e5db7028e710c8722ada5b181)

## Open work and blockers

- P0 M2-01/M2-02 require a disposable Kubernetes and patched Argo CD host, synthetic identities and provider data, and a stable lifecycle/ownership design. The current workstation has no Kubernetes or OCI engine. Keep live log access outside qualification scope.
- Production qualification is open across real-host, deployment lifecycle, full security and dependency review, performance, operations, offline and release-candidate gates. No version or artifact is declared supported. The scorecard baseline is **56/140**.
- License and public distribution destinations remain owner decisions before redistribution or publishing. The FMRA environment does not have authorization for this work. No owner decision is required for the next check.

## Exact next action

Reconcile the draft head and CI with [EVIDENCE.md](EVIDENCE.md), then begin M1-01 with a read-only, time-bounded PR CI job for Helm lint, template and package. Reuse the baseline chart commands, pin Helm and immutable Action SHAs, and record the exact commands and results. Prepare M2-01 in parallel once a disposable cluster runtime is available. Use [ROADMAP.md](ROADMAP.md) to resume further items.

## Tools and handoff

Used Git, the GitHub connector and GitHub Actions API, PowerShell, Node/npm, Playwright with installed Edge, and checksum-verified Go and Helm. Applied Codex Security threat modeling and the React best-practices review guidance. ArgoOrbit project skills listed in `AGENTS.md` were not discovered in the repository or local skill roots.
