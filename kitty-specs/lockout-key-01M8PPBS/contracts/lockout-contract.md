# Contract delta: authentication lockout (slice-1 surfaces, freeze row)

Replacement text for the slice-1 surfaces paragraph that begins "On every authenticated route, the server checks lockout":

> On every authenticated route, the server checks lockout before verifying the credential. It keys the counter by a bounded subject hash of the peer observed on the accepted connection and the route's class, stable across fresh connections and independent of the bearer and request headers. The class comes from the bearers the route accepts: `operator` (operator only), `agent` (base and/or session only), `shared` (operator and an agent kind) or `registration`. Five counted authentication failures in 15 minutes for one peer and class lock that peer out of that class's routes for 15 minutes. A missing, malformed or unknown credential counts. A credential the bus knows (revoked, expired, renewed away, or a registration key that is no longer active) is refused the same way and does not count. A successful authentication with a credential of a kind the route accepts resets that class's counter, even when the request is then refused. `session_expired` and other refusals do not count. Every credential presented on a locked class's routes gets the same opaque `busy` answer, with HTTP `Retry-After` equal to `retry_after_seconds`. Other classes, other peers and unauthenticated health reads are unaffected. Known limits: a never-valid bearer from a misbehaving local client can lock that host out of agent routes, and out of shared routes if it fails there, for 15 minutes; failures sent to other classes never lock operator-only routes. On read (GET) routes the counter is written after the read, so concurrent reads from one peer can exceed five counted failures in a window.

Limits row: "5 counted authentication failures in 15 minutes per server-observed peer and route class | lock that peer out of that class for 15 minutes; a successful authentication of an accepted kind resets the class's counter".

Store row `identity/lockouts`: key "server-observed peer and route-class subject hash".

Renewal (`identity.renew`) sentence added: "The previous bearer stays known to the bus: it authenticates nothing, does not count toward lockout, and its hash cannot be issued again."

Freeze row: records FR-001..FR-008 and FR-012 of mission lockout-key-01M8PPBS, the changed key constants in `identity-lockout-expiry` and `st-lockout-record`, the new vector ids, and agent-bus #32 / #44.

Also: the slice-1 sentence that says expired credentials count is replaced; the slice-5 runbook line saying a revoked agent locks every route is corrected to the per-class rule.
