# Compatibility

| Surface | Evidence at M0 | Limitation |
| --- | --- | --- |
| Go backend | `backend/go.mod` declares Go 1.24. The container uses Go 1.25.5, and baseline GitHub Actions passed vet, race tests and build using setup-go with the module file. | No supported compiler/OS policy or runtime image qualification. See [evidence](EVIDENCE.md) for exact local checks. |
| Frontend | Local locked build and registration test on Node 26.15.0 / npm 11.21.3. Baseline CI also passed on Node major 24. The image build uses Node 24.12.0. | React 19.3.1 in the preview is a development fixture. Argo CD supplies the real runtime. |
| Argo CD | None qualified end to end. For experimental log tests, use a patched version documented by upstream, including 3.4.19, 3.5.13 or 3.6.7 in those branches. | Keep release support empty until root-path/subpath host registration and app/project/destination authorization pass. Baseline log scopes support named destinations only. [Upstream advisory](https://github.com/argoproj/argo-cd/security/advisories/GHSA-fjhc-m6c2-3224) |
| Helm and Kubernetes | Development chart `0.1.0-dev.0` linted, rendered and packaged with Helm 3.19.4. | No chart install, Kubernetes version, distribution, or CNI qualified. Ingress isolation needs network policy enforcement. |
| Elasticsearch | Go handler exercises an HTTPS fixture. Config uses an operator-controlled index pattern and field mapping. | No Elasticsearch version, authentication or field mapping qualified against a real instance. |
| OCI and offline | The repo has two Dockerfiles and a shell transfer script. | No platform, published digest, mirror, or disconnected install qualified. |

The FMRA versions named in `AGENTS.md` are historical context. Any private or production environment qualification requires owner authorization.
