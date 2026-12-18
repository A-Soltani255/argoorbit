# M0 maturity scorecard

Baseline ratings apply to `f087746`, assessed on 2026-12-18. They use the scale in [AGENTS.md](../../AGENTS.md) and the conditions and observed results in [EVIDENCE.md](EVIDENCE.md). Total **56/140**. The M0 handler change has limited backend scope. It leaves the baseline security rating unchanged pending real-host verification.

M1-01 verified the pinned PR toolchain and default Helm package render. M2-01 has initial native proxy RBAC evidence on a disposable host. The score stays **56/140** pending broader regression, deployed compatibility, end-to-end tenant isolation, and artifact qualification evidence. [M1-01 results](EVIDENCE.md#2026-12-18-m1-01) · [Native proxy results](EVIDENCE.md#2026-12-18-m2-01-native-proxy-rbac)

| Dimension | Score /10 | Evidence and gap | Next evidence |
| --- | ---: | --- | --- |
| Product vision | 7 | Plan and README define application-centric workflows and scope. Preview tests exercise primary inventory interactions. Operator/tenant workflows lack host validation. | Validate core use cases and acceptance with the supported host in M2/M5. |
| Technology selection | 6 | Go standard library and locked TS stack build in CI. React externals are verified in the registration test. Container, local and CI compiler versions differ and host compatibility is open. | Pin and justify supported runtimes and qualify exact builds in M1/M2. |
| Architecture | 5 | UI, Argo CD and provider have identifiable boundaries and bounded fixture behavior. Configured identities are static and provider code is embedded in the handler. | Qualify trust boundaries and document authoritative lifecycle identity in M2. |
| Maintainability | 5 | Small source tree, locked builds and reproducible test entry points. Backend implementation and contract tests have limited separation and breadth. | Standardize check commands and characterize behavior before refactoring in M1/M3. |
| Security | 3 | Private-service intent, HTTPS, restricted container, explicit grants and limited handler tests. Destination trust, tenant isolation, lifecycle and supply chain lack real-host evidence. | Verify M2-01 and M2-02 and close M9 release gates. |
| UI/UX | 4 | Standalone registration, light/dark inventory interactions and accessible form labels. Real host, subpath, failure states and accessibility are unqualified. | Execute host and accessibility scenarios in M5. |
| Extensibility | 3 | Core inventory calls native Argo CD independently. Logs are hardwired to Elasticsearch with no tested capability or provider contract. | Introduce and test a documented contract in M4. |
| Testing | 4 | CI source commands passed, and the project has a TLS handler fixture, bundle registration and two mock-browser cases. Critical end-to-end and lifecycle coverage is absent. | Add host/tenant and deployment suites in M2/M7/M8. |
| Air-gap readiness | 2 | Transfer script and build definitions exist. No offline asset inventory or observed disconnected deployment. | Qualify and verify exact transfer package in M12. |
| Production readiness | 2 | Development chart lint/render/package and bounded backend implementation. Compatibility, deployment/recovery, isolation and legal release readiness are open. | Run disposable install and lifecycle qualifications before candidate use. |
| Documentation | 5 | README, examples, screenshots and plan are useful for development. Versioned operator references, API/provider and troubleshooting guides are missing. | Validate complete operator and contributor docs against qualified versions in M13. |
| Release engineering | 3 | OCI build definitions, source CI and packaged development chart. No reproducible candidate, publishing automation, manifest or provenance. | Dry-run exact artifacts and verify integrity in M14. |
| Performance/scalability | 3 | Backend applies time, response and concurrency limits. No capacity budget, benchmark or overload evidence. | Define representative workloads and run M10 measurements. |
| Operational reliability | 4 | HTTPS probes, bounded provider timeout and graceful shutdown in source. Restart/recovery, provider failure and diagnostics are unqualified. | Exercise provider failure, termination, restart and recovery in M11. |
