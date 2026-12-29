# KDexFunction Runtime Contract

**Status:** Draft v0.3 (2026-12-29). Describes current behaviour: fngogen v0.9.0 (the 0.8.0 security model plus the function-grant check, kdex-tech/fngogen#34) and host-manager v0.42. The sections marked *Proposed* do not exist yet.

*v0.3:* quad corrections (bearer credential, catalog vs one-off document, `entitlements` claim shapes, query forwarding, gate parity, token-exchange refusals, shutdown grace, conformance suite status), and the one-off builder now refuses colliding or malformed paths.

This document defines what a function image must do to serve a `KDexFunction` with
`spec.origin.executable` or `spec.origin.source`, and what the platform guarantees in return.
The goal is that any image built anywhere (a developer laptop, CI, kpack) can be deployed
with `spec.origin.executable.image` without reading platform source code.

It is written for **generator authors** first. KDex's model is codegen, not a runtime
library: a generator turns the function's OpenAPI document into a server whose
security, binding and lifecycle code is fully generated, and leaves the author
nothing to write except one stub per operation. Conformance is therefore a property of
the generator.
- **The generator.** fngogen is becoming `fngen`: one generator with a language-neutral
  core and one backend per language, Go today, nodejs next (kdex-tech/fngogen#33).
- **What every backend targets.** This spec.
- **The executable check.** fngogen's HTTP-level conformance suite (§11), which runs the
  same cases against every backend. It arrives with the next fngogen release; v0.9.0
  does not ship it.

The key words MUST, MUST NOT, SHOULD and MAY are used as in RFC 2119.

## 1. Roles

| Role | Component | Responsibility |
|---|---|---|
| **Host** | host-manager (per KDexHost) | Routes requests to the function, authenticates the caller, runs the entitlement gate, mints the Function Access Token (FAT). |
| **Admission** | nexus-manager | Refuses a `KDexFunction` whose `spec.api` security the host or the function could never satisfy (§6.2). |
| **Deployer** | host-manager + FaaS adaptor (knative-deployer) | Runs the image as a Knative Service and injects the environment in §4. |
| **Generator** | fngogen / `fngen` (Go; nodejs backend in progress) | Turns the function's OpenAPI document into a conforming server plus author stubs. |
| **Function** | the image | Serves the operations in `spec.api`, verifies the FAT, and enforces entitlements again as defence in depth. |

## 2. The contract is `spec.api`

`KDexFunction.spec.api` is the single source of truth for the function's interface. Host
routing, the `/-/openapi` catalog, the host entitlement gate and the generated server
all derive from it.

### 2.1 The generator input document

`spec.api` alone is not a complete OpenAPI document: operations name security schemes
(`bearer`, `oauth2`, `apiKeyHeader`, …) that the **host** defines. The generator's input
MUST be the host-rendered *one-off* document, which is `spec.api` plus:

- `components.securitySchemes`: only the host schemes the function's operations
  reference, including a scheme named only with no scopes (`{bearer: []}`);
- `servers`: the host URL;
- `info`, the operation extensions `x-kdex-type` and `x-kdex-metadata`, and the
  standard `components.responses` (e.g. `Unauthorized`).

`status.openAPISchemaURL` (`<scheme>://<domain>/-/openapi?type=function&tag=<name>`,
for functions that are not `internal`) serves a different document: a filtered view of the
host catalog, which carries every host scheme and a document-level `security` list. It is
not byte-identical to the one-off document, so it MUST NOT be used as generator input.

**One builder.**
- The one-off document is built by `kdex.dev/crds/openapi`: `NewOneOffBuilder().BuildOneOff(serverURL, fn)`,
  plus the host's scheme registry (`SecuritySchemes()`).
- host-manager v0.42 renders it for in-cluster codegen with its own, older copy of this
  builder, which predates the fixes in this release (scopeless schemes, stable order, the
  refusals below); kdex-tech/host-manager#262 switches it to this package. Client-side
  codegen uses this package. Golden tests (`openapi/testdata/oneoff`) pin its output byte
  for byte, and the output depends only on the function, the server URL and the builder's
  configuration (`NewOneOffBuilder` assumes a host with auth enabled and the default
  `spec.openapi.typesToInclude`).
- `BuildOneOff` refuses (returns an error, no document) a `spec.api` it cannot represent
  faithfully: two `paths` keys that map to the same OpenAPI path (`/x` and `/x/`), or an
  operation, parameter or schema whose JSON does not decode or decodes to nothing. The
  error names the keys, the path and method, or the schema.
- The document is serialized with `json.MarshalIndent(doc, "", "  ")` plus a trailing newline.
- Client-side codegen has to render the document itself, from the CR: it can't fetch the
  document for an `internal` function. The CLI for that (`fngen local`, kdex-tech/fngogen#2)
  is planned on the fngen core. Non-Go tooling consumes the rendered document and never
  re-ports the builder.

The host-defined schemes, and what each one means in `spec.api`, are in §6.2. In summary:

| Scheme name | Type | Credential location | Usable in `spec.api` |
|---|---|---|---|
| `bearer` | `http` / `bearer` (a host JWT or PASETO API token at the host; a function only ever receives the FAT, a JWT, §5) | `Authorization: Bearer` | yes |
| `oauth2` | `oauth2` (authorizationCode, clientCredentials, password) | `Authorization: Bearer` | yes |
| `apiKeyCookie` | `apiKey` in cookie | `X-API-TOKEN` cookie | only as its own alternative, beside a `bearer` or `oauth2` one |
| `apiKeyHeader` | `apiKey` in header | `X-API-TOKEN` header | as above |
| `apiKeyQuery` | `apiKey` in query | `api_token` query parameter | as above |
| `oidc` | `openIdConnect` | — | **no**: refused at admission and generation |

### 2.2 KDex extensions consumed

- **Entitlement requirements** are the scope arrays of each operation's `security`
  requirements, e.g. `security: [{bearer: ["stores:{store}:read"]}]`. There is no separate
  entitlements extension. (The draft CLI spec's `x-kdex-entitlements` was never
  implemented.)
- **`x-entitlement-binding`** (operation level) declares where each `{placeholder}` in a
  requirement takes its value from: an object mapping placeholder → non-empty ordered list
  of `{in: path|query|header, name}`. See §6.3.
- **`x-ogen-raw-response`** is a Go-backend implementation detail for streaming
  (§7.3). Other backends MAY ignore it.

### 2.3 Limits (enforced by the CRD)

- `basePath` matches `^(/\w[\w-]*){2,8}$`, at most 64 characters, so it never contains the
  `:` that would break the function grant named after it (§6.2).
- 1–32 path items, each under `basePath`; at most 10 component schemas.

## 3. Process

| Requirement | Detail |
|---|---|
| Listen | HTTP/1.1 on `0.0.0.0:$PORT`. `PORT` is injected by Knative; the default MUST be `8080`. One container per pod; declare no other ports. |
| Statelessness | Instances scale from 0 to N (`spec.scaling`). Default `minScale` is 0, so cold starts are expected. No local state may outlive a request. |
| Startup | A secured function MUST refuse to start without `AUDIENCE`, `ISSUER`, `JWKS_URL` or a valid `FUNCTION_BASEPATH` (§4.1). It MUST NOT exit because the host's JWKS is unreachable. It starts listening, fetches the JWKS in the background with backoff (reference: 1s to 30s, jittered), and answers **503 with `Retry-After`** to any call presenting a token until keys load. A Knative Revision that crash-loops on startup is permanently poisoned until the next generation. |
| JWKS refresh | Refresh periodically and on an unknown `kid`, at most one unknown-`kid` fetch a minute. A document over 1 MiB, or one with no usable public signing key, counts as not loaded and never replaces keys already loaded. |
| Readiness | No probe is configured, so Knative's default TCP probe on `$PORT` applies. Before the JWKS loads, calls that need no token (`{}` / `security: []`) are served and calls with a token get 503. |
| Shutdown | On `SIGTERM` the function MUST stop accepting new connections and drain in-flight requests for up to `SHUTDOWN_GRACE_SECONDS` (default 20, at most 300). The grace MUST fit inside the termination grace period the platform gives the pod (the time between `SIGTERM` and `SIGKILL`). For a Knative function KDex does not set that period, so check it on the target platform before raising the grace. Long-lived streams SHOULD end promptly so clients reconnect elsewhere. |
| Timeouts | The function MUST NOT impose a write timeout on `text/event-stream` responses. Reference values: 10s read-header, 120s idle. |
| Logs | Write to stdout/stderr. Logs MUST NOT carry claim values or tokens; with `DEBUG=true`, log claim names and binding keys, never their values. No log format is defined (§10). |

## 4. Environment

### 4.1 Injected by the platform (always present)

Source: host-manager `internal/deploy/deploy.go`.

| Var | Value | Use |
|---|---|---|
| `AUDIENCE` | `http://<fn-name>.<fn-namespace>.svc.cluster.local` | Expected `aud` of every token addressed to this function (§5). |
| `ISSUER` | `<host scheme>://<host domains[0]>` | Expected `iss`; also the base of `ISSUER + "/-/token"` (§8). |
| `JWKS_URL` | `http://<host>.<host-ns>.svc.cluster.local:8090/.well-known/jwks.json` | JWT verification keys (in-cluster, no egress needed). |
| `FUNCTION_BASEPATH` | `spec.api.basePath` | **Required by a secured function:** the function grant is `functions:<FUNCTION_BASEPATH>:read` (§6.2). Empty, or containing `:`, the function exits at startup. Read once at startup: a `basePath` change takes effect at the next redeploy. Requests already carry the full path (§6.1). |
| `PKS_URL` | `…:8090/.well-known/pks.json` | PASETO public keys. Injected, but unused: functions do not verify API tokens (§5.2). |
| `PASETO_TOKEN_PREFIX` | host white-label prefix, or empty | Injected, but unused (§5.2). |
| `FUNCTION_NAME`, `FUNCTION_NAMESPACE`, `FUNCTION_HOST` | identity | informational |
| `FUNCTION_GENERATION` | `metadata.generation` | Changes on every spec edit, which forces a new Knative Revision. |
| `FUNCTION_IMAGE` | the deployed image reference | informational |

Knative also injects `PORT`, `K_SERVICE`, `K_CONFIGURATION` and `K_REVISION`.

Deployer plumbing may also appear in the container env (`FUNCTION_SERVICE_ACCOUNT_NAME`,
`FUNCTION_TOLERATIONS`, `FUNCTION_NODE_SELECTOR`, `FUNCTION_INTERNAL`). These are **not**
part of the contract, and functions MUST NOT depend on them.

### 4.2 Supplied by the author through `spec.env`

`spec.env` is forwarded verbatim, keeping `valueFrom.secretKeyRef` so secrets resolve at
the runtime pod. Generated servers read these optional knobs:

| Var | Default | Range | Meaning |
|---|---|---|---|
| `CLOCK_SKEW_SECONDS` | `30` | 0–300 | Leeway on `exp`, `nbf` and `iat` (§5.1). Out of range: logged, default used. |
| `SHUTDOWN_GRACE_SECONDS` | `20` | 0–300 | §3. Out of range: logged, default used. |
| `DEBUG` | `false` | | Logs claim names and binding keys, never values. |

`ANONYMOUS_ENTITLEMENTS` is **not read**. A function applies no anonymous entitlement set:
anonymous access is declared in `spec.api` (§6.2).

Volumes, `serviceAccountName`, tolerations and node selectors come from the matching
`spec` fields.

## 5. Credentials the function receives

### 5.1 Function Access Token (FAT)

When the caller is authenticated, the host replaces `Authorization` with
`Bearer <FAT>`. When the caller is anonymous, the host **removes** `Authorization`. If the
host fails to mint a FAT, it never forwards the caller's own `Authorization`.

The FAT is a JWT (host-manager `internal/sign`):

- **Signature:** a public-key algorithm (`RS256` or `ES256` from the host key pair), with a
  `kid` resolvable at `JWKS_URL`.
- **Lifetime:** 5 minutes, or the host's `TokenTTL` where that is shorter. The same
  lifetime applies to tokens from token exchange and `client_credentials` for a function
  (§8). The proxy caches a FAT and reissues it before expiry.
- **Required claims:**
  - `sub`: non-blank; the host refuses to mint a FAT without one
  - `iss` = `ISSUER`
  - `aud` = `[AUDIENCE]`
  - `exp`, `iat`
- **Optional claims**, when present on the caller:
  - `entitlements` (compacted)
  - `roles`, `scope`, `scp`, `client_id` (on client tokens)
  - `auth_method`, `email`, `email_verified`, `idp`, `grant_type`, `act` (a nested
    RFC 8693 actor chain on exchanged tokens)
  - standard OIDC profile claims
  - host markers, e.g. `kdx_attenuated` on a FAT minted for a credential narrower than
    its subject. These are reserved: `claimMappings` cannot write them.
- **claimMappings output:** whatever the host's and the function's `claimMappings` produce (CEL rules run at mint).

A function MUST verify the FAT as follows:

1. The signature verifies against `JWKS_URL` with a public-key algorithm the key allows
   (RS*, PS*, ES*, EdDSA). `none` and HMAC are refused.
2. `aud` contains `AUDIENCE`.
3. `iss` equals `ISSUER`.
4. `exp` is **present** and not past. `nbf`, if present, is not in the future. `iat` is not
   in the future. Each allows `CLOCK_SKEW_SECONDS` of leeway. Libraries that treat `exp` as
   optional (golang-jwt, jose) MUST be configured to require it.
5. `sub` is a non-blank string.
6. `entitlements`, if present and not `null`, is a string or an array of strings. Any other
   shape, or an array with a non-string element, makes the token invalid; it is never
   skipped. A string is **one** entitlement (trimmed, never split on whitespace), and each
   array element is trimmed.

A token failing any step is **invalid**: 401 (§7.1), on every operation that verifies a
token.

The FAT is a generated function's **only** credential, and its `entitlements` claim is the
function's **only** authority.
- **Empty entitlements.** An `entitlements` claim that is absent, `null` or `[]` means the
  caller holds no entitlement. That is the gate's anonymous caller (§6.2). A blank string
  (`""`, or `[""]`) is not: it holds one empty entitlement, so the caller is not anonymous,
  holds no function grant, and gets 403 even on an operation with `{}`.
- **No other authority.** The other claims are context for the handler. **`scp` grants
  nothing even though the FAT carries it**, and neither do `scope` or `scopes`.

### 5.2 Credentials a function does not accept

A generated function verifies nothing but the FAT in `Authorization: Bearer`. It never sees
an API token: the host strips the `X-API-TOKEN` cookie and header and the `api_token` query
parameter from every proxied request, because an API token is a host-audience credential the
function could replay as the caller.

API tokens are still honored, by the **host** (the PAT bridge), which resolves the token's
subject and mints a FAT that the function authorizes like any other:
- **Sent as `Authorization: Bearer`:** bridged on every secured function.
- **Sent in the `X-API-TOKEN` cookie or header or the `api_token` query:** bridged only where
  the spec declares the matching `apiKey*` alternative (§6.2).

(kdex-tech/fngogen#18, kdex-tech/host-manager#331.)

## 6. Requests

### 6.1 Routing

- **Paths.** The function receives the **full** request path, including `basePath`. The
  host does not strip it for image-backed functions; it does for `spec.backend` Services,
  which are out of scope here. The query string is forwarded as Go's `net/http` parsed it,
  less the `api_token` parameter: pairs Go cannot parse (a `;`, an invalid escape) are
  dropped, so it is not forwarded byte-for-byte.
- **Host header.** `Host` is the function's Knative host.
- **Proxy headers.** The host sets `X-Kdex-Forwarded: true` and the `X-Forwarded-*` chain.
  It strips every cookie and the `X-API-TOKEN` header.
- **Routing table.** Only operations in `spec.api` reach the function. An undeclared path
  under `basePath` is answered 404, and an undeclared method on a declared path 405, by the
  host.
- **`internal: true` functions** are not routed by the host at all. In-cluster callers
  reach them at `AUDIENCE` with a `client_credentials` token (§8). An internal function is
  never a token-exchange target.

### 6.2 Authorization: host gate then function check

Before proxying, the host's gate:
1. requires the **function grant**, `functions:<basePath>:read`, on every request whatever
   the method;
2. binds placeholders (§6.3);
3. verifies the operation's requirements.

The function MUST still verify, because `internal` functions and token-exchange or
`client_credentials` callers reach it without the proxy (§8). The function makes the same
decision as the gate, except that it cannot tell API-key (PAT-bridge) callers apart: it
checks `oauth2` exactly like `bearer` and drops `apiKey*` alternatives (table below). So an
operation declaring only `oauth2` admits, at the function, a FAT holding its entitlements
that the gate would have refused had it come through the proxy.

**What each scheme means** (kdex-tech/fngogen#25):

| Scheme in an alternative | Host gate | Function |
|---|---|---|
| `bearer` | checks the strings against the caller's entitlements | checks the strings against the FAT's `entitlements` |
| `oauth2` | the same strings, satisfiable only by API-key (PAT-bridge) callers; also publishes RFC 9728 metadata | exactly like `bearer` |
| `apiKeyCookie` / `apiKeyHeader` / `apiKeyQuery` | a marker, "this function accepts API keys", that turns on the PAT bridge; an alternative holding one is never satisfied at the gate | the alternative is dropped |
| `oidc` / `openIdConnect` | — | — (refused at admission and generation) |

**Admission** (nexus-manager) **and generation both refuse**, naming the operation and the
alternative:
- any `oidc` or `openIdConnect` scheme;
- any scheme name outside `bearer`, `oauth2`, `apiKeyCookie`, `apiKeyHeader`,
  `apiKeyQuery` (e.g. `Bearer`, `basic`, a typo);
- an operation whose every alternative holds an `apiKey*` scheme (and no `{}`);
- an alternative that mixes an `apiKey*` scheme with `bearer` or `oauth2`.

Declare API keys as their own alternatives:
`[{bearer: [x]}, {apiKeyHeader: [x]}]`. Prefer `apiKeyHeader` to `apiKeyQuery`: a token in
the query string lands in access logs (host, ingress, proxies) and in `Referer` headers. The
host strips `api_token` before forwarding, so the function itself never sees it.

**The function's decision**, for an operation that verifies a token:

1. **The token.** It must be valid (§5.1), else 401.
2. **The function grant.** It is checked once, before the alternatives, and matched as the
   gate matches it:
   - `functions:read`, `functions:*:read` and `functions:<basePath>:all` all hold it;
     `functions:<basePath>:write` does not.
   - A token holding entitlements but not the grant gets 403, even on an operation that
     also has `{}`.
   - A token holding **no** entitlement is the gate's anonymous caller: it passes the
     gate on the host's anonymous set, which the function does not have. It satisfies
     only `{}` (admitted as anonymous there) and gets 403 elsewhere.
3. **The alternatives.** An operation's `security` is a list of **alternatives**, OR'd and
   never merged. A non-empty alternative (after dropping `apiKey*` ones) is satisfied when
   the FAT's `entitlements` hold **every** requirement string it lists across its `bearer`
   and `oauth2` schemes, bound first (§6.3).
   - `{bearer: []}` needs a token holding at least one entitlement, as at the gate.
   - Verification uses the `kdex-tech/entitlements` checker for the function's language
     (`entitlements/SPEC.md`, v0.7.0 or later).
4. **Anonymous access must be declared.**
   - `security: []` or `security: [{}]`: the operation verifies no token. Any token
     presented is ignored, and the call is anonymous.
   - `[{}, {...}]`: optional auth. No token: admitted as anonymous. A valid token with the
     grant that satisfies no other alternative: admitted through `{}`, signed in but not
     entitled. An invalid token: still 401.

Handlers can tell these cases apart: claims of a token that **admitted** the call (entitled)
are separate from claims of any token that merely **verified** (signed in). In Go these are
`UserContextKey` and `VerifiedTokenContextKey`. Never authorize on the verified-only claims.

### 6.3 Placeholder binding

A requirement such as `stores:{store}:read` names a placeholder. The function MUST bind it
exactly as the host gate does:

1. If the operation declares `x-entitlement-binding`, each declared placeholder takes the
   **first non-empty** value along its source chain (`path` → path parameter, `query` →
   query parameter, `header` → header). Values are used **raw**, without trimming.
2. Any other placeholder takes the same-named path parameter.
3. A **malformed** declaration (not an object, an empty chain, `in` other than
   path/query/header, an empty `name`) binds **nothing**, including path parameters.
4. A placeholder left unbound MUST fail closed (the request is refused). It MUST NOT
   be verified as a literal, because a held wildcard would match it.

Generators SHOULD warn at generation time about a malformed declaration.

## 7. Responses

### 7.1 Status codes

Security failures get exactly these answers, whatever the operation's own `responses`
declare (an author's error handler or shared `default` response MUST NOT override them):

| Request | Answer |
|---|---|
| No token where one is required, or an invalid or expired token | 401 `{"error_message":"unauthorized"}` |
| A valid token holding entitlements but not the function grant | 403 `{"error_message":"forbidden"}` |
| A valid token that satisfies none of the operation's alternatives (no `{}`) | 403 `{"error_message":"forbidden"}` |
| A token, while the host's JWKS has not loaded | 503 with `Retry-After` (1–30s) |

- **Why a 401 was refused** goes to the function's log, not the body.
- **401 vs 403.** Clients re-authenticate on 401; on 403 re-authenticating won't help.
- **External callers.** The host's own denial contract is authoritative for them
  (host-manager `docs/superpowers/specs/2026-08-28-denial-contract-design.md`).

Otherwise the function returns the codes its `spec.api` declares.

### 7.2 Cookies and grant invalidation

- **Cookies.** `Set-Cookie` headers have their `Domain` attribute removed by the host, so
  cookies bind to the host the user visited.
- **Grant invalidation.** A function annotated `kdex.dev/invalidates-grants-on-write: "true"`
  invalidates every browser session's cached grants whenever it returns a 2xx to a
  non-GET/HEAD/OPTIONS request.

### 7.3 Streaming

An operation whose response media type is `text/event-stream` MUST be served so that each
event is flushed as it is written. The handler MUST stop when the client disconnects or
the function starts draining (§3). In Go, flush and hijack through
`http.NewResponseController(w)`, not by type-asserting the writer.

## 8. Calling other functions

Two paths mint a token addressed to a function without the proxy. Both name the target by
**`resource` = its `basePath`** (or issuer + `basePath`), and the host maps that to the
target's current `AUDIENCE`.
- **Never the URL.** A caller MUST NOT hard-code the target's address. A `basePath` is
  stable, the address is not (it changes with the namespace or, locally, on every restart).
- **Same checks either way.** Both mints check the target's function grant against the
  token's entitlements, as the gate would, and refuse what the gate would refuse (§6.2).

**Token exchange (function to function).** A handler holding a caller's FAT exchanges it
(RFC 8693) by POSTing to `ISSUER + "/-/token"` (`application/x-www-form-urlencoded`), with
no client credentials:

```
grant_type=urn:ietf:params:oauth:grant-type:token-exchange
subject_token=<inbound FAT>
subject_token_type=urn:ietf:params:oauth:token-type:access_token
resource=<target basePath>
```

- **The answer.** A 200 carries `access_token` (a FAT for the target, with the caller's
  re-resolved entitlements and a nested `act` chain) and `expires_in`. The token never
  outlives the source FAT.
- **What is refused:**
  - an unknown resource, a missing grant, a caller outside the target's allowlist, or an
    `internal` target, all with the same `400 invalid_target`, so a refusal reveals no
    function;
  - a `subject_token` that is not a FAT this host issued and can exchange, all with
    `400 invalid_request` ("invalid subject_token"):
    - not signed by this host, not issued by `ISSUER`, without `exp`, or expired;
    - without a `sub`;
    - marked `kdx_attenuated` (minted for a capability or another credential narrower than
      its subject);
    - minted by `client_credentials` (it carries `grant_type`);
    - an audience that is not exactly one function: absent, several, or the host's own (a
      browser session or OAuth client token);
    - an `act` chain that is malformed, or already as deep as an exchange may extend;
    - a credential current host configuration vetoes (e.g. its client since removed, or
      issued before the client's last removal or re-add);
    - issued at or before its subject's revocation on this host.
- **The target's allowlist.** A target's `spec.tokenExchange.from` limits which functions,
  in its namespace, may exchange into it:
  - unset: any function may;
  - `{}` or `from: []`: none may;
  - a listed function that isn't Ready admits nothing.

  The host knows the caller only by its FAT's audience, so functions sharing one backend
  Service share an allowlist entry.
- **Generator support.** Generated servers SHOULD expose the raw inbound token to handlers
  and SHOULD ship an exchange helper (reference: fngogen `runtime/kdexauth`).

**Direct in-cluster calls** with no inbound FAT (troubleshooting, load tests, one service
calling another) use a confidential client whose `allowed-resources` names the target's
`basePath`:

```
POST ISSUER/-/token
grant_type=client_credentials&resource=<target basePath>
```

This yields a JWT with `aud` = the target's address and the **client's own** role-resolved
`entitlements`, which the target authorizes like any FAT. The client therefore needs the
target's function grant. `tokenExchange.from` does not apply here, and `internal` targets
are reachable. A token issued for the host's own audience is not accepted by the target
(its `aud` is not the target's), and a call with no token gets whatever the target's
`spec.api` answers an anonymous caller.

## 9. Generator requirements

These requirements make "fill in the stubs" the whole authoring task, and keep stubs tied
to `spec.api`.

1. **Input.** Exactly the one-off document of §2.1, and nothing else.
2. **One stub per operation.** The generator emits an interface (or the language's
   equivalent) with exactly one method per `operationId`. Parameter and result types come
   from the document's schemas.
3. **Generated vs. authored files.**
   - All security (§5, §6), binding (§6.3), routing, validation and lifecycle (§3) code
     goes in files the generator **overwrites** on every run.
   - Author code lives only in files the generator **never overwrites**: the operation
     implementation, plus optional seams for server options and middleware.
4. **Drift is a compile error.** After a regeneration that adds, removes or retypes an
   operation, the author's implementation MUST fail to build until it matches. Go does this
   with `var _ api.Handler = (*customHandler)(nil)`; TypeScript with a typed
   `const service: Service`.
5. **Default stubs.** A fresh scaffold MUST build and run, with every operation returning
   "not implemented" (501). Stubs MUST NOT print claims.
6. **Pinned toolchain, offline.** The output depends only on the generator version and the
   input document. Generators MUST NOT resolve floating versions (`@latest`) and SHOULD
   generate offline. The function's runtime libraries are the versions the generator was
   built with (kdex-tech/fngogen#16, #20).
7. **Fail closed at generation.** A generation that would not build, or that declares
   security §6.2 refuses, fails. So does an author seam that would replace the generated
   security error handling.
8. **Build metadata.** The generator emits what a CNB/kpack build needs (`project.toml`)
   and SHOULD also emit a plain container build path, so the same tree builds on a laptop.
9. **Wrap, don't replace.** Seams that let authors customise the server MUST NOT be able to
   silently drop the security or binding wrappers, or MUST fail closed when they do.
10. **Conformance.** Every backend MUST pass the conformance suite (§11) once it ships.

### 9.1 *Proposed:* tying the image to its contract

Today nothing checks that a deployed image was generated from the `spec.api` it is
deployed with. Proposed:

- **Embed the hash.** The generator embeds `sha256(canonical JSON of the one-off document)`
  in the image, as a label `dev.kdex.function.api-hash` and in the env or binary.
- **Check at deploy.** host-manager compares it with the same hash it already computes
  (`kdex.dev/codegen-input-api-hash`) before deploying, and reports a condition on mismatch.

## 10. Known gaps and open questions

1. **Logs and metrics.** No defined log format, trace propagation or metrics endpoint.
2. **Readiness.** No readiness endpoint. A function whose JWKS hasn't loaded is routed and
   answers 503 to token-bearing calls (§3), rather than being held out of rotation.
3. **Key rotation and revocation are not instant.** A function learns of a host key change
   only on a successful JWKS refresh (periodic, or on an unknown `kid`, §3), and keeps its
   last loaded keys until then. A just-rotated key can get 401 for up to a minute (the
   unknown-`kid` fetch limit).
4. **`basePath` changes.** The function reads `FUNCTION_BASEPATH` at startup. Until its next
   redeploy, it and the gate (which reads the live value) can disagree on the function grant.

Resolved since v0.1, for the record:
- the `scopes` claim and the PAT audience at the function (FAT-only, kdex-tech/fngogen#18);
- bypass paths skipping the function grant: both mints check it (host-manager#332) and so
  do generated functions (fngogen#34);
- the target-audience question for exchange: `resource` is the `basePath` (§8).

## 11. Conformance

The **executable** form of §3 and §5–§7 is fngogen's HTTP-level conformance suite. It
arrives with the next fngogen release; fngogen v0.9.0 does not ship it, so the pointers
below (`conformance/`, `make conformance`, fngogen `docs/conformance.md`) resolve only from
that release on.
- **What it does.** One probe matrix, written as data (`conformance/cases/*.json`), runs
  against a generated function server over HTTP for every language backend. A behaviour
  difference fails CI.
- **What it covers:**
  - security alternatives, `{}` / `[]`, the apiKey and oauth2 mirrors, the function grant;
  - 401/403/503 and their bodies, placeholder binding;
  - JWKS loading, rotation and hardening, clock skew, blank `sub`;
  - that no claim value or token reaches the logs.
- **This spec and the suite.** Where they disagree, the suite reflects what ships, and the
  disagreement is a bug in one of them.

Backend status (2026-12-29):

| Backend | Status |
|---|---|
| Go (fngogen v0.9.x) | no suite to run yet; the suite arrives with the next fngogen release |
| nodejs | fnnodejsgen 0.2.0 predates 0.8.0 and the function grant. It is being ported into fngen as a backend over the shared core (kdex-tech/fngogen#33 phase 3), where it joins the suite. |
