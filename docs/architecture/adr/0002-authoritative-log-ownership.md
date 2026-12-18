# ADR 0002 — Authoritative ownership for log grants

**Status** Proposed. Owner approval is required for the retention contract and the additional service authority.

The experimental M0 grant keys map a namespace and Application name to a project, a destination name and static Pod UIDs. A recreated Application can reuse that name and project. A destination name can be rebound to another cluster. The provider query needs evidence for the current Application UID, destination binding and Pod ownership before this feature can be qualified.

## Proposed first supported contract

Limit the first qualified version to logs for Pods that an authoritative lookup currently associates with the granted Application. Bind authorization to the Argo CD instance, Application namespace/name and UID, project, destination namespace, an immutable cluster identity and Pod UID. Before querying the provider, compare the verified proxy context and grant with the current Application and destination. Intersect configured Pod UIDs with the current resource tree and require the collector's trusted cluster identity to match. Fail closed before provider work when the authorities disagree, return incomplete data or become unavailable.

The candidate reads are the namespaced Application and its resource tree via the private Argo CD API, with a dedicated credential scoped to configured applications. Establish freshness and ownership semantics for the tree before relying on it. Confirm how native RBAC and the extension privilege combine for sensitive log access. Argo CD 3.6.7 exposes resource-tree nodes with optional UIDs and relationships. Its internal cluster ID is excluded from the public API, so the cluster-name-to-ID binding needs a separate verified source. Keep that source under operator control and give the backend a read-only identity view. Reading credential-bearing Argo CD cluster Secrets falls outside this proposal. [Pinned Argo CD endpoint](https://github.com/argoproj/argo-cd/blob/803c55c4f03d8800ec228b9c24dd302c23df2ec1/server/application/application.proto) · [Pinned Argo CD identity types](https://github.com/argoproj/argo-cd/blob/803c55c4f03d8800ec228b9c24dd302c23df2ec1/pkg/apis/application/v1alpha1/types.go)

## Owner decision and validation

Approve the live-ownership contract and the scope of the read credential, then verify a stable cluster identity source in a disposable fixture. If logs must remain available after a Pod leaves the verified tree, define a separate retained-ownership design with expiry, revocation and tenant isolation before collecting ownership history. The first contract removes access when current ownership can no longer be verified. This affects operators who currently use static grants for completed or deleted Pods.

The acceptance cases cover Application recreation at the same name, project or namespace reassignment, cluster alias rebinding, Pod replacement, stale or missing resource-tree data, denial of direct backend access and the intended entitlement for log viewing. Assert exact provider-call counts and test concurrent ownership changes without a shared cross-tenant cache. Publish grant migration and rollback guidance before declaring compatibility. During rollback keep the log proxy disabled if the earlier backend lacks the validated ownership checks.
