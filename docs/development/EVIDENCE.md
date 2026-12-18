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

## 2026-12-18 M1-01

The working tree and draft PR initially agreed on `9f29667`. Its source run was successful. M1-01 added the Helm job and pinned the Ubuntu 24.04 source job in [`ddde7fc`](https://github.com/soltaninasab/argoorbit/commit/ddde7fcefbc327f8778d9454d72c996f779ed026). The PR run associated with that head passed both jobs. [M0 source run](https://github.com/soltaninasab/argoorbit/actions/runs/50351259890) · [M1-01 PR run](https://github.com/soltaninasab/argoorbit/actions/runs/50355059020)

| Gate subset | Command and environment | Observed result |
| --- | --- | --- |
| G01 workflow | `actionlint -color=false -shellcheck=""` with verified actionlint 1.7.12 on Windows x64; `git diff --check`. | **PASS.** Workflow and whitespace validation succeeded. ShellCheck was unavailable. The Bash steps subsequently executed in CI. |
| G01–G03 source | `npm ci`, `npm run build`, and `npm test` with Node 24.24.0 / npm 11.21.3. `gofmt -l .`, `go vet ./...`, `go test -race ./...`, and `go build -o "$RUNNER_TEMP/" ./...` with Go 1.26.12 linux/amd64 on Ubuntu 24.04. | **PASS.** The locked frontend build/registration and Go format, vet, race, and build steps all passed. [Source job](https://github.com/soltaninasab/argoorbit/actions/runs/50355059020/job/155342115323) |
| G06 chart | Checksum-verified Helm 3.22.2 on Ubuntu 24.04 and Windows x64. Strict lint, source rendering, package, package metadata inspection, and packaged render comparison. Exact commands in [quality gates](QUALITY-GATES.md#clean-checkout-checks). | **PASS.** Default source and package renders matched on both platforms. The Ubuntu package SHA-256 was `ec19539c9fb5cc68dc8c139ce9c2757ea892bf2eaa78cd76a287750ec9d68aa6`. The Windows package SHA-256 was `9aa31fdb0a4c52c8840219c9719b5240799f174ddfc5c03264008fd6f4563ac4`. [Helm job](https://github.com/soltaninasab/argoorbit/actions/runs/50355059020/job/155342115900) |
| G13 workflow review | Reviewed the staged diff against the existing [CI trust boundary](../architecture/BASELINE.md). Verified each full Action SHA against its upstream release and the Helm download hash against upstream release data. | **PASS** for scoped self-review. Both jobs retain `contents: read`, use regular PR context, discard checkout credentials, and have bounded execution. Source setup disables cross-run caches. The Helm job has no registry upload, cluster credentials, or install step. Full G07 and independent release review remain open. |

## 2026-12-18 M2-01 fixture bootstrap

The `host` job on [`c942f8a`](https://github.com/soltaninasab/argoorbit/commit/c942f8a074d1447eb360f3480ee1e63f5a7492e4) installed checksum-verified Kind 0.33.0 and kubectl 1.35.8 on `ubuntu-24.04`. `kind create cluster` used the Kubernetes 1.35.8 image by digest. The job verified the upstream Argo CD manifest hash before applying it with image digests, waited for deployments and the Application controller, and verified `/api/version` over trusted HTTPS. The endpoint returned `v3.6.7`. `kind delete cluster` removed the node. **PASS** for the G05 host prerequisite. [Fixture job](https://github.com/soltaninasab/argoorbit/actions/runs/50356457459/job/155346978059)

## 2026-12-18 M2-01 native proxy RBAC

- **PASS** for the G04 native proxy subset. `bash scripts/check-argocd-proxy-fixture.sh` ran on the hosted fixture for PR head [`6b54164`](https://github.com/soltaninasab/argoorbit/commit/6b54164ae8689bb6058ccb70e9d6a1ef6644cfed) and merge checkout `d032ab3`. The permitted account and app received the version response through the extension route. Requests for an app outside the account's scope and from an account without extension invoke each returned HTTP 401. Both the direct version check and the extension target used certificate-validated HTTPS. The cluster was removed after the tests. [Proxy fixture job](https://github.com/soltaninasab/argoorbit/actions/runs/50357359887/job/155350117043)
- **PASS** for G01 workflow and shell lint and scoped G13 self-review. `actionlint` 1.7.12 and `shellcheck --severity=warning scripts/check-argocd-proxy-fixture.sh` with ShellCheck 0.12.0 reported no diagnostics. The fixture uses temporary credentials, a loopback Kubernetes API and a restricted Argo CD role for the positive request. Read-only checkout credentials are discarded. The final workflow limits the privileged Kind job to in-repository PRs and authorized manual runs on hosted runners.
- The target in this subset is Argo CD's version API. G04 end-to-end log scope, shared header injection into ArgoOrbit, provider-call assertions, and Kubernetes NetworkPolicy enforcement remain open. The native proxy returns HTTP 401 for these RBAC denials. The separate ArgoOrbit handler fixture records HTTP 403 for backend scope denials.

## Qualification gaps

| Gate | State and remaining evidence |
| --- | --- |
| G02 OCI | **BLOCKED** for artifact qualification. The hosted fixture provides Docker. ArgoOrbit image build and digest evidence remains pending. |
| G04 log isolation, G05 host browser | **BLOCKED** for end-to-end qualification. A patched disposable host is available in CI. The ArgoOrbit backend/provider, tenant lifecycle, and real-browser cases remain pending. |
| G06 Kubernetes | **BLOCKED** for full chart qualification. The fixture verifies the upstream host install. ArgoOrbit package deployment, upgrades, schema and policy work remains pending. |
| G07 security review | **BLOCKED.** Source review and npm advisory check performed. Full scanner, base-image and workflow pin review need the M9 toolchain and candidate inputs. |
| G08 performance, G09 recovery | **BLOCKED.** Representative workloads, budgets and failure fixture are pending. |
| G10 offline | **BLOCKED.** Requires built image digests, transfer package and a restricted-network environment. |
| G11 release documentation | **BLOCKED.** Candidate-dependent installation and recovery examples require runtime qualification. |
| G12, G14 candidate and final | **BLOCKED.** No candidate or qualified support matrix. G13 independent release review also remains pending. |
