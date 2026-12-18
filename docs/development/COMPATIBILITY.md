# Compatibility

| Surface | Verified development evidence | Limitation |
| --- | --- | --- |
| Go backend | Ubuntu 24.04 CI passes formatting, vet, race tests and build on pinned Go 1.26.12. `backend/go.mod` declares Go 1.24, and the OCI build uses Go 1.25.5. | No supported compiler/OS policy or runtime image qualification. See [evidence](EVIDENCE.md) for exact local checks. |
| Frontend | Ubuntu 24.04 CI passes the locked build and registration test on Node 24.24.0 / npm 11.21.3. The OCI build uses Node 24.12.0. | React 19.3.1 in the preview is a development fixture. Argo CD supplies the real runtime. |
| Argo CD | Argo CD 3.6.7 served its version API over trusted HTTPS and passed native extension/app RBAC cases on the disposable CI host. Use a patched version for experimental logs, including upstream patch versions 3.4.19, 3.5.13 or 3.6.7 in those branches. | Keep release support empty until root-path/subpath host registration and end-to-end ArgoOrbit log authorization pass. Baseline log scopes support named destinations only. [Upstream advisory](https://github.com/argoproj/argo-cd/security/advisories/GHSA-fjhc-m6c2-3224) |
| Helm and Kubernetes | Development chart `0.1.0-dev.0` linted, rendered and packaged with Helm 3.22.2 on Windows x64 and Ubuntu 24.04. The packaged and source charts render equivalently with default values. Kind 0.33.0 with Kubernetes 1.35.8 hosted the disposable Argo CD deployment. | Product chart installation, Kubernetes/CNI support, and ingress isolation require qualification. Helm 3 security support ends February 10, 2027. [Helm 3 support timeline](https://helm.sh/blog/helm-v3-end-of-life/) |
| Elasticsearch | Go handler exercises an HTTPS fixture. Config uses an operator-controlled index pattern and field mapping. | No Elasticsearch version, authentication or field mapping qualified against a real instance. |
| OCI and offline | The repo has two Dockerfiles and a shell transfer script. | No platform, published digest, mirror, or disconnected install qualified. |

The FMRA versions named in `AGENTS.md` are historical context. Any private or production environment qualification requires owner authorization.

The backend module is `github.com/A-Soltani255/argoorbit/backend`, and the development chart defaults to `ghcr.io/a-soltani255/argoorbit-backend:0.1.0-dev.0`. Decisions on the public module path and OCI destinations are tracked in [M1-02](ROADMAP.md#prioritized-backlog). Use an explicitly built image in disposable installations.
