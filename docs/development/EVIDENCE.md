# Validation evidence

## 2026-12-18 baseline

- Branch `feat/argoorbit-initial-release`, initially clean after cloning into the empty workspace. Baseline `f087746bc7d5513c9111d65b0e14ad95e0916e3f`, base `c4354841f5d6e305023a80212cced06ba542a7e9`. `git log --all --oneline --decorate`, `git diff --stat origin/main...HEAD`, `git ls-files` and the GitHub PR API show four commits, one shared base commit, and an open draft whose head equals the development ref. The repo had no Git tags or GitHub releases. [Draft PR #1](https://github.com/soltaninasab/argoorbit/pull/1)
- Reviewed all tracked implementation surfaces. Go stdlib HTTPS service and handler test, React/TS registrations and CSS, npm manifest/lock, browser fixtures, Actions workflow, Helm values/templates, integration examples, OCI builds, offline shell script, README, product plan and screenshots. No tracked license, `SECURITY.md`, values schema, release automation, or nested `AGENTS.md` at baseline. See the [architecture and trust boundaries](../architecture/BASELINE.md).
- CI is `pull_request`/manual, Ubuntu runner, `contents: read`, and version-tagged Actions. Source jobs cover Go and UI. Package/host/security/offline jobs are absent. The GitHub Actions runs and jobs APIs showed successful exact-head source steps for `npm ci && npm run build && npm test` and `go vet ./... && go test -race ./... && go build ./...`. [Baseline source job](https://github.com/soltaninasab/argoorbit/actions/runs/50348123614/job/155317983629)

| Gate subset | Exact check and environment | Result |
| --- | --- | --- |
| G01–G03 frontend | Windows x64, Node 26.15.0, npm 11.21.3, in `ui/` run `npm ci`, `npm run build`, `npm test`. | **PASS.** TypeScript and esbuild completed, one registration test passed. npm 11.21.3 flagged esbuild's install-script policy, and the build and tests completed with the locked binary. |
| G02–G03 Go CI | Ubuntu source job on exact baseline SHA; `go vet ./... && go test -race ./... && go build ./...`, in `backend/`. | **PASS.** CI reported successful step. This is GitHub runner evidence. |
| G03 Go baseline local | Windows x64, Go 1.25.5. In `backend/` from the baseline snapshot, `go test -count=1 ./...`. | **PASS.** The original handler test passed with its local TLS fixture. |
| G03 preview browser | Windows x64, Edge 159.0.4402.55, Playwright 1.66.0. Set `CHROMIUM_PATH` to the installed Edge executable and ran `npm run test:e2e` in `ui/` in a baseline `git archive f087746` snapshot with the baseline bundle and installed locked dependencies. | **PASS.** 2 tests covering inventory query/project filtering across light/dark preview themes. Screenshots were written to the snapshot. G05 remains **BLOCKED**. |
| G06 chart lint/render/package | Windows x64 Helm v3.19.4+g7cfb6e4. Ran `helm lint charts/argoorbit --strict`, `helm template argoorbit charts/argoorbit --namespace argocd`, `helm package charts/argoorbit --destination <scratch-dir>`, and `helm show chart <scratch-dir>/argoorbit-0.1.0-dev.0.tgz`. | **PASS.** Chart `0.1.0-dev.0` packaged with SHA-256 `8fc7580bd629a322572d7705b273075c401c03e889c327bf927454a398ec35d9` for this execution. Cluster lifecycle subset **BLOCKED**. |
| G07 npm advisories | In `ui/`, `npm audit --json` using npm 11.21.3 and the npm registry. | **PASS.** Registry audit reported zero advisories at execution. Broader security gates remain open. |

## 2026-12-18 M0-01

Validated the handler worktree diff recorded as [`e9150d2`](https://github.com/soltaninasab/argoorbit/commit/e9150d2e95b4244e5db7028e710c8722ada5b181). The Windows x64 Go 1.25.5 toolchain came from the official Go module proxy and matched Go's checksum database. The provider fixture used local HTTPS and synthetic data. For the current combined source and documentation revision, see [draft PR checks](https://github.com/soltaninasab/argoorbit/pull/1/checks).

| Gate subset | Exact check | Result |
| --- | --- | --- |
| G01 Go hygiene | In `backend/`, `gofmt -l .` and `go vet ./...`. | **PASS.** No unformatted files or vet errors. |
| G02 Go source build | In `backend/`, `go build ./...`. | **PASS.** Build succeeded with Go 1.25.5. |
| G03/G04 handler regression | In `backend/`, `go test -count=1 -v ./...`. | **PASS.** 12 authorization subtests. The authorized request reached the provider with exact scope and query filters and only returned projected fields. Denials made zero provider requests. |
| G03 local race | In `backend/`, `go test -race ./...`. | **BLOCKED** on Windows. Command rejected the local CGO-disabled environment, and a suitable C compiler was unavailable. Use the Ubuntu PR race check for exact-head evidence. |
| G11 documentation links | Enumerated relative Markdown targets in the changed Markdown and verified their paths against the checkout. | **PASS** for the path check. Installation qualification remains open. |
| G13 M0 review | `git diff --check`, `git diff --cached --check`, review of handler/test diff and M0 docs. | **PASS** for scoped self-review. Verified the authorization check precedes provider work, exact query filters for authorized scope are preserved, scope denial is explicit, and docs capture residual risk. Independent release review remains open. |

## Qualification gaps

| Gate | State and remaining evidence |
| --- | --- |
| G02 OCI | **BLOCKED.** No local daemon or disposable OCI runtime available. Image build and digests remain pending. |
| G04 host isolation, G05 host browser | **BLOCKED.** No Kubernetes runtime, patched Argo CD host or real provider available. Handler and preview fixtures do not qualify the proxy or tenant boundary. |
| G06 Kubernetes | **BLOCKED.** No disposable cluster or schema/policy toolchain. Lint, render and package results are recorded above. |
| G07 security review | **BLOCKED.** Source review and npm advisory check performed. Full scanner, base-image and workflow pin review need the M9 toolchain and candidate inputs. |
| G08 performance, G09 recovery | **BLOCKED.** Representative workloads, budgets and failure fixture are pending. |
| G10 offline | **BLOCKED.** Requires built image digests, transfer package and a restricted-network environment. |
| G11 release documentation | **BLOCKED.** Candidate-dependent installation and recovery examples require runtime qualification. |
| G12, G14 candidate and final | **BLOCKED.** No candidate or qualified support matrix. G13 independent release review also remains pending. |
