# API Reference

## Packages
- [kdex.dev/v1alpha1](#kdexdevv1alpha1)


## kdex.dev/v1alpha1

Package v1alpha1 contains API Schema definitions for the  v1alpha1 API group.

### Resource Types
- [KDexApp](#kdexapp)
- [KDexAppList](#kdexapplist)
- [KDexClusterApp](#kdexclusterapp)
- [KDexClusterAppList](#kdexclusterapplist)
- [KDexClusterFaaSAdaptor](#kdexclusterfaasadaptor)
- [KDexClusterFaaSAdaptorList](#kdexclusterfaasadaptorlist)
- [KDexClusterPageArchetype](#kdexclusterpagearchetype)
- [KDexClusterPageArchetypeList](#kdexclusterpagearchetypelist)
- [KDexClusterPageFooter](#kdexclusterpagefooter)
- [KDexClusterPageFooterList](#kdexclusterpagefooterlist)
- [KDexClusterPageHeader](#kdexclusterpageheader)
- [KDexClusterPageHeaderList](#kdexclusterpageheaderlist)
- [KDexClusterPageNavigation](#kdexclusterpagenavigation)
- [KDexClusterPageNavigationList](#kdexclusterpagenavigationlist)
- [KDexClusterScriptLibrary](#kdexclusterscriptlibrary)
- [KDexClusterScriptLibraryList](#kdexclusterscriptlibrarylist)
- [KDexClusterTheme](#kdexclustertheme)
- [KDexClusterThemeList](#kdexclusterthemelist)
- [KDexClusterTranslation](#kdexclustertranslation)
- [KDexClusterTranslationList](#kdexclustertranslationlist)
- [KDexClusterUtilityPage](#kdexclusterutilitypage)
- [KDexClusterUtilityPageList](#kdexclusterutilitypagelist)
- [KDexFaaSAdaptor](#kdexfaasadaptor)
- [KDexFaaSAdaptorList](#kdexfaasadaptorlist)
- [KDexFunction](#kdexfunction)
- [KDexFunctionList](#kdexfunctionlist)
- [KDexHost](#kdexhost)
- [KDexHostExtension](#kdexhostextension)
- [KDexHostExtensionList](#kdexhostextensionlist)
- [KDexHostList](#kdexhostlist)
- [KDexInternalHost](#kdexinternalhost)
- [KDexInternalHostList](#kdexinternalhostlist)
- [KDexInternalPackageReferences](#kdexinternalpackagereferences)
- [KDexInternalPackageReferencesList](#kdexinternalpackagereferenceslist)
- [KDexInternalTranslation](#kdexinternaltranslation)
- [KDexInternalTranslationList](#kdexinternaltranslationlist)
- [KDexInternalUtilityPage](#kdexinternalutilitypage)
- [KDexInternalUtilityPageList](#kdexinternalutilitypagelist)
- [KDexPage](#kdexpage)
- [KDexPageArchetype](#kdexpagearchetype)
- [KDexPageArchetypeList](#kdexpagearchetypelist)
- [KDexPageFooter](#kdexpagefooter)
- [KDexPageFooterList](#kdexpagefooterlist)
- [KDexPageHeader](#kdexpageheader)
- [KDexPageHeaderList](#kdexpageheaderlist)
- [KDexPageList](#kdexpagelist)
- [KDexPageNavigation](#kdexpagenavigation)
- [KDexPageNavigationList](#kdexpagenavigationlist)
- [KDexRole](#kdexrole)
- [KDexRoleBinding](#kdexrolebinding)
- [KDexRoleBindingList](#kdexrolebindinglist)
- [KDexRoleList](#kdexrolelist)
- [KDexScriptLibrary](#kdexscriptlibrary)
- [KDexScriptLibraryList](#kdexscriptlibrarylist)
- [KDexTheme](#kdextheme)
- [KDexThemeList](#kdexthemelist)
- [KDexTranslation](#kdextranslation)
- [KDexTranslationList](#kdextranslationlist)
- [KDexUtilityPage](#kdexutilitypage)
- [KDexUtilityPageList](#kdexutilitypagelist)



#### API







_Appears in:_
- [KDexFunctionSpec](#kdexfunctionspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `basePath` _string_ | basePath is the base URL path for the function: 2 to 8 path segments, each<br />starting with a word character ([0-9A-Za-z_]) and otherwise made up of word<br />characters or hyphens. It must match ^(/\w[\w-]*)\{2,8\}$ and be at most 64<br />characters (e.g., /v1/users, /api/v1/vector_stores, /v1/credential-check).<br />The pattern is anchored at BOTH ends deliberately. host-manager interpolates<br />this value into the RFC 9728 resource_metadata parameter of a WWW-Authenticate<br />header, which is an HTTP quoted-string; when the pattern was anchored only at<br />the start, an author could smuggle a quote through it and inject a second<br />resource_metadata parameter pointing an RFC 9728 client at an attacker-run<br />authorization server. Requiring every segment to begin with a word character<br />additionally keeps the host's reserved /-/ route prefix unauthorable. |  | MaxLength: 64 <br />Pattern: `^(/\w[\w-]*)\{2,8\}$` <br />Required: \{\} <br /> |
| `paths` _object (keys:string, values:[PathItem](#pathitem))_ | paths is a map of paths that exist below the basePath. All keys of the map must be paths prefixed by .spec.api.basePath.<br />host-manager serves only declared paths; any other path under basePath<br />answers 404. Each key is a Go ServeMux pattern. A key may end in a trailing<br />catch-all segment \{name...\} (e.g., /api/v1/notes/\{rest...\}) to declare a<br />subtree: it routes the subtree root (/api/v1/notes) and every path beneath<br />it under its own operations' security. The catch-all is a path remainder<br />and is never an entitlement binding target. A key without a catch-all<br />matches exactly: /api/v1/notes does not match /api/v1/notes/ or anything<br />deeper. A key that is not a valid pattern, or that conflicts with another<br />key, leaves the function unrouted.<br />At most 32 paths. Each path adds its full operations to the object, and<br />client-side apply copies the whole manifest into the<br />kubectl.kubernetes.io/last-applied-configuration annotation, which counts<br />against the 256 KiB annotation limit. Deliver large spec.api functions<br />with server-side apply. |  | MaxProperties: 32 <br />MinProperties: 1 <br />Required: \{\} <br /> |
| `schemas` _object (keys:string, values:[RawExtension](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#rawextension-runtime-pkg))_ | schemas is a map of reusable OpenAPI schema objects, referenced from operation<br />definitions as "#/components/schemas/<name>". |  | MaxProperties: 10 <br />Optional: \{\} <br /> |


#### APIToken



APIToken is the per-host configuration for PASETO API tokens. It enables
white-labelling: the host's minted API tokens carry a brand-specific prefix
in place of the PASETO "v4.public." protocol header, so distinct domains
hosted by the same K-CNAS deployment present clearly separated, branded
tokens. The prefix is a transport-only substitution applied outside the
cryptographic envelope (the original header is restored before verification),
so it never affects the signature. Verifiers (functions bound to the host)
receive the prefix via host-injected metadata to reconstruct the header.



_Appears in:_
- [Auth](#auth)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `tokenPrefix` _string_ | tokenPrefix replaces the PASETO "v4.public." header on this host's minted<br />API tokens with the given brand prefix (e.g. "acme_pat_"). When empty,<br />tokens are emitted as bare "v4.public." PASETO strings (no prefixing).<br />The pattern forbids "." and whitespace so the prefix can never collide<br />with the header it replaces. |  | MaxLength: 32 <br />Optional: \{\} <br />Pattern: `^[A-Za-z0-9_-]+$` <br /> |
| `maxTTL` _string_ | maxTTL is the longest lifetime this host mints an API token for, as a Go<br />duration (e.g. "2160h"). It bounds every mint path: self-mint,<br />impersonation, and the MCP token exchange. A mint request whose ttl<br />exceeds it is refused with a 400 naming the maximum (it is never<br />silently shortened), and a request with no ttl gets the 24h default<br />capped at this maximum. The value is published as max_ttl in<br />/.well-known/pks.json. When unset, mint lifetimes are unbounded. |  | MaxLength: 32 <br />Optional: \{\} <br /> |


#### Asset





_Validation:_
- ExactlyOneOf: [linkHref metaId style]

_Appears in:_
- [Assets](#assets)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `attributes` _object (keys:string, values:string)_ | attributes are key/value pairs that will be added to the element as attributes when rendered. |  | MaxProperties: 10 <br />Optional: \{\} <br /> |
| `linkHref` _string_ | linkHref is the content of a `<link>` href attribute. The URL may be absolute with protocol and host or it must be prefixed by the IngressPath of the Backend. |  | Optional: \{\} <br /> |
| `metaId` _string_ | metaId is required just for semantics of CRD field validation. |  | Optional: \{\} <br /> |
| `style` _string_ | style is the text content to be added into a `<style>` element when rendered. |  | Optional: \{\} <br /> |


#### Assets

_Underlying type:_ _[Asset](#asset)_



_Validation:_
- ExactlyOneOf: [linkHref metaId style]
- MaxItems: 32

_Appears in:_
- [KDexHostSpec](#kdexhostspec)
- [KDexInternalHostSpec](#kdexinternalhostspec)
- [KDexThemeSpec](#kdexthemespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `attributes` _object (keys:string, values:string)_ | attributes are key/value pairs that will be added to the element as attributes when rendered. |  | MaxProperties: 10 <br />Optional: \{\} <br /> |
| `linkHref` _string_ | linkHref is the content of a `<link>` href attribute. The URL may be absolute with protocol and host or it must be prefixed by the IngressPath of the Backend. |  | Optional: \{\} <br /> |
| `metaId` _string_ | metaId is required just for semantics of CRD field validation. |  | Optional: \{\} <br /> |
| `style` _string_ | style is the text content to be added into a `<style>` element when rendered. |  | Optional: \{\} <br /> |


#### Auth







_Appears in:_
- [KDexHostSpec](#kdexhostspec)
- [KDexInternalHostSpec](#kdexinternalhostspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `anonymousEntitlements` _string array_ | anonymousEntitlements is an array of entitlements granted in anonymous (not logged in) access scenarios.<br />In the spirit of least privilege security no entitlements are granted by default. However, in order to make<br />a host's pages generally accessible the scope `page:read` should be granted. |  | Optional: \{\} <br /> |
| `apiToken` _[APIToken](#apitoken)_ | apiToken is the configuration for this host's PASETO API tokens. |  | Optional: \{\} <br /> |
| `dynamicClientRegistration` _[DynamicClientRegistration](#dynamicclientregistration)_ | dynamicClientRegistration enables RFC 7591 OAuth 2.0 Dynamic Client<br />Registration for this host (the /-/oauth/register endpoint and the<br />registration_endpoint advertisement in the authorization-server<br />metadata). When nil or enabled=false, DCR is OFF and the endpoint<br />returns 404 — existing hosts are unaffected. Required for zero-touch<br />MCP-client onboarding. |  | Optional: \{\} <br /> |
| `mintToken` _[MintToken](#minttoken)_ | mintToken configures the mint_token MCP capability. Nil/absent ⇒ off. |  | Optional: \{\} <br /> |
| `autoExtendSession` _boolean_ | autoExtendSession should be set to true if the refresh token auto extension should be enabled. | true | Optional: \{\} <br /> |
| `claimMappings` _MappingRule array_ | claimMappings is an array of CEL expressions for extracting custom claims from<br />identity sources and mapping the results onto the Primary Access Token (PAT).<br />This is used to map OIDC claims but can also be used with external data<br />sources like LDAP or others via identity integration.<br />Rules apply in order and each sees earlier rules' output in `self`. A<br />rule whose target already holds a list ACCUMULATES by default: its list<br />result is unioned onto the existing list (existing items first, then new<br />items not already present), so a rule such as `self.extra_grants`<br />targeting `entitlements` adds to the static grants rather than replacing<br />them, and restating `self.entitlements` is harmless. Values already at<br />the target, including claims asserted by the identity provider, stay.<br />Scalars and maps replace. Set `merge: Replace` on a rule meant to<br />filter, transform, normalise or override a list already at its own<br />target.<br />A rule may not target a reserved claim (sub, iss, aud, exp, nbf, iat,<br />jti, scope, scp, act, grant_type, auth_method, idp, knd, pat_bridge,<br />kdx_cap, client_id, kdx_attenuated, kdx_grants_withheld, or any path<br />beneath them): the host decides those. |  | MaxItems: 16 <br />Optional: \{\} <br />items:XValidation: \{!['sub','iss','aud','exp','nbf','iat','jti','scope','scp','act','grant_type','auth_method','idp','knd','pat_bridge','kdx_cap','client_id','kdx_attenuated','kdx_grants_withheld'].exists(c, self.targetPropPath == c \|\| self.targetPropPath.startsWith(c + '.')) a claimMapping must not target a reserved token claim    <nil>\} <br /> |
| `defaultLandingPaths` _string array_ | defaultLandingPaths is an ordered list of page basePaths a caller is<br />redirected to after the page gate denies the page they requested — for<br />example a gated `/` after login when the caller lacks access to it. The<br />first entry the caller is entitled to render wins, checked exactly like<br />the page gate; entries the caller cannot reach, or that name no page, are<br />skipped. When the list is empty/unset or nothing matches, the host falls<br />back to the first authorized page in navigation order. Entries are<br />canonical basePaths ("/dashboard"); the language prefix is applied<br />automatically at redirect time. |  | MaxItems: 16 <br />Optional: \{\} <br />items:MaxLength: 512 <br />items:Pattern: `^/.*` <br />items:XValidation: \{!self.startsWith('/-/') defaultLandingPaths entries must not be under the reserved /-/ prefix    <nil>\} <br /> |
| `jwt` _[JWT](#jwt)_ | jwt is the configuation for JWT token support. |  | Optional: \{\} <br /> |
| `maxSessionAge` _string_ | maxSessionAge enforce a "hard" expiration of the session. This prevents a session from being maintained indefinitely. | 24h | Optional: \{\} <br /> |
| `oidcProvider` _[OIDCProvider](#oidcprovider)_ | oidcProvider is the configuration for an optional OIDC provider. |  | Optional: \{\} <br /> |
| `refreshTokenTTL` _string_ | refreshTokenTTL indicates the maximum period of inactivity. If a user is inactive for longer than this they must re-authenticate. | 12h | Optional: \{\} <br /> |


#### Backend



Backend defines a deployment for serving resources specific to the refer.



_Appears in:_
- [KDexAppSpec](#kdexappspec)
- [KDexHostSpec](#kdexhostspec)
- [KDexInternalHostSpec](#kdexinternalhostspec)
- [KDexScriptLibrarySpec](#kdexscriptlibraryspec)
- [KDexThemeSpec](#kdexthemespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `ingressPath` _string_ | ingressPath is a prefix beginning with '/-/' plus additional characters. This indicates where in the Ingress/HTTPRoute the Backend will be mounted.<br />This value is determined by the implementation that embeds the Backend and cannot be changed. |  | Optional: \{\} <br />Pattern: `^/-/.+` <br /> |
| `env` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#envvar-v1-core) array_ | env is an optional list of environment variables to set in the container. |  | Optional: \{\} <br /> |
| `replicas` _integer_ | replicas is the number of desired pods. This is a pointer to distinguish between explicit<br />zero and not specified. Defaults to 1. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#resourcerequirements-v1-core)_ | resources defines the compute resources required by the container.<br />More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/ |  | Optional: \{\} <br /> |
| `serverImage` _string_ | serverImage is the name of Backend image.<br />More info: https://kubernetes.io/docs/concepts/containers/images |  | MinLength: 5 <br />Optional: \{\} <br /> |
| `serverImagePullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#pullpolicy-v1-core)_ | Policy for pulling the Backend server image. Possible values are:<br />Always: the kubelet always attempts to pull the reference. Container creation will fail If the pull fails.<br />Never: the kubelet never pulls the reference and only uses a local image or artifact. Container creation will fail if the reference isn't present.<br />IfNotPresent: the kubelet pulls if the reference isn't already present on disk. Container creation will fail if the reference isn't present and the pull fails.<br />Defaults to Always if :latest tag is specified, or IfNotPresent otherwise. |  | Optional: \{\} <br /> |
| `staticImage` _string_ | staticImage is the name of an OCI image that contains static resources that will be served by the Backend. This may not apply if the serverImage is set to a custom implementation.<br />More info: https://kubernetes.io/docs/concepts/containers/images |  | MinLength: 5 <br />Optional: \{\} <br /> |
| `staticImagePullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#pullpolicy-v1-core)_ | Policy for pulling the OCI theme image. Possible values are:<br />Always: the kubelet always attempts to pull the reference. Container creation will fail If the pull fails.<br />Never: the kubelet never pulls the reference and only uses a local image or artifact. Container creation will fail if the reference isn't present.<br />IfNotPresent: the kubelet pulls if the reference isn't already present on disk. Container creation will fail if the reference isn't present and the pull fails.<br />Defaults to Always if :latest tag is specified, or IfNotPresent otherwise. |  | Optional: \{\} <br /> |


#### BuildCache



BuildCache configures the kpack build cache PVC for a Builder.



_Appears in:_
- [Builder](#builder)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `volumeSize` _[Quantity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#quantity-resource-api)_ | volumeSize is the requested PVC size for the kpack build cache.<br />Forwarded onto the kpack.io/Image's spec.cache.volume.size. | 10Gi | Required: \{\} <br /> |


#### Builder







_Appears in:_
- [KDexFaaSAdaptorSpec](#kdexfaasadaptorspec)
- [Source](#source)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `builderRef` _[KDexObjectReference](#kdexobjectreference)_ | builderRef is a reference to the kpack.io/v1alpha2/Builder or kpack.io/v1alpha2/ClusterBuilder to use for building the image. |  | Required: \{\} <br /> |
| `env` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#envvar-v1-core) array_ | env is the environment variables to set in the builder. |  | Optional: \{\} <br /> |
| `languages` _string array_ | Languages is a list of languages that this builder supports. |  | MinItems: 1 <br />Required: \{\} <br /> |
| `name` _string_ | Name is the builder name (e.g., tiny, base, full). |  | Required: \{\} <br /> |
| `serviceAccountName` _string_ | serviceAccountName is the name of the service account to use for building the image. |  | Optional: \{\} <br /> |
| `tolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#toleration-v1-core) array_ | tolerations are forwarded onto the kpack.io/Image's<br />spec.build.tolerations, which kpack passes onto the per-build<br />Pod. Use to land BUILD pods on a tainted node pool, e.g. a<br />GKE Spot pool that auto-applies cloud.google.com/gke-spot=true:NoSchedule. |  | Optional: \{\} <br /> |
| `nodeSelector` _object (keys:string, values:string)_ | nodeSelector is forwarded onto the kpack.io/Image's<br />spec.build.nodeSelector. Use to pin BUILD pods to a specific<br />node pool when more than one pool can satisfy the build's<br />architecture requirement. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#resourcerequirements-v1-core)_ | resources are forwarded onto the kpack.io/Image's<br />spec.build.resources. Use to cap or guarantee CPU/memory for<br />the BUILD pod; especially relevant for compile-heavy languages<br />(Go, Rust) whose link/compile steps can exceed the default<br />best-effort QoS budget and trigger node-level OOM kills. |  | Optional: \{\} <br /> |
| `cache` _[BuildCache](#buildcache)_ | cache configures the kpack build cache PVC sized per Builder.<br />Forwarded onto the kpack.io/Image's spec.cache.volume.size.<br />kpack's own default when this field is unset on the Image is "2G",<br />which is too small for typical Go/Rust dep trees; host-manager<br />falls back to "10Gi" when this field is nil so that the default<br />is reasonable without per-function tuning. The PVC's StorageClass<br />is the cluster default. Once a PVC is provisioned at a given size,<br />k8s forbids shrinking it (the kpack controller will error out<br />every reconcile until the field is bumped back up or the PVC is<br />deleted); bump this value up freely, never down. |  | Optional: \{\} <br /> |


#### CompanionChart



CompanionChart defines a companion Helm chart to be deployed with the host.



_Appears in:_
- [HelmConfig](#helmconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `chart` _string_ | chart is the name of the Helm chart. |  | MinLength: 5 <br />Required: \{\} <br /> |
| `name` _string_ | name is the name of the Helm release: a lowercase DNS subdomain of at<br />most 53 characters, as Helm requires. A name that matches a KDexHost<br />in the namespace, whose own release has that name, is refused when the<br />host is reconciled. |  | MaxLength: 53 <br />MinLength: 5 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$` <br />Required: \{\} <br /> |
| `repository` _string_ | repository is the URL of the Helm repository. |  | Optional: \{\} <br /> |
| `values` _string_ | values is the inline YAML values for the Helm chart. |  | Optional: \{\} <br /> |
| `version` _string_ | version is the version of the Helm chart. |  | Optional: \{\} <br /> |








#### ContactInfo



ContactInfo defines contact details.



_Appears in:_
- [KDexFunctionMetadata](#kdexfunctionmetadata)
- [KDexPageSpec](#kdexpagespec)
- [Metadata](#metadata)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name of the contact. |  | Optional: \{\} <br /> |
| `email` _string_ | Email of the contact. |  | Optional: \{\} <br /> |


#### ContentEntry





_Validation:_
- ExactlyOneOf: [appRef rawHTML]

_Appears in:_
- [KDexInternalUtilityPageSpec](#kdexinternalutilitypagespec)
- [KDexPageSpec](#kdexpagespec)
- [KDexUtilityPageSpec](#kdexutilitypagespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `slot` _string_ | slot is the unique name to which this entry will be bound. |  | Required: \{\} <br /> |
| `appRef` _[KDexObjectReference](#kdexobjectreference)_ | appRef is a reference to the KDexApp to include in this binding. |  | Optional: \{\} <br /> |
| `customElementName` _string_ | customElementName is the name of the KDexApp custom element to render in the specified slot (if present in the template). |  | Optional: \{\} <br /> |
| `attributes` _object (keys:string, values:string)_ | attributes are key/value pairs that will be added to the custom element as attributes when rendered. |  | MaxProperties: 10 <br />Optional: \{\} <br /> |
| `rawHTML` _string_ | rawHTML is a Go HTML template (using delimiters '[[' and ']]') to be rendered in the specified slot (if present in the template). |  | Optional: \{\} <br /> |


#### ContentEntryApp







_Appears in:_
- [ContentEntry](#contententry)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `appRef` _[KDexObjectReference](#kdexobjectreference)_ | appRef is a reference to the KDexApp to include in this binding. |  | Optional: \{\} <br /> |
| `customElementName` _string_ | customElementName is the name of the KDexApp custom element to render in the specified slot (if present in the template). |  | Optional: \{\} <br /> |
| `attributes` _object (keys:string, values:string)_ | attributes are key/value pairs that will be added to the custom element as attributes when rendered. |  | MaxProperties: 10 <br />Optional: \{\} <br /> |


#### ContentEntryStatic







_Appears in:_
- [ContentEntry](#contententry)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `rawHTML` _string_ | rawHTML is a Go HTML template (using delimiters '[[' and ']]') to be rendered in the specified slot (if present in the template). |  | Optional: \{\} <br /> |


#### CustomElement



CustomElement defines a custom element exposed by a micro-frontend application.



_Appears in:_
- [KDexAppSpec](#kdexappspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name of the custom element. |  | Required: \{\} <br /> |
| `description` _string_ | description of the custom element. |  | Optional: \{\} <br /> |


#### Deployer







_Appears in:_
- [KDexFaaSAdaptorSpec](#kdexfaasadaptorspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `args` _string array_ | args is an optional array of arguments that will be passed to the generator command. |  | Optional: \{\} <br /> |
| `command` _string array_ | command is an optional array that contains the code generator command and any flags necessary. |  | Optional: \{\} <br /> |
| `image` _string_ | image is the image to use for deploying executables into a FaaS runtime. |  | Required: \{\} <br /> |
| `env` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#envvar-v1-core) array_ | env is the environment variables to set in the deployer. |  | Optional: \{\} <br /> |
| `serviceAccountName` _string_ | serviceAccountName is the name of the service account to use for deploying executables into a FaaS runtime. |  | Optional: \{\} <br /> |
| `tolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#toleration-v1-core) array_ | tolerations applied to every Knative Service runtime pod<br />spawned by this deployer. Forwarded onto the runtime pod's<br />spec.template.spec.tolerations. Use when the cluster steers<br />function workloads to a tainted pool (e.g.<br />cloud.google.com/gke-spot=true:NoSchedule,<br />kubernetes.io/arch=arm64:NoSchedule, a custom<br />component=workload taint). REPLACE semantics: when a<br />KDexFunction sets its own spec.tolerations the per-function<br />value is used; otherwise this default applies. Requires the<br />cluster to enable Knative's kubernetes.podspec-tolerations<br />feature flag. |  | Optional: \{\} <br /> |
| `nodeSelector` _object (keys:string, values:string)_ | nodeSelector applied to every Knative Service runtime pod<br />spawned by this deployer. Forwarded onto the runtime pod's<br />spec.template.spec.nodeSelector. REPLACE semantics like<br />Tolerations above. Requires the cluster to enable Knative's<br />kubernetes.podspec-nodeselector feature flag. |  | Optional: \{\} <br /> |
| `jobTolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#toleration-v1-core) array_ | jobTolerations is an optional list of tolerations applied to the<br />deployer JOB pod itself — the short-lived pod host-manager runs to<br />deploy a function's Knative Service — NOT the runtime pod. This is<br />deliberately distinct from Tolerations above, which is PAYLOAD<br />forwarded onto the Knative Service runtime pod's<br />spec.template.spec.tolerations. Use jobTolerations (with<br />jobNodeSelector) to steer the deployer Job onto a specific tainted<br />pool; without it the Job can only land on an untainted pool, so a<br />cluster that taints every pool by purpose has no lever over it.<br />Mirrors Observer.tolerations, which does the same for observer Job<br />pods. |  | Optional: \{\} <br /> |
| `jobNodeSelector` _object (keys:string, values:string)_ | jobNodeSelector is an optional map of node labels the deployer JOB<br />pod must match. Distinct from NodeSelector above (which is runtime-pod<br />payload) for the same reason jobTolerations is distinct from<br />Tolerations — see jobTolerations. Mirrors Observer.nodeSelector. |  | Optional: \{\} <br /> |


#### DynamicClientRegistration



DynamicClientRegistration is the per-host configuration for RFC 7591 OAuth
2.0 Dynamic Client Registration. Dynamically-registered clients are public
(PKCE-required, no client secret) and are persisted in the host's bundled
Valkey with a TTL rather than as Secrets, so a public /-/oauth/register
endpoint never writes cluster objects.



_Appears in:_
- [Auth](#auth)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | enabled turns on the /-/oauth/register endpoint and advertises a<br />registration_endpoint in the authorization-server metadata. | false | Optional: \{\} <br /> |
| `clientTTL` _string_ | clientTTL is how long a dynamically-registered client record lives in<br />Valkey, refreshed on each use. Go duration string. | 720h | Optional: \{\} <br /> |
| `maxClients` _integer_ | maxClients caps the number of live dynamically-registered clients per<br />host; registrations past this are rejected (TTL eviction reclaims slots). | 1000 | Minimum: 1 <br />Optional: \{\} <br /> |
| `allowedRedirectSchemes` _string array_ | allowedRedirectSchemes restricts which redirect_uri schemes are accepted<br />at registration. Two values are named POLICIES that constrain the URL's<br />structure; every other value is matched as a literal URI scheme:<br />  - "http-loopback": http, but only to a loopback host — http://127.0.0.1,<br />    http://[::1], or http://localhost (native-app loopback, RFC 8252 §7.3).<br />  - "private-use": any non-http(s) reverse-DNS/dotted scheme, e.g.<br />    com.example.app:// (RFC 8252 §7.1; a bare single-label scheme is<br />    rejected under this policy).<br />  - any other value is a literal scheme allow: "https" permits https://…,<br />    "cursor" permits cursor://… (Cursor's native callback), "vscode"<br />    permits vscode://…, and so on — no per-scheme support code needed.<br />Regardless of the list, a bare "http" literal is never honored (use<br />"http-loopback") and dangerous schemes (javascript/data/file/vbscript/blob)<br />are always rejected. When a registration carries several redirect_uris,<br />only those whose scheme is allowed are kept (the rest are dropped, per<br />RFC 7591 §3.2.1); the request fails only when none is allowed. All<br />dynamically-registered clients are public + PKCE with an exact-matched<br />redirect_uri at /authorize. | [https http-loopback] | Optional: \{\} <br /> |


#### Executable







_Appears in:_
- [FunctionOrigin](#functionorigin)
- [KDexFunctionStatus](#kdexfunctionstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `image` _string_ | image is a reference to executable artifact. In most cases this will be a Docker image. In some other cases<br />it may be an artifact native to FaaS Adaptor's target runtime. |  | Optional: \{\} <br /> |


#### FunctionBackend



FunctionBackend selects an existing backend to serve this function's API,
bypassing the FaaS build/deploy pipeline. Today only the Service variant
exists; adding new variants is additive (new enum value + new sibling
field + new XValidation pairing).



_Appears in:_
- [KDexFunctionSpec](#kdexfunctionspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[FunctionBackendType](#functionbackendtype)_ | Type discriminates which backend sibling is read. |  | Enum: [Service] <br />Required: \{\} <br /> |
| `service` _[ServiceBackend](#servicebackend)_ | Service references an existing Kubernetes Service to serve this function.<br />Required when Type is Service. |  | Optional: \{\} <br /> |


#### FunctionBackendType

_Underlying type:_ _string_

FunctionBackendType selects which backend variant is in use.

_Validation:_
- Enum: [Service]

_Appears in:_
- [FunctionBackend](#functionbackend)

| Field | Description |
| --- | --- |
| `Service` | FunctionBackendTypeService means the function is served by an existing<br />Kubernetes Service. spec.backend.service must be set.<br /> |


#### FunctionOrigin



FunctionOrigin defines the origin of the function implementation.
There are four possible ways to obtain a deployable function:
1. Executable: A pre-built container image or VM image.
2. Source: A reference to source code that will be compiled and built into a container image or VM image.
3. Generator: A configuration for a code generator that will produce source code stubs for the selected language.
4. Nothing: A code generator config will be derived from the defaults provided by the FaaS Adaptor.

_Validation:_
- AtMostOneOf: [executable generator source]

_Appears in:_
- [KDexFunctionSpec](#kdexfunctionspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `executable` _[Executable](#executable)_ | executable is a reference to a pre-built container image or VM image. |  | Optional: \{\} <br /> |
| `generator` _[Generator](#generator)_ | generator holds the values to configure and execute the code generator. |  | Optional: \{\} <br /> |
| `source` _[Source](#source)_ | source contains source code location information. |  | Optional: \{\} <br /> |


#### Generator







_Appears in:_
- [FunctionOrigin](#functionorigin)
- [KDexFaaSAdaptorSpec](#kdexfaasadaptorspec)
- [KDexFunctionStatus](#kdexfunctionstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `args` _string array_ | args is an optional array of arguments that will be passed to the generator command. |  | Optional: \{\} <br /> |
| `command` _string array_ | command is an optional array that contains the code generator command and any flags necessary. |  | Optional: \{\} <br /> |
| `entrypoint` _string_ | Entrypoint is the specific function handler/method to execute. |  | Optional: \{\} <br /> |
| `git` _[Git](#git)_ | git is the configuration for the Git repository where generated code will be committed to a branch. |  | Required: \{\} <br /> |
| `image` _string_ | image is the image containing the generator implementation; cli or scripts. |  | Required: \{\} <br /> |
| `language` _string_ | Language is the programming language of the function (e.g., go, python, nodejs). |  | Required: \{\} <br /> |
| `serviceAccountName` _string_ | serviceAccountName is the name of the service account to use for the generator job. |  | Optional: \{\} <br /> |


#### Git







_Appears in:_
- [Generator](#generator)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `functionSubDirectory` _string_ | functionSubDirectory is the optional path to a subdirectory in the repository in which generated code will be placed. | . | Optional: \{\} <br /> |
| `image` _string_ | image is the name of the container image to run for git. |  | Required: \{\} <br /> |
| `committerEmail` _string_ | committerEmail is the email address that will be used for git commits. |  | Required: \{\} <br /> |
| `committerName` _string_ | committerName is the name that will be used for git commits. |  | Required: \{\} <br /> |


#### HSTS



HSTS tunes the Strict-Transport-Security response header.



_Appears in:_
- [Routing](#routing)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `maxAge` _integer_ | maxAge in seconds. 0 sends max-age=0, which tells browsers to forget<br />the policy (the way to back one out). Unset means 31536000. |  | Maximum: 6.3072e+07 <br />Minimum: 0 <br />Optional: \{\} <br /> |
| `includeSubDomains` _boolean_ | includeSubDomains extends the policy to every subdomain. Opt-in:<br />it pins tenant subdomains of the same apex. |  | Optional: \{\} <br /> |
| `preload` _boolean_ | preload adds the preload token. The HSTS preload list requires<br />includeSubDomains and a max-age of at least 31536000. |  | Optional: \{\} <br /> |


#### HelmConfig



HelmConfig defines the Helm configuration for a host.



_Appears in:_
- [KDexHostSpec](#kdexhostspec)
- [KDexInternalHostSpec](#kdexinternalhostspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `companionCharts` _[CompanionChart](#companionchart) array_ | companionCharts is a list of companion Helm charts to be deployed with the host. |  | Optional: \{\} <br /> |
| `hostManager` _[HostManagerHelmConfig](#hostmanagerhelmconfig)_ | hostManager overrides for the kdex-host-manager chart. |  | Optional: \{\} <br /> |


#### HostManagerHelmConfig



HostManagerHelmConfig defines the overrides for the kdex-host-manager chart.



_Appears in:_
- [HelmConfig](#helmconfig)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `values` _string_ | values is the inline YAML values for the kdex-host-manager chart. |  | Optional: \{\} <br /> |
| `version` _string_ | version is the version of the kdex-host-manager chart. |  | Optional: \{\} <br /> |


#### InternalHostExtension



InternalHostExtension is one KDexHostExtension a host applies, copied into
the KDexInternalHost by nexus-manager in application order.



_Appears in:_
- [KDexInternalHostSpec](#kdexinternalhostspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the source KDexHostExtension's name. |  | Required: \{\} <br /> |
| `generation` _integer_ | generation is the source KDexHostExtension's metadata.generation. |  | Optional: \{\} <br /> |
| `weight` _integer_ | weight is the source KDexHostExtension's spec.weight. |  | Optional: \{\} <br /> |
| `claimMappings` _MappingRule array_ |  |  | MaxItems: 16 <br />Optional: \{\} <br /> |
| `anonymousEntitlements` _string array_ |  |  | MaxItems: 64 <br />Optional: \{\} <br />items:MaxLength: 256 <br /> |


#### JWT







_Appears in:_
- [Auth](#auth)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `cookieName` _string_ | cookieName is the name of the Cookie in which the JWT token will be stored. (default is "auth_token") | auth_token | Optional: \{\} <br /> |
| `tokenTTL` _string_ | tokenTTL is the length of time for which the token is valid | 1h | Optional: \{\} <br /> |


#### KDexApp



KDexApp is the Schema for the kdexapps API.

A KDexApp is the embodiment of an "Application" within the "KDex Cloud Native Application Server" model. KDexApp is
the resource developers implement to extend to user interface with a new feature. The implementations are Web
Component based and the packaging follows the NPM packaging model the contents of which are ES modules. There are no
container images to build. Merely package the application code and publish it to an NPM compatible repository,
configure the KDexApp with the necessary metadata and deploy to Kubernetes. The app can then be consumed and composed
by KDexPages to produce actual user experiences.



_Appears in:_
- [KDexAppList](#kdexapplist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexApp` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexAppSpec](#kdexappspec)_ | spec defines the desired state of KDexApp |  | Required: \{\} <br /> |


#### KDexAppList



KDexAppList contains a list of KDexApp





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexAppList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexApp](#kdexapp) array_ |  |  |  |


#### KDexAppSpec



KDexAppSpec defines the desired state of KDexApp



_Appears in:_
- [KDexApp](#kdexapp)
- [KDexClusterApp](#kdexclusterapp)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `customElements` _[CustomElement](#customelement) array_ | customElements is a list of custom elements implemented by the micro-frontend application. |  | MaxItems: 32 <br />MinItems: 1 <br /> |
| `packageReference` _[PackageReference](#packagereference)_ | packageReference specifies the name and version of an NPM package that contains the script. The package.json must describe an ES module. |  | Required: \{\} <br /> |
| `scripts` _[ScriptDef](#scriptdef) array_ | scripts is a set of script references. They may contain URLs that point to resources hosted at some public address, npm module references or they may contain tag contents. |  | ExactlyOneOf: [script scriptSrc] <br />MaxItems: 8 <br />Optional: \{\} <br /> |
| `ingressPath` _string_ | ingressPath is a prefix beginning with '/-/' plus additional characters. This indicates where in the Ingress/HTTPRoute the Backend will be mounted.<br />This value is determined by the implementation that embeds the Backend and cannot be changed. |  | Optional: \{\} <br />Pattern: `^/-/.+` <br /> |
| `env` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#envvar-v1-core) array_ | env is an optional list of environment variables to set in the container. |  | Optional: \{\} <br /> |
| `replicas` _integer_ | replicas is the number of desired pods. This is a pointer to distinguish between explicit<br />zero and not specified. Defaults to 1. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#resourcerequirements-v1-core)_ | resources defines the compute resources required by the container.<br />More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/ |  | Optional: \{\} <br /> |
| `serverImage` _string_ | serverImage is the name of Backend image.<br />More info: https://kubernetes.io/docs/concepts/containers/images |  | MinLength: 5 <br />Optional: \{\} <br /> |
| `serverImagePullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#pullpolicy-v1-core)_ | Policy for pulling the Backend server image. Possible values are:<br />Always: the kubelet always attempts to pull the reference. Container creation will fail If the pull fails.<br />Never: the kubelet never pulls the reference and only uses a local image or artifact. Container creation will fail if the reference isn't present.<br />IfNotPresent: the kubelet pulls if the reference isn't already present on disk. Container creation will fail if the reference isn't present and the pull fails.<br />Defaults to Always if :latest tag is specified, or IfNotPresent otherwise. |  | Optional: \{\} <br /> |
| `staticImage` _string_ | staticImage is the name of an OCI image that contains static resources that will be served by the Backend. This may not apply if the serverImage is set to a custom implementation.<br />More info: https://kubernetes.io/docs/concepts/containers/images |  | MinLength: 5 <br />Optional: \{\} <br /> |
| `staticImagePullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#pullpolicy-v1-core)_ | Policy for pulling the OCI theme image. Possible values are:<br />Always: the kubelet always attempts to pull the reference. Container creation will fail If the pull fails.<br />Never: the kubelet never pulls the reference and only uses a local image or artifact. Container creation will fail if the reference isn't present.<br />IfNotPresent: the kubelet pulls if the reference isn't already present on disk. Container creation will fail if the reference isn't present and the pull fails.<br />Defaults to Always if :latest tag is specified, or IfNotPresent otherwise. |  | Optional: \{\} <br /> |


#### KDexClusterApp



KDexClusterApp is the Schema for the kdexclusterapps API



_Appears in:_
- [KDexClusterAppList](#kdexclusterapplist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexClusterApp` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexAppSpec](#kdexappspec)_ | spec defines the desired state of KDexClusterApp |  | Required: \{\} <br /> |


#### KDexClusterAppList



KDexClusterAppList contains a list of KDexClusterApp





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexClusterAppList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexClusterApp](#kdexclusterapp) array_ |  |  |  |


#### KDexClusterFaaSAdaptor



KDexClusterFaaSAdaptor is the Schema for the kdexclusterfaasadaptors API



_Appears in:_
- [KDexClusterFaaSAdaptorList](#kdexclusterfaasadaptorlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexClusterFaaSAdaptor` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexFaaSAdaptorSpec](#kdexfaasadaptorspec)_ | spec defines the desired state of KDexClusterFaaSAdaptor |  | Required: \{\} <br /> |


#### KDexClusterFaaSAdaptorList



KDexClusterFaaSAdaptorList contains a list of KDexClusterFaaSAdaptor





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexClusterFaaSAdaptorList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexClusterFaaSAdaptor](#kdexclusterfaasadaptor) array_ |  |  |  |


#### KDexClusterPageArchetype



KDexClusterPageArchetype is the Schema for the kdexclusterpagearchetypes API



_Appears in:_
- [KDexClusterPageArchetypeList](#kdexclusterpagearchetypelist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexClusterPageArchetype` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexPageArchetypeSpec](#kdexpagearchetypespec)_ | spec defines the desired state of KDexClusterPageArchetype |  | Required: \{\} <br /> |


#### KDexClusterPageArchetypeList



KDexClusterPageArchetypeList contains a list of KDexClusterPageArchetype





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexClusterPageArchetypeList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexClusterPageArchetype](#kdexclusterpagearchetype) array_ |  |  |  |


#### KDexClusterPageFooter



KDexClusterPageFooter is the Schema for the kdexclusterpagefooters API



_Appears in:_
- [KDexClusterPageFooterList](#kdexclusterpagefooterlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexClusterPageFooter` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexPageFooterSpec](#kdexpagefooterspec)_ | spec defines the desired state of KDexClusterPageFooter |  | Required: \{\} <br /> |


#### KDexClusterPageFooterList



KDexClusterPageFooterList contains a list of KDexClusterPageFooter





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexClusterPageFooterList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexClusterPageFooter](#kdexclusterpagefooter) array_ |  |  |  |


#### KDexClusterPageHeader



KDexClusterPageHeader is the Schema for the kdexclusterpageheaders API



_Appears in:_
- [KDexClusterPageHeaderList](#kdexclusterpageheaderlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexClusterPageHeader` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexPageHeaderSpec](#kdexpageheaderspec)_ | spec defines the desired state of KDexClusterPageHeader |  | Required: \{\} <br /> |


#### KDexClusterPageHeaderList



KDexClusterPageHeaderList contains a list of KDexClusterPageHeader





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexClusterPageHeaderList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexClusterPageHeader](#kdexclusterpageheader) array_ |  |  |  |


#### KDexClusterPageNavigation



KDexClusterPageNavigation is the Schema for the kdexclusterpagenavigations API



_Appears in:_
- [KDexClusterPageNavigationList](#kdexclusterpagenavigationlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexClusterPageNavigation` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexPageNavigationSpec](#kdexpagenavigationspec)_ | spec defines the desired state of KDexClusterPageNavigation |  | Required: \{\} <br /> |


#### KDexClusterPageNavigationList



KDexClusterPageNavigationList contains a list of KDexClusterPageNavigation





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexClusterPageNavigationList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexClusterPageNavigation](#kdexclusterpagenavigation) array_ |  |  |  |


#### KDexClusterScriptLibrary



KDexClusterScriptLibrary is the Schema for the kdexclusterscriptlibraries API



_Appears in:_
- [KDexClusterScriptLibraryList](#kdexclusterscriptlibrarylist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexClusterScriptLibrary` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexScriptLibrarySpec](#kdexscriptlibraryspec)_ | spec defines the desired state of KDexClusterScriptLibrary |  | Required: \{\} <br /> |


#### KDexClusterScriptLibraryList



KDexClusterScriptLibraryList contains a list of KDexClusterScriptLibrary





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexClusterScriptLibraryList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexClusterScriptLibrary](#kdexclusterscriptlibrary) array_ |  |  |  |


#### KDexClusterTheme



KDexClusterTheme is the Schema for the kdexclusterthemes API



_Appears in:_
- [KDexClusterThemeList](#kdexclusterthemelist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexClusterTheme` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexThemeSpec](#kdexthemespec)_ | spec defines the desired state of KDexClusterTheme |  | Required: \{\} <br /> |


#### KDexClusterThemeList



KDexClusterThemeList contains a list of KDexClusterTheme





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexClusterThemeList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexClusterTheme](#kdexclustertheme) array_ |  |  |  |


#### KDexClusterTranslation



KDexClusterTranslation is the Schema for the kdexclustertranslations API

KDexClusterTranslations allow resources to be internationalized by making translations available in as many languages
as necessary.



_Appears in:_
- [KDexClusterTranslationList](#kdexclustertranslationlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexClusterTranslation` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexTranslationSpec](#kdextranslationspec)_ | spec defines the desired state of KDexTranslation |  | Required: \{\} <br /> |


#### KDexClusterTranslationList



KDexClusterTranslationList contains a list of KDexClusterTranslation





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexClusterTranslationList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexClusterTranslation](#kdexclustertranslation) array_ |  |  |  |


#### KDexClusterUtilityPage



KDexClusterUtilityPage is the Schema for the kdexclusterutilitypages API

A KDexClusterUtilityPage is a cluster-scoped version of KDexUtilityPage. It allows defining default utility pages
that can be used across multiple hosts if not overridden.



_Appears in:_
- [KDexClusterUtilityPageList](#kdexclusterutilitypagelist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexClusterUtilityPage` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexUtilityPageSpec](#kdexutilitypagespec)_ | spec defines the desired state of KDexClusterUtilityPage |  | Required: \{\} <br /> |


#### KDexClusterUtilityPageList



KDexClusterUtilityPageList contains a list of KDexClusterUtilityPage





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexClusterUtilityPageList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexClusterUtilityPage](#kdexclusterutilitypage) array_ |  |  |  |


#### KDexFaaSAdaptor



KDexFaaSAdaptor is the Schema for the kdexfaasadaptors API



_Appears in:_
- [KDexFaaSAdaptorList](#kdexfaasadaptorlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexFaaSAdaptor` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexFaaSAdaptorSpec](#kdexfaasadaptorspec)_ | spec defines the desired state of KDexFaaSAdaptor |  | Required: \{\} <br /> |


#### KDexFaaSAdaptorList



KDexFaaSAdaptorList contains a list of KDexFaaSAdaptor





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexFaaSAdaptorList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexFaaSAdaptor](#kdexfaasadaptor) array_ |  |  |  |


#### KDexFaaSAdaptorSpec



KDexFaaSAdaptorSpec defines the desired state of KDexFaaSAdaptor



_Appears in:_
- [KDexClusterFaaSAdaptor](#kdexclusterfaasadaptor)
- [KDexFaaSAdaptor](#kdexfaasadaptor)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `builders` _[Builder](#builder) array_ | Builders is a list of builder configurations. |  | MinItems: 1 <br /> |
| `defaultBuilderGenerator` _string_ | DefaultBuilderGenerator is the default builder/generator combination to use for functions that do not specify a builder or generator.<br />The format is "<builder>/<generator>" (e.g., "tiny/go"). |  | Pattern: `^\w+/\w+$` <br />Required: \{\} <br /> |
| `deployer` _[Deployer](#deployer)_ | Deployer is the configuration for the deployer. |  | Required: \{\} <br /> |
| `generators` _[Generator](#generator) array_ | Generators is a list of provider-specific generator configurations. |  | MinItems: 1 <br /> |
| `observer` _[Observer](#observer)_ | Observer is the configuration for the observer. |  | Optional: \{\} <br /> |
| `provider` _string_ | Provider is the type of FaaS provider (e.g., "knative", "openfaas", "lambda"). |  | Enum: [knative openfaas lambda azure-functions google-cloud-functions] <br />Required: \{\} <br /> |




#### KDexFunction



KDexFunction is the Schema for the kdexfunctions API.

KDexFunction is a facility to express a particularly concise unit of logic that scales in isolation.
Ideally these are utilized via a FaaS layer, but for simplicity, some scenarios are modeled by the
Backend type using containers (native Kubernetes workloads).



_Appears in:_
- [KDexFunctionList](#kdexfunctionlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexFunction` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexFunctionSpec](#kdexfunctionspec)_ | spec defines the desired state of KDexFunction |  | Required: \{\} <br /> |


#### KDexFunctionList



KDexFunctionList contains a list of KDexFunction





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexFunctionList` | | |
| `items` _[KDexFunction](#kdexfunction) array_ |  |  |  |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |


#### KDexFunctionMetadata



KDexFunctionMetadata defines the metadata for the function.



_Appears in:_
- [KDexFunctionSpec](#kdexfunctionspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `autoGenerated` _boolean_ | AutoGenerated indicates if this CR was created by the "Sniffer" server. |  | Optional: \{\} <br /> |
| `tags` _[Tag](#tag) array_ | Tags are used for grouping and searching functions. |  | MaxItems: 16 <br />Optional: \{\} <br /> |
| `contact` _[ContactInfo](#contactinfo)_ | Contact provides contact information for the function's owner. |  | Optional: \{\} <br /> |


#### KDexFunctionSpec



KDexFunctionSpec defines the desired state of KDexFunction



_Appears in:_
- [KDexFunction](#kdexfunction)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `api` _[API](#api)_ | api defines the OpenAPI contract for the function.<br />See https://github.com/OAI/OpenAPI-Specification/blob/main/versions/3.0.3.md#path-item-object<br />See https://github.com/OAI/OpenAPI-Specification/blob/main/versions/3.0.3.md#schema-object<br />The supported fields from 'path item object' are: summary, description, get, put, post, delete, options, head, patch, trace, parameters, and responses.<br />The field 'schemas' of type map[string]schema whose values are defined by 'schema object' is supported and can be referenced throughout operation definitions. References must be in the form "#/components/schemas/<name>". |  | Required: \{\} <br /> |
| `claimMappings` _MappingRule array_ | claimMappings is an array of CEL expressions for extracting custom claims<br />from the current authorization context onto the Function Access Token (FAT).<br />This can be used to map Function specific claims like tenant, department_id,<br />strip_customer_id, etc. to the FAT.<br />Rules apply in order and each sees earlier rules' output in `self`. A<br />rule whose target already holds a list ACCUMULATES by default: its list<br />result is unioned onto the existing list (existing items first, then new<br />items not already present), so a rule such as `self.extra_grants`<br />targeting `entitlements` adds to the static grants rather than replacing<br />them, and restating `self.entitlements` is harmless. Values already at<br />the target, including claims asserted by the identity provider, stay.<br />Scalars and maps replace. Set `merge: Replace` on a rule meant to<br />filter, transform, normalise or override a list already at its own<br />target.<br />A rule may not target a reserved claim (sub, iss, aud, exp, nbf, iat,<br />jti, scope, scp, act, grant_type, auth_method, idp, knd, pat_bridge,<br />kdx_cap, client_id, kdx_attenuated, kdx_grants_withheld, or any path<br />beneath them): the host decides those. |  | MaxItems: 16 <br />Optional: \{\} <br />items:XValidation: \{!['sub','iss','aud','exp','nbf','iat','jti','scope','scp','act','grant_type','auth_method','idp','knd','pat_bridge','kdx_cap','client_id','kdx_attenuated','kdx_grants_withheld'].exists(c, self.targetPropPath == c \|\| self.targetPropPath.startsWith(c + '.')) a claimMapping must not target a reserved token claim    <nil>\} <br /> |
| `env` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#envvar-v1-core) array_ | env is the environment variables to set in the function's runtime. |  | Optional: \{\} <br /> |
| `hostRef` _[LocalObjectReference](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#localobjectreference-v1-core)_ | hostRef is a reference to the KDexHost that this translation belongs to. |  | Required: \{\} <br /> |
| `metadata` _[KDexFunctionMetadata](#kdexfunctionmetadata)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `origin` _[FunctionOrigin](#functionorigin)_ | origin defines the origin of the function implementation. |  | AtMostOneOf: [executable generator source] <br />Optional: \{\} <br /> |
| `backend` _[FunctionBackend](#functionbackend)_ | Backend selects an existing backend to serve this function's API,<br />bypassing the FaaS build/deploy pipeline. Mutually exclusive with Origin. |  | Optional: \{\} <br /> |
| `serviceAccountName` _string_ | serviceAccountName is the name of the ServiceAccount the function's<br />runtime pod runs as. If empty, the namespace's default ServiceAccount<br />is used. The referenced ServiceAccount must exist in the same<br />namespace as the KDexFunction CR. Used to give the runtime pod scoped<br />IAM access (e.g. Workload Identity binding to a GCP service account). |  | Optional: \{\} <br /> |
| `tolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#toleration-v1-core) array_ | tolerations, when non-empty, REPLACES the consuming<br />FaaSAdaptor.Deployer.Tolerations defaults for this specific<br />function's Knative Service runtime pod. Use for outlier<br />functions whose scheduling needs diverge from the cluster-wide<br />deployer default (e.g. a function that must land on a<br />high-memory pool while the rest of the fleet uses the default<br />workload pool). Requires the cluster to enable Knative's<br />kubernetes.podspec-tolerations feature flag. |  | Optional: \{\} <br /> |
| `nodeSelector` _object (keys:string, values:string)_ | nodeSelector, when non-empty, REPLACES the consuming<br />FaaSAdaptor.Deployer.NodeSelector defaults for this specific<br />function's Knative Service runtime pod. Same REPLACE semantics<br />as Tolerations above. Requires the cluster to enable Knative's<br />kubernetes.podspec-nodeselector feature flag. |  | Optional: \{\} <br /> |
| `volumes` _[Volume](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#volume-v1-core) array_ | volumes are pod-level volumes attached to the function's runtime pod.<br />Forwarded verbatim onto the rendered Knative Service's<br />spec.template.spec.volumes. Use to project ConfigMap/Secret file config<br />(e.g. an app that requires a --config file, or secret/key material that<br />can't survive env injection's UTF-8 constraints) into executable/<br />source-built functions. Requires the cluster to enable the matching<br />Knative kubernetes.podspec-volumes-* feature flag for non-default<br />volume sources. See kdex-tech/kdex-crds#10. |  | Optional: \{\} <br /> |
| `volumeMounts` _[VolumeMount](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#volumemount-v1-core) array_ | volumeMounts mount the entries from Volumes into the function's runtime<br />container. Forwarded verbatim onto the Knative Service container's<br />volumeMounts. Pairs with Volumes above. See kdex-tech/kdex-crds#10. |  | Optional: \{\} <br /> |
| `internal` _boolean_ | internal, when true, prevents EXTERNAL exposure of this function: its<br />OpenAPI paths are omitted from the host's /-/openapi catalog, no route<br />is registered on the host mux for its basePath, and (as defense-in-<br />depth) the rendered Knative Service is labeled<br />networking.knative.dev/visibility=cluster-local. The function stays<br />reachable at its Knative Service cluster-local URL<br />(<name>.<namespace>.svc.cluster.local) for in-cluster callers (e.g.<br />host-manager auth.HTTPLookup credential checks, backend-for-backend<br />RPCs, internal webhooks). Defaults to false (existing external-exposure<br />behavior). See kdex-tech/kdex-crds#6. | false | Optional: \{\} <br /> |
| `scaling` _[ScalingConfig](#scalingconfig)_ | scaling configures autoscaling (min/max replicas, target, autoscaler<br />metric, …) for the function's Knative Service. Honored for every build<br />origin (executable / source / generator); inert for backend-backed<br />functions, which proxy to an existing Service and have no host-managed<br />Knative Service to scale. |  | Optional: \{\} <br /> |
| `tokenExchange` _[KDexFunctionTokenExchange](#kdexfunctiontokenexchange)_ | tokenExchange limits which functions may exchange their function access<br />tokens for a token to this function (RFC 8693 token exchange).<br />Unset (the default): any function may exchange into this one.<br />Set: only the functions listed in tokenExchange.from may.<br />Set with an empty or absent from (`tokenExchange: \{\}`): no function may.<br />It governs token exchange only; client_credentials tokens for this<br />function are governed by the requesting client's allowed resources.<br />An absent or null tokenExchange is unset (any function may exchange in).<br />To admit none, write `tokenExchange: \{\}` or `from: []`, and make sure<br />templating keeps it: a Helm `with` or `if` block drops an empty map. |  | Optional: \{\} <br /> |


#### KDexFunctionState

_Underlying type:_ _string_

KDexFunctionState reflects the current state of a KDexFunction.

_Validation:_
- Enum: [Pending OpenAPIValid BuildValid SourceAvailable ExecutableAvailable FunctionDeployed Ready]

_Appears in:_
- [KDexFunctionStatus](#kdexfunctionstatus)

| Field | Description |
| --- | --- |
| `Pending` | 1. KDexFunctionStatePending indicates the function is pending action.<br /> |
| `OpenAPIValid` | 2. KDexFunctionStateOpenAPIValid indicates the OpenAPI spec is valid.<br /> |
| `BuildValid` | 3. KDexFunctionStateBuildValid indicates the build configuration is valid.<br /> |
| `SourceAvailable` | 4. KDexFunctionStateSourceAvailable indicates the source code is available.<br /> |
| `ExecutableAvailable` | 5. KDexFunctionStateExecutableAvailable indicates the executable container is available for provisioning.<br /> |
| `FunctionDeployed` | 6. KDexFunctionStateFunctionDeployed indicates the function has been deployed to the FaaS runtime.<br /> |
| `Ready` | 7. KDexFunctionStateReady indicates the function is ready for invocation.<br /> |




#### KDexFunctionTokenExchange



KDexFunctionTokenExchange limits which functions may exchange their
function access tokens for a token to a KDexFunction. It governs token
exchange only, not client_credentials.



_Appears in:_
- [KDexFunctionSpec](#kdexfunctionspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `from` _string array_ | from names the KDexFunctions, in the same namespace as this one, whose<br />function access tokens may be exchanged for a token to this function.<br />An empty list (or no from) admits no function; to admit any function,<br />leave tokenExchange unset instead.<br />The host identifies the source of an exchange by the audience of its<br />function access token, not by its name. Functions served by the same<br />backend Service share one audience, so listing one such function also<br />admits every other function on that backend. |  | MaxItems: 64 <br />Optional: \{\} <br />items:MaxLength: 253 <br />items:Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$` <br /> |


#### KDexHost



KDexHost is the Schema for the kdexhosts API

A KDexHost is the central actor in the "KDex Cloud Native Application Server" model. It specifies the basic metadata
that defines a web property; a set of domain names, TLS certificates, routing strategy and so on. From this central
point a distinct web property is establish to which are bound KDexPages (i.e. web pages) that provide the web
properties content in the form of either raw HTML content or applications from KDexApps.s



_Appears in:_
- [KDexHostList](#kdexhostlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexHost` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexHostSpec](#kdexhostspec)_ | spec defines the desired state of KDexHost |  | Required: \{\} <br /> |


#### KDexHostExtension



KDexHostExtension is the Schema for the kdexhostextensions API

A KDexHostExtension carries contributions a companion chart makes to a
KDexHost it does not own: claimMappings and anonymousEntitlements. It
applies only when it names the host in spec.hostRef AND its labels match the
host's spec.extensionSelector; a host without a selector accepts none.



_Appears in:_
- [KDexHostExtensionList](#kdexhostextensionlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexHostExtension` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexHostExtensionSpec](#kdexhostextensionspec)_ | spec defines the desired state of KDexHostExtension |  | Required: \{\} <br /> |


#### KDexHostExtensionList



KDexHostExtensionList contains a list of KDexHostExtension





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexHostExtensionList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexHostExtension](#kdexhostextension) array_ |  |  |  |


#### KDexHostExtensionSpec



KDexHostExtensionSpec defines the desired state of KDexHostExtension



_Appears in:_
- [KDexHostExtension](#kdexhostextension)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `hostRef` _[LocalObjectReference](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#localobjectreference-v1-core)_ | hostRef names the KDexHost in the same namespace this extension<br />contributes to. The host must also select this extension through its<br />spec.extensionSelector. |  | Required: \{\} <br /> |
| `weight` _integer_ | weight orders this extension among the extensions a host applies: lower<br />runs first, ties by name. The host's own claimMappings always run before<br />every extension's. | 0 | Maximum: 1000 <br />Minimum: -1000 <br />Optional: \{\} <br /> |
| `claimMappings` _MappingRule array_ | claimMappings are appended after the host's own claimMappings. List<br />targets accumulate, so a rule adds to what the host already maps.<br />An extension may not use merge: Replace and may not target a reserved<br />claim (sub, iss, aud, exp, nbf, iat, jti, scope, scp, act, grant_type,<br />auth_method, idp, knd, pat_bridge, kdx_cap, client_id, kdx_attenuated,<br />kdx_grants_withheld, or any path beneath them),<br />and each sourceExpression is at most 4096 characters. |  | MaxItems: 16 <br />Optional: \{\} <br />items:XValidation: \{self.sourceExpression.size() <= 4096 an extension claimMapping sourceExpression must be at most 4096 characters    <nil>\} <br /> |
| `anonymousEntitlements` _string array_ | anonymousEntitlements are unioned into the host's anonymousEntitlements.<br />Each must be resource:name:verb with a name that is neither empty nor *. |  | MaxItems: 64 <br />Optional: \{\} <br />items:MaxLength: 256 <br />items:XValidation: \{self.matches('^[^:]+:[^:]+:[^:]+$') && self.split(':')[1] != '*' anonymousEntitlements must be resource:name:verb with a name other than empty or *    <nil>\} <br /> |


#### KDexHostList



KDexHostList contains a list of KDexHost





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexHostList` | | |
| `items` _[KDexHost](#kdexhost) array_ | items contains a list of KDexHost |  |  |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |


#### KDexHostSpec



KDexHostSpec defines the desired state of KDexHost



_Appears in:_
- [KDexHost](#kdexhost)
- [KDexInternalHostSpec](#kdexinternalhostspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `assets` _[Assets](#assets)_ | assets is a set of elements that define a host specific HTML instructions (e.g. favicon, site logo, charset). |  | ExactlyOneOf: [linkHref metaId style] <br />MaxItems: 32 <br /> |
| `auth` _[Auth](#auth)_ | auth holds the host's authentication configuration. |  | Optional: \{\} <br /> |
| `ingressPath` _string_ | ingressPath is a prefix beginning with '/-/' plus additional characters. This indicates where in the Ingress/HTTPRoute the Backend will be mounted.<br />This value is determined by the implementation that embeds the Backend and cannot be changed. |  | Optional: \{\} <br />Pattern: `^/-/.+` <br /> |
| `env` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#envvar-v1-core) array_ | env is an optional list of environment variables to set in the container. |  | Optional: \{\} <br /> |
| `replicas` _integer_ | replicas is the number of desired pods. This is a pointer to distinguish between explicit<br />zero and not specified. Defaults to 1. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#resourcerequirements-v1-core)_ | resources defines the compute resources required by the container.<br />More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/ |  | Optional: \{\} <br /> |
| `serverImage` _string_ | serverImage is the name of Backend image.<br />More info: https://kubernetes.io/docs/concepts/containers/images |  | MinLength: 5 <br />Optional: \{\} <br /> |
| `serverImagePullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#pullpolicy-v1-core)_ | Policy for pulling the Backend server image. Possible values are:<br />Always: the kubelet always attempts to pull the reference. Container creation will fail If the pull fails.<br />Never: the kubelet never pulls the reference and only uses a local image or artifact. Container creation will fail if the reference isn't present.<br />IfNotPresent: the kubelet pulls if the reference isn't already present on disk. Container creation will fail if the reference isn't present and the pull fails.<br />Defaults to Always if :latest tag is specified, or IfNotPresent otherwise. |  | Optional: \{\} <br /> |
| `staticImage` _string_ | staticImage is the name of an OCI image that contains static resources that will be served by the Backend. This may not apply if the serverImage is set to a custom implementation.<br />More info: https://kubernetes.io/docs/concepts/containers/images |  | MinLength: 5 <br />Optional: \{\} <br /> |
| `staticImagePullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#pullpolicy-v1-core)_ | Policy for pulling the OCI theme image. Possible values are:<br />Always: the kubelet always attempts to pull the reference. Container creation will fail If the pull fails.<br />Never: the kubelet never pulls the reference and only uses a local image or artifact. Container creation will fail if the reference isn't present.<br />IfNotPresent: the kubelet pulls if the reference isn't already present on disk. Container creation will fail if the reference isn't present and the pull fails.<br />Defaults to Always if :latest tag is specified, or IfNotPresent otherwise. |  | Optional: \{\} <br /> |
| `brandName` _string_ | brandName is the name used when rendering pages belonging to the host. For example, it may be used as alt text for the logo displayed in the page header. |  | Required: \{\} <br /> |
| `defaultLang` _string_ | defaultLang is a string containing a BCP 47 language tag.<br />See https://developer.mozilla.org/en-US/docs/Glossary/BCP_47_language_tag.<br />When render page paths do not specify a 'lang' path parameter this will be the value used. When not set the default will be 'en'. |  | Optional: \{\} <br /> |
| `devMode` _boolean_ | devMode is a boolean that enables development features like the Request Sniffer. |  | Optional: \{\} <br /> |
| `faasAdaptorRef` _[KDexObjectReference](#kdexobjectreference)_ | faasAdaptorRef is an optional reference to the FaaS Adaptor that will drive KDexFunction generation of code and deployment for this host. If not specified the default will be used. |  | Optional: \{\} <br /> |
| `faviconSVGTemplate` _string_ | faviconSVGTemplate contains SVG code marked up with go string template to which will be passed the render.TemplateData holding other host details. The rendered output will be cached and served at "/favicon.ico" as "image/svg+xml". |  | Optional: \{\} <br /> |
| `modulePolicy` _[ModulePolicy](#modulepolicy)_ | modulePolicy defines the policy for JavaScript references in KDexApp, KDexTheme and KDexScriptLibrary resources. When not specified the policy is Strict<br />A Host must not accept JavaScript references which do not comply with the specified policy. | Strict | Enum: [ExternalDependencies Loose ModulesRequired Strict] <br />Optional: \{\} <br /> |
| `openapi` _[OpenAPI](#openapi)_ | openapi holds the configuration for the host's OpenAPI support. |  | Optional: \{\} <br /> |
| `organization` _string_ | organization is the name of the Organization to which the host belongs. |  | MinLength: 5 <br />Required: \{\} <br /> |
| `packagesImage` _string_ | packagesImage is an optionally specified pre-built image of NPM packages to be used in place of auto-generated image. This is intended for use in production once<br />the set of required packages is known and stable. It is still safe to allow the packages to be assembled in production but some organizations may frown upon it.<br />This is their escape hatch.<br />Note that the image format is specialized. See https://github.com/kdex-tech/cli-tools/blob/main/README.md |  | Optional: \{\} <br /> |
| `referenceNamespaces` _string array_ | referenceNamespaces lists the namespaces, besides the host's own, in which the host's resources may reference<br />namespaced objects: a KDexObjectReference.namespace (a page's archetype, a theme, a script library) or a<br />function's backend.service.namespace. Empty (the default) means the host's own namespace only. A reference to a<br />namespace not listed here is refused, and host-manager neither caches nor watches objects outside these<br />namespaces. Secrets are never read outside the host's own namespace, whatever this lists. Changing the list<br />restarts the host's host-manager. |  | MaxItems: 16 <br />Optional: \{\} <br />items:MaxLength: 63 <br />items:Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` <br /> |
| `registries` _[Registries](#registries)_ | registries defines the registries that should be used for this host. If not provided these will be inherited from the default configuration. |  | Optional: \{\} <br /> |
| `routing` _[Routing](#routing)_ | routing defines the desired routing configuration for the host. |  | Required: \{\} <br /> |
| `scriptLibraryRef` _[KDexObjectReference](#kdexobjectreference)_ | scriptLibraryRef is an optional reference to a KDexScriptLibrary resource. |  | Optional: \{\} <br /> |
| `security` _[SecurityRequirement](#securityrequirement)_ | Optional top level security requirements. |  |  |
| `secretSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#labelselector-v1-meta)_ | SecretSelector is an optional label selector matching Secrets in<br />the host's namespace that participate in the host's auth,<br />credential, and registry-pull configuration. When nil, no Secrets<br />are resolved. When non-nil, standard metav1.LabelSelector<br />semantics apply — an explicit empty selector `\{\}` matches every<br />Secret in the namespace, so prefer a `matchLabels` clause scoped<br />to the host.<br />Recommended convention: label rotation-managed Secrets with<br />`kdex.dev/host: <hostName>` and use a `matchLabels` selector on<br />that key. The controller does not enforce this convention —<br />selectors may legitimately match Secrets across multiple hosts in<br />the same namespace (e.g. a shared docker-pull Secret).<br />Per-Secret role within the matched set is determined by Secret<br />type and by the `kdex.dev/secret-type` annotation. Each matched<br />Secret must match one of the following cases:<br />- is annotated with 'kdex.dev/secret-type = api-key' (multiple)<br />    An api-key secret is used to define a PASETO key that will be used to sign api tokens and served at '/.well-known/pks.json'.<br />    - must contain key 'private-key'<br />    - may contain key 'public-key'<br />    - may be annotated with 'kdex.dev/active-key = true'<br />- is annotated with 'kdex.dev/secret-type = auth-client' (multiple)<br />    An auth-client secret is used to define a OAuth2 client.<br />    - must contain key 'client-id' OR 'client_id'<br />    - may contain key 'public' (true\|false, default: false)<br />    - if not public, must contain key 'client-secret' OR 'client_secret'<br />    - must contain key 'redirect-uris' OR 'redirect_uris' (comma separated list)<br />    - may contain key 'allowed-grant-types' OR 'allowed_grant_types' (comma separated list)<br />    - may contain key 'allowed-scopes' OR 'allowed_scopes' (comma separated list)<br />    - may contain key 'require-pkce' OR 'require_pkce' (true\|false, default: false)<br />    - may contain key 'name'<br />    - may contain key 'description'<br />- is annotated with 'kdex.dev/secret-type = git' (first, sorted newest to oldest)<br />    A git secret is used to define a Git repository.<br />    - must contain key 'host'<br />    - must contain key 'org'<br />    - must contain key 'password'<br />    - must contain key 'repo'<br />    - must contain key 'username'<br />- is annotated with 'kdex.dev/secret-type = helm' (multiple)<br />    A helm secret is used to define a set of Helm repository credentials.<br />    - must contain key 'password'<br />    - must contain key 'repository' (the hostname, port and base path of the repository)<br />    - must contain key 'username'<br />    - may contain key 'plainHTTP' (true\|false, default false)<br />- is annotated with 'kdex.dev/secret-type = http-lookup-auth' (first, sorted newest to oldest, filtered by kdex.dev/active-key=true)<br />    An http-lookup-auth secret defines an external HTTP credential-check<br />    endpoint that the host-manager's auth.Lookup chain calls during<br />    /-/login. Discovered by the controller alongside the existing<br />    secret-driven and LDAP lookups; slotted into the chain after<br />    SecretLookup (preserving bootstrap-admin) and before LDAP.<br />    - must contain key 'url' (full URL of the credential-check endpoint)<br />    - must contain key 'shared-secret' (>= 32 raw bytes; HMAC-SHA256 key)<br />    - may contain key 'timeout-ms' (integer milliseconds; default 2000)<br />    - must be annotated with 'kdex.dev/active-key = true' to be picked up<br />    The endpoint contract (mirrored by the credential-check function):<br />    Request:<br />        POST <url><br />        Content-Type: application/json<br />        X-K-CNAS-Lookup-Timestamp: <unix-millis><br />        X-K-CNAS-Lookup-Signature: hex(hmac-sha256(shared-secret, timestamp + "." + body))<br />        \{ "subject": "<login-identifier>", "password": "<plaintext>" \}<br />    The endpoint MUST verify the HMAC over (timestamp + "." + body) and<br />    reject requests with stale timestamps (>5s old recommended).<br />    Response on success (HTTP 200):<br />        \{<br />            "ok": true,<br />            "claims": \{<br />                "sub": "<canonical-subject-id>",<br />                "email": "...", "given_name": "...", "family_name": "...",<br />                "amr": ["pwd"], "acr": "1"<br />            \},<br />            "next_step": null<br />        \}<br />    Response on failure (HTTP 200):<br />        \{ "ok": false, "reason": "invalid_credentials" \}<br />    The 'claims' map becomes the JWT claims (entitlements/roles layered<br />    on by KDexRoleBinding resolution). The 'next_step' field is reserved<br />    for future multi-step (MFA) extensions; today the host-manager<br />    ignores its value but the field shape must be preserved. An empty<br />    string is treated identically to null - never set "next_step": "".<br />    A sniffer-shaped curl that generates a KDexFunction CR matching this<br />    contract when posted to a devMode KDexHost (granted functions:create):<br />        curl -L -X POST \<br />          -H "Authorization: Bearer $TOKEN" \<br />          -H "Content-Type: application/json" \<br />          -H "X-KDex-Function-Name: user-credential-check" \<br />          -H "X-KDex-Function-Pattern-Path: /v1/credential-check" \<br />          -H "X-KDex-Function-Operation-ID: credentialCheck" \<br />          -H "X-KDex-Function-Tags: auth-internal" \<br />          -H "X-KDex-Function-Summary: Verify subject+password, return JWT claims" \<br />          -d '\{"subject":"alice@example.com","password":"hunter2"\}' \<br />          https://<dev-host>/v1/credential-check<br />- is annotated with 'kdex.dev/secret-type = jwt-keys' (multiple)<br />    A jwt-keys secret is used to define a JWT key that will be used to sign tokens and served at '/.well-known/jwks.json'.<br />    - must contain key 'private-key'<br />    - may be annotated with 'kdex.dev/active-key = true'<br />- is annotated with 'kdex.dev/secret-type = ldap' (first, sorted newest to oldest)<br />    A ldap secret is used to define a LDAP server connection that will be used to authenticate users.<br />    - must contain key 'active-directory' (true\|false)<br />    - must contain key 'addr'<br />    - must contain key 'base-dn'<br />    - must contain key 'bind-dn'<br />    - must contain key 'bind-user'<br />    - must contain key 'bind-pass'<br />    - must contain key 'user-filter'<br />    - may contain key 'attributes' (comma separated list of attributes to retrieve)<br />- is annotated with 'kdex.dev/secret-type = npm' (multiple)<br />    A npm secret is used to define a npm registry connection that will be used to retrieve packages.<br />    - must contain key '.npmrc' (formatted as a complete .npmrc file)<br />- is annotated with 'kdex.dev/secret-type = oidc-client' (first, sorted newest to oldest)<br />    An oidc-client secret is used to define the OpenID Connect client configuration for the host.<br />    - must contain key 'client-id' OR 'client_id'<br />    - must contain key 'client-secret' OR 'client_secret'<br />    - may contain a key 'name'<br />    - may contain key 'block-key' OR 'block_key'<br />- is annotated with 'kdex.dev/secret-type = subject' (multiple)<br />    A subject secret is used to define a subject that will be used to authenticate users. These are generally used to define low level system accounts.<br />    - must contain key 'sub' (used as the username or unique identifier)<br />    - must contain key 'password'<br />    - may contain key 'email' (if present, can also be used as the login username)<br />    - may contain arbitrary key(string)/value(string\|yaml) pairs which can be mapped to the claims using the spec.auth.claimMappings<br />- is of type 'kubernetes.io/dockerconfigjson'<br />    A dockerconfigjson secret is used to define a docker registry connection that will be used to pull (or push) images.<br />    - the pull scenario: (multiple)<br />        - no additional annotations are required<br />    - the push scenario: (first, sorted newest to oldest)<br />        - must be annotated with 'kdex.dev/secret-type = docker-push'<br />- is of type 'kubernetes.io/tls' (first, sorted newest to oldest)<br />    A tls secret is used to define a TLS certificate that will be used to secure connections to the host. |  | Optional: \{\} <br /> |
| `extensionSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#labelselector-v1-meta)_ | extensionSelector selects the KDexHostExtensions in this namespace whose<br />contributions this host accepts. An extension applies only when it names<br />this host in spec.hostRef AND its labels match this selector. Unset accepts<br />none: extensions grant authority, so consent is explicit. An empty<br />selector (\{\}) accepts every extension that names this host. |  | Optional: \{\} <br /> |
| `themeRef` _[KDexObjectReference](#kdexobjectreference)_ | themeRef is a reference to the theme that should apply to all pages bound to this host. |  | Optional: \{\} <br /> |
| `translationRefs` _[KDexObjectReference](#kdexobjectreference) array_ | translationRefs is an array of references to KDexTranslation or KDexClusterTranslation resources that define the translations that should apply to this host. |  | Optional: \{\} <br /> |
| `helm` _[HelmConfig](#helmconfig)_ | helm holds the Helm configuration for the host. |  | Optional: \{\} <br /> |
| `utilityPages` _[UtilityPages](#utilitypages)_ | utilityPages defines the utility pages (announcement, error, login) for the host. |  | Optional: \{\} <br /> |


#### KDexInternalHost



KDexInternalHost is the Schema for the kdexinternalhosts API

A KDexInternalHost is the resource used to instantiate and manage a unique controller focused on a single KDexHost
resource. This focused controller serves to aggregate the host specific resources, primarily KDexPages but
also as the main web server handling page rendering and page serving. In order to isolate the resources consumed by
those operations from other hosts a unique controller is necessary. This resource is internally generated and managed
and not meant for end users.



_Appears in:_
- [KDexInternalHostList](#kdexinternalhostlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexInternalHost` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexInternalHostSpec](#kdexinternalhostspec)_ | spec defines the desired state of KDexInternalHost |  | Required: \{\} <br /> |


#### KDexInternalHostList



KDexInternalHostList contains a list of KDexInternalHost





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexInternalHostList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexInternalHost](#kdexinternalhost) array_ |  |  |  |


#### KDexInternalHostSpec



KDexInternalHostSpec defines the desired state of KDexInternalHost



_Appears in:_
- [KDexInternalHost](#kdexinternalhost)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `assets` _[Assets](#assets)_ | assets is a set of elements that define a host specific HTML instructions (e.g. favicon, site logo, charset). |  | ExactlyOneOf: [linkHref metaId style] <br />MaxItems: 32 <br /> |
| `auth` _[Auth](#auth)_ | auth holds the host's authentication configuration. |  | Optional: \{\} <br /> |
| `ingressPath` _string_ | ingressPath is a prefix beginning with '/-/' plus additional characters. This indicates where in the Ingress/HTTPRoute the Backend will be mounted.<br />This value is determined by the implementation that embeds the Backend and cannot be changed. |  | Optional: \{\} <br />Pattern: `^/-/.+` <br /> |
| `env` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#envvar-v1-core) array_ | env is an optional list of environment variables to set in the container. |  | Optional: \{\} <br /> |
| `replicas` _integer_ | replicas is the number of desired pods. This is a pointer to distinguish between explicit<br />zero and not specified. Defaults to 1. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#resourcerequirements-v1-core)_ | resources defines the compute resources required by the container.<br />More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/ |  | Optional: \{\} <br /> |
| `serverImage` _string_ | serverImage is the name of Backend image.<br />More info: https://kubernetes.io/docs/concepts/containers/images |  | MinLength: 5 <br />Optional: \{\} <br /> |
| `serverImagePullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#pullpolicy-v1-core)_ | Policy for pulling the Backend server image. Possible values are:<br />Always: the kubelet always attempts to pull the reference. Container creation will fail If the pull fails.<br />Never: the kubelet never pulls the reference and only uses a local image or artifact. Container creation will fail if the reference isn't present.<br />IfNotPresent: the kubelet pulls if the reference isn't already present on disk. Container creation will fail if the reference isn't present and the pull fails.<br />Defaults to Always if :latest tag is specified, or IfNotPresent otherwise. |  | Optional: \{\} <br /> |
| `staticImage` _string_ | staticImage is the name of an OCI image that contains static resources that will be served by the Backend. This may not apply if the serverImage is set to a custom implementation.<br />More info: https://kubernetes.io/docs/concepts/containers/images |  | MinLength: 5 <br />Optional: \{\} <br /> |
| `staticImagePullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#pullpolicy-v1-core)_ | Policy for pulling the OCI theme image. Possible values are:<br />Always: the kubelet always attempts to pull the reference. Container creation will fail If the pull fails.<br />Never: the kubelet never pulls the reference and only uses a local image or artifact. Container creation will fail if the reference isn't present.<br />IfNotPresent: the kubelet pulls if the reference isn't already present on disk. Container creation will fail if the reference isn't present and the pull fails.<br />Defaults to Always if :latest tag is specified, or IfNotPresent otherwise. |  | Optional: \{\} <br /> |
| `brandName` _string_ | brandName is the name used when rendering pages belonging to the host. For example, it may be used as alt text for the logo displayed in the page header. |  | Required: \{\} <br /> |
| `defaultLang` _string_ | defaultLang is a string containing a BCP 47 language tag.<br />See https://developer.mozilla.org/en-US/docs/Glossary/BCP_47_language_tag.<br />When render page paths do not specify a 'lang' path parameter this will be the value used. When not set the default will be 'en'. |  | Optional: \{\} <br /> |
| `devMode` _boolean_ | devMode is a boolean that enables development features like the Request Sniffer. |  | Optional: \{\} <br /> |
| `faasAdaptorRef` _[KDexObjectReference](#kdexobjectreference)_ | faasAdaptorRef is an optional reference to the FaaS Adaptor that will drive KDexFunction generation of code and deployment for this host. If not specified the default will be used. |  | Optional: \{\} <br /> |
| `faviconSVGTemplate` _string_ | faviconSVGTemplate contains SVG code marked up with go string template to which will be passed the render.TemplateData holding other host details. The rendered output will be cached and served at "/favicon.ico" as "image/svg+xml". |  | Optional: \{\} <br /> |
| `modulePolicy` _[ModulePolicy](#modulepolicy)_ | modulePolicy defines the policy for JavaScript references in KDexApp, KDexTheme and KDexScriptLibrary resources. When not specified the policy is Strict<br />A Host must not accept JavaScript references which do not comply with the specified policy. | Strict | Enum: [ExternalDependencies Loose ModulesRequired Strict] <br />Optional: \{\} <br /> |
| `openapi` _[OpenAPI](#openapi)_ | openapi holds the configuration for the host's OpenAPI support. |  | Optional: \{\} <br /> |
| `organization` _string_ | organization is the name of the Organization to which the host belongs. |  | MinLength: 5 <br />Required: \{\} <br /> |
| `packagesImage` _string_ | packagesImage is an optionally specified pre-built image of NPM packages to be used in place of auto-generated image. This is intended for use in production once<br />the set of required packages is known and stable. It is still safe to allow the packages to be assembled in production but some organizations may frown upon it.<br />This is their escape hatch.<br />Note that the image format is specialized. See https://github.com/kdex-tech/cli-tools/blob/main/README.md |  | Optional: \{\} <br /> |
| `referenceNamespaces` _string array_ | referenceNamespaces lists the namespaces, besides the host's own, in which the host's resources may reference<br />namespaced objects: a KDexObjectReference.namespace (a page's archetype, a theme, a script library) or a<br />function's backend.service.namespace. Empty (the default) means the host's own namespace only. A reference to a<br />namespace not listed here is refused, and host-manager neither caches nor watches objects outside these<br />namespaces. Secrets are never read outside the host's own namespace, whatever this lists. Changing the list<br />restarts the host's host-manager. |  | MaxItems: 16 <br />Optional: \{\} <br />items:MaxLength: 63 <br />items:Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` <br /> |
| `registries` _[Registries](#registries)_ | registries defines the registries that should be used for this host. If not provided these will be inherited from the default configuration. |  | Optional: \{\} <br /> |
| `routing` _[Routing](#routing)_ | routing defines the desired routing configuration for the host. |  | Required: \{\} <br /> |
| `scriptLibraryRef` _[KDexObjectReference](#kdexobjectreference)_ | scriptLibraryRef is an optional reference to a KDexScriptLibrary resource. |  | Optional: \{\} <br /> |
| `security` _[SecurityRequirement](#securityrequirement)_ | Optional top level security requirements. |  |  |
| `secretSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#labelselector-v1-meta)_ | SecretSelector is an optional label selector matching Secrets in<br />the host's namespace that participate in the host's auth,<br />credential, and registry-pull configuration. When nil, no Secrets<br />are resolved. When non-nil, standard metav1.LabelSelector<br />semantics apply — an explicit empty selector `\{\}` matches every<br />Secret in the namespace, so prefer a `matchLabels` clause scoped<br />to the host.<br />Recommended convention: label rotation-managed Secrets with<br />`kdex.dev/host: <hostName>` and use a `matchLabels` selector on<br />that key. The controller does not enforce this convention —<br />selectors may legitimately match Secrets across multiple hosts in<br />the same namespace (e.g. a shared docker-pull Secret).<br />Per-Secret role within the matched set is determined by Secret<br />type and by the `kdex.dev/secret-type` annotation. Each matched<br />Secret must match one of the following cases:<br />- is annotated with 'kdex.dev/secret-type = api-key' (multiple)<br />    An api-key secret is used to define a PASETO key that will be used to sign api tokens and served at '/.well-known/pks.json'.<br />    - must contain key 'private-key'<br />    - may contain key 'public-key'<br />    - may be annotated with 'kdex.dev/active-key = true'<br />- is annotated with 'kdex.dev/secret-type = auth-client' (multiple)<br />    An auth-client secret is used to define a OAuth2 client.<br />    - must contain key 'client-id' OR 'client_id'<br />    - may contain key 'public' (true\|false, default: false)<br />    - if not public, must contain key 'client-secret' OR 'client_secret'<br />    - must contain key 'redirect-uris' OR 'redirect_uris' (comma separated list)<br />    - may contain key 'allowed-grant-types' OR 'allowed_grant_types' (comma separated list)<br />    - may contain key 'allowed-scopes' OR 'allowed_scopes' (comma separated list)<br />    - may contain key 'require-pkce' OR 'require_pkce' (true\|false, default: false)<br />    - may contain key 'name'<br />    - may contain key 'description'<br />- is annotated with 'kdex.dev/secret-type = git' (first, sorted newest to oldest)<br />    A git secret is used to define a Git repository.<br />    - must contain key 'host'<br />    - must contain key 'org'<br />    - must contain key 'password'<br />    - must contain key 'repo'<br />    - must contain key 'username'<br />- is annotated with 'kdex.dev/secret-type = helm' (multiple)<br />    A helm secret is used to define a set of Helm repository credentials.<br />    - must contain key 'password'<br />    - must contain key 'repository' (the hostname, port and base path of the repository)<br />    - must contain key 'username'<br />    - may contain key 'plainHTTP' (true\|false, default false)<br />- is annotated with 'kdex.dev/secret-type = http-lookup-auth' (first, sorted newest to oldest, filtered by kdex.dev/active-key=true)<br />    An http-lookup-auth secret defines an external HTTP credential-check<br />    endpoint that the host-manager's auth.Lookup chain calls during<br />    /-/login. Discovered by the controller alongside the existing<br />    secret-driven and LDAP lookups; slotted into the chain after<br />    SecretLookup (preserving bootstrap-admin) and before LDAP.<br />    - must contain key 'url' (full URL of the credential-check endpoint)<br />    - must contain key 'shared-secret' (>= 32 raw bytes; HMAC-SHA256 key)<br />    - may contain key 'timeout-ms' (integer milliseconds; default 2000)<br />    - must be annotated with 'kdex.dev/active-key = true' to be picked up<br />    The endpoint contract (mirrored by the credential-check function):<br />    Request:<br />        POST <url><br />        Content-Type: application/json<br />        X-K-CNAS-Lookup-Timestamp: <unix-millis><br />        X-K-CNAS-Lookup-Signature: hex(hmac-sha256(shared-secret, timestamp + "." + body))<br />        \{ "subject": "<login-identifier>", "password": "<plaintext>" \}<br />    The endpoint MUST verify the HMAC over (timestamp + "." + body) and<br />    reject requests with stale timestamps (>5s old recommended).<br />    Response on success (HTTP 200):<br />        \{<br />            "ok": true,<br />            "claims": \{<br />                "sub": "<canonical-subject-id>",<br />                "email": "...", "given_name": "...", "family_name": "...",<br />                "amr": ["pwd"], "acr": "1"<br />            \},<br />            "next_step": null<br />        \}<br />    Response on failure (HTTP 200):<br />        \{ "ok": false, "reason": "invalid_credentials" \}<br />    The 'claims' map becomes the JWT claims (entitlements/roles layered<br />    on by KDexRoleBinding resolution). The 'next_step' field is reserved<br />    for future multi-step (MFA) extensions; today the host-manager<br />    ignores its value but the field shape must be preserved. An empty<br />    string is treated identically to null - never set "next_step": "".<br />    A sniffer-shaped curl that generates a KDexFunction CR matching this<br />    contract when posted to a devMode KDexHost (granted functions:create):<br />        curl -L -X POST \<br />          -H "Authorization: Bearer $TOKEN" \<br />          -H "Content-Type: application/json" \<br />          -H "X-KDex-Function-Name: user-credential-check" \<br />          -H "X-KDex-Function-Pattern-Path: /v1/credential-check" \<br />          -H "X-KDex-Function-Operation-ID: credentialCheck" \<br />          -H "X-KDex-Function-Tags: auth-internal" \<br />          -H "X-KDex-Function-Summary: Verify subject+password, return JWT claims" \<br />          -d '\{"subject":"alice@example.com","password":"hunter2"\}' \<br />          https://<dev-host>/v1/credential-check<br />- is annotated with 'kdex.dev/secret-type = jwt-keys' (multiple)<br />    A jwt-keys secret is used to define a JWT key that will be used to sign tokens and served at '/.well-known/jwks.json'.<br />    - must contain key 'private-key'<br />    - may be annotated with 'kdex.dev/active-key = true'<br />- is annotated with 'kdex.dev/secret-type = ldap' (first, sorted newest to oldest)<br />    A ldap secret is used to define a LDAP server connection that will be used to authenticate users.<br />    - must contain key 'active-directory' (true\|false)<br />    - must contain key 'addr'<br />    - must contain key 'base-dn'<br />    - must contain key 'bind-dn'<br />    - must contain key 'bind-user'<br />    - must contain key 'bind-pass'<br />    - must contain key 'user-filter'<br />    - may contain key 'attributes' (comma separated list of attributes to retrieve)<br />- is annotated with 'kdex.dev/secret-type = npm' (multiple)<br />    A npm secret is used to define a npm registry connection that will be used to retrieve packages.<br />    - must contain key '.npmrc' (formatted as a complete .npmrc file)<br />- is annotated with 'kdex.dev/secret-type = oidc-client' (first, sorted newest to oldest)<br />    An oidc-client secret is used to define the OpenID Connect client configuration for the host.<br />    - must contain key 'client-id' OR 'client_id'<br />    - must contain key 'client-secret' OR 'client_secret'<br />    - may contain a key 'name'<br />    - may contain key 'block-key' OR 'block_key'<br />- is annotated with 'kdex.dev/secret-type = subject' (multiple)<br />    A subject secret is used to define a subject that will be used to authenticate users. These are generally used to define low level system accounts.<br />    - must contain key 'sub' (used as the username or unique identifier)<br />    - must contain key 'password'<br />    - may contain key 'email' (if present, can also be used as the login username)<br />    - may contain arbitrary key(string)/value(string\|yaml) pairs which can be mapped to the claims using the spec.auth.claimMappings<br />- is of type 'kubernetes.io/dockerconfigjson'<br />    A dockerconfigjson secret is used to define a docker registry connection that will be used to pull (or push) images.<br />    - the pull scenario: (multiple)<br />        - no additional annotations are required<br />    - the push scenario: (first, sorted newest to oldest)<br />        - must be annotated with 'kdex.dev/secret-type = docker-push'<br />- is of type 'kubernetes.io/tls' (first, sorted newest to oldest)<br />    A tls secret is used to define a TLS certificate that will be used to secure connections to the host. |  | Optional: \{\} <br /> |
| `extensionSelector` _[LabelSelector](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#labelselector-v1-meta)_ | extensionSelector selects the KDexHostExtensions in this namespace whose<br />contributions this host accepts. An extension applies only when it names<br />this host in spec.hostRef AND its labels match this selector. Unset accepts<br />none: extensions grant authority, so consent is explicit. An empty<br />selector (\{\}) accepts every extension that names this host. |  | Optional: \{\} <br /> |
| `themeRef` _[KDexObjectReference](#kdexobjectreference)_ | themeRef is a reference to the theme that should apply to all pages bound to this host. |  | Optional: \{\} <br /> |
| `translationRefs` _[KDexObjectReference](#kdexobjectreference) array_ | translationRefs is an array of references to KDexTranslation or KDexClusterTranslation resources that define the translations that should apply to this host. |  | Optional: \{\} <br /> |
| `helm` _[HelmConfig](#helmconfig)_ | helm holds the Helm configuration for the host. |  | Optional: \{\} <br /> |
| `utilityPages` _[UtilityPages](#utilitypages)_ | utilityPages defines the utility pages (announcement, error, login) for the host. |  | Optional: \{\} <br /> |
| `announcementRef` _[LocalObjectReference](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#localobjectreference-v1-core)_ | announcementRef is a reference to the KDexInternalUtilityPage that provides the announcement page. |  | Optional: \{\} <br /> |
| `errorRef` _[LocalObjectReference](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#localobjectreference-v1-core)_ | errorRef is a reference to the KDexInternalUtilityPage that provides the error page. |  | Optional: \{\} <br /> |
| `loginRef` _[LocalObjectReference](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#localobjectreference-v1-core)_ | loginRef is a reference to the KDexInternalUtilityPage that provides the login page. |  | Optional: \{\} <br /> |
| `consentRef` _[LocalObjectReference](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#localobjectreference-v1-core)_ | consentRef is a reference to the KDexInternalUtilityPage that provides the consent page. |  | Optional: \{\} <br /> |
| `requiredBackends` _[KDexObjectReference](#kdexobjectreference) array_ | requiredBackends is a set of references to KDexApp or KDexScriptLibrary resources that specify a backend. |  | Optional: \{\} <br /> |
| `internalTranslationRefs` _[LocalObjectReference](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#localobjectreference-v1-core) array_ | internalTranslationRefs is a set of references to KDexInternalTranslation resources that specify a translation. |  | Optional: \{\} <br /> |
| `extensions` _[InternalHostExtension](#internalhostextension) array_ | extensions are the KDexHostExtensions the host applies, in application<br />order (weight, then name). Written by nexus-manager; see EffectiveAuth. |  | MaxItems: 32 <br />Optional: \{\} <br /> |


#### KDexInternalPackageReferences



KDexInternalPackageReferences is the Schema for the kdexinternalpackagereferences API

KDexInternalPackageReferences is the resource used to collect and drive the build and packaging of the complete set of npm
modules referenced by all the resources associated with a given KDexHost. This resource is internally generated and
managed and not meant for end users.



_Appears in:_
- [KDexInternalPackageReferencesList](#kdexinternalpackagereferenceslist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexInternalPackageReferences` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexInternalPackageReferencesSpec](#kdexinternalpackagereferencesspec)_ | spec defines the desired state of KDexInternalPackageReferences |  | Required: \{\} <br /> |


#### KDexInternalPackageReferencesList



KDexInternalPackageReferencesList contains a list of KDexInternalPackageReferences





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexInternalPackageReferencesList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexInternalPackageReferences](#kdexinternalpackagereferences) array_ |  |  |  |


#### KDexInternalPackageReferencesSpec



KDexInternalPackageReferencesSpec defines the desired state of KDexInternalPackageReferences



_Appears in:_
- [KDexInternalPackageReferences](#kdexinternalpackagereferences)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `hostRef` _[LocalObjectReference](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#localobjectreference-v1-core)_ | hostRef is a reference to the KDexHost that this internal package references is for. |  | Required: \{\} <br /> |
| `packageReferences` _[PackageReference](#packagereference) array_ |  |  | MinItems: 1 <br /> |


#### KDexInternalTranslation



KDexInternalTranslation is the Schema for the kdexinternaltranslations API



_Appears in:_
- [KDexInternalTranslationList](#kdexinternaltranslationlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexInternalTranslation` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexInternalTranslationSpec](#kdexinternaltranslationspec)_ | spec defines the desired state of KDexInternalTranslation |  | Required: \{\} <br /> |


#### KDexInternalTranslationList



KDexInternalTranslationList contains a list of KDexInternalTranslation





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexInternalTranslationList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexInternalTranslation](#kdexinternaltranslation) array_ |  |  |  |


#### KDexInternalTranslationSpec







_Appears in:_
- [KDexInternalTranslation](#kdexinternaltranslation)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `translations` _[Translation](#translation) array_ | translations is an array of objects where each one specifies a language (lang) and a map (keysAndValues) consisting of key/value pairs. If the lang property is not unique in the array and its keysAndValues map contains the same keys, the last one takes precedence. |  | MaxItems: 32 <br />MinItems: 1 <br />Required: \{\} <br /> |
| `hostRef` _[LocalObjectReference](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#localobjectreference-v1-core)_ | hostRef is a reference to the KDexInternalHost that this translation belongs to. |  | Required: \{\} <br /> |


#### KDexInternalUtilityPage



KDexInternalUtilityPage is the Schema for the kdexinternalutilitypages API

A KDexInternalUtilityPage is an internal resource used to instantiate access to a utility page for a specific host.
It is created by the KDex Host controller based on either a specific KDexUtilityPage/KDexClusterUtilityPage reference
or a default system-wide utility page.



_Appears in:_
- [KDexInternalUtilityPageList](#kdexinternalutilitypagelist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexInternalUtilityPage` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexInternalUtilityPageSpec](#kdexinternalutilitypagespec)_ | spec defines the desired state of KDexInternalUtilityPage |  | Required: \{\} <br /> |


#### KDexInternalUtilityPageList



KDexInternalUtilityPageList contains a list of KDexInternalUtilityPage





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexInternalUtilityPageList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexInternalUtilityPage](#kdexinternalutilitypage) array_ |  |  |  |


#### KDexInternalUtilityPageSpec



KDexInternalUtilityPageSpec defines the desired state of KDexInternalUtilityPage



_Appears in:_
- [KDexInternalUtilityPage](#kdexinternalutilitypage)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[KDexUtilityPageType](#kdexutilitypagetype)_ | type indicates the purpose of this utility page. |  | Enum: [Announcement Consent Error Login] <br />Required: \{\} <br /> |
| `contentEntries` _[ContentEntry](#contententry) array_ | contentEntries is a set of content entries to bind to this page. They may be either raw HTML fragments or KDexApp references. |  | ExactlyOneOf: [appRef rawHTML] <br />MaxItems: 8 <br />MinItems: 1 <br />Required: \{\} <br /> |
| `overrideFooterRef` _[KDexObjectReference](#kdexobjectreference)_ | overrideFooterRef is an optional reference to a KDexPageFooter resource. If not specified, the footer from the archetype will be used. |  | Optional: \{\} <br /> |
| `overrideHeaderRef` _[KDexObjectReference](#kdexobjectreference)_ | overrideHeaderRef is an optional reference to a KDexPageHeader resource. If not specified, the header from the archetype will be used. |  | Optional: \{\} <br /> |
| `overrideNavigationRefs` _object (keys:string, values:[KDexObjectReference](#kdexobjectreference))_ | overrideNavigationRefs is an optional map of keyed navigation object references. When not empty, the 'main' key must be specified. These navigations will be merged with the navigations from the archetype. |  | MaxProperties: 10 <br />Optional: \{\} <br /> |
| `pageArchetypeRef` _[KDexObjectReference](#kdexobjectreference)_ | pageArchetypeRef is a reference to the KDexPageArchetype that this binding is for. If not specified a default will be used. If no default is found the page will be considered degraded. |  | Optional: \{\} <br /> |
| `scriptLibraryRef` _[KDexObjectReference](#kdexobjectreference)_ | scriptLibraryRef is an optional reference to a KDexScriptLibrary resource. |  | Optional: \{\} <br /> |
| `hostRef` _[LocalObjectReference](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#localobjectreference-v1-core)_ | hostRef is a reference to the KDexInternalHost that this utility page belongs to. |  | Required: \{\} <br /> |


#### KDexNamespacedTranslationSpec



KDexNamespacedTranslationSpec is the spec of a namespaced KDexTranslation: the
shared translation content plus an optional self-attachment to a host.

It is a separate type from KDexTranslationSpec, because that type is also the
spec of KDexClusterTranslation (which cannot name a namespaced host) and is
inlined into KDexInternalTranslationSpec next to that kind's own hostRef.



_Appears in:_
- [KDexTranslation](#kdextranslation)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `translations` _[Translation](#translation) array_ | translations is an array of objects where each one specifies a language (lang) and a map (keysAndValues) consisting of key/value pairs. If the lang property is not unique in the array and its keysAndValues map contains the same keys, the last one takes precedence. |  | MaxItems: 32 <br />MinItems: 1 <br />Required: \{\} <br /> |
| `hostRef` _[LocalObjectReference](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#localobjectreference-v1-core)_ | hostRef optionally attaches this translation to the named KDexHost in the<br />same namespace, in addition to any host that lists it in<br />spec.translationRefs. When two translations attached to one host define the<br />same language and key, precedence from lowest to highest is: the default<br />translation, self-attached translations (by name), then the host's<br />translationRefs (in list order). |  | Optional: \{\} <br /> |


#### KDexObjectReference







_Appears in:_
- [Builder](#builder)
- [ContentEntry](#contententry)
- [ContentEntryApp](#contententryapp)
- [KDexHostSpec](#kdexhostspec)
- [KDexInternalHostSpec](#kdexinternalhostspec)
- [KDexInternalUtilityPageSpec](#kdexinternalutilitypagespec)
- [KDexPageArchetypeSpec](#kdexpagearchetypespec)
- [KDexPageFooterSpec](#kdexpagefooterspec)
- [KDexPageHeaderSpec](#kdexpageheaderspec)
- [KDexPageNavigationSpec](#kdexpagenavigationspec)
- [KDexPageSpec](#kdexpagespec)
- [KDexThemeSpec](#kdexthemespec)
- [KDexUtilityPageSpec](#kdexutilitypagespec)
- [PackageReference](#packagereference)
- [RewriteSpec](#rewritespec)
- [UtilityPages](#utilitypages)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name of the referent. |  | Required: \{\} <br /> |
| `kind` _string_ | Kind is the type of resource being referenced |  | Required: \{\} <br /> |
| `namespace` _string_ | Namespace, if set, causes the lookup for the namespace scoped Kind of the referent to use the specified<br />namespace. If not set, the namespace of the resource will be used to lookup the namespace scoped Kind of the<br />referent. A namespace other than the referrer's own must be listed in the KDexHost's spec.referenceNamespaces,<br />or the reference is refused.<br />If the referring resource is cluster scoped, this field is ignored.<br />Defaulted to nil. |  | Optional: \{\} <br /> |


#### KDexObjectStatus







_Appears in:_
- [KDexFaaSAdaptorStatus](#kdexfaasadaptorstatus)
- [KDexFunctionStatus](#kdexfunctionstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed for this resource. It corresponds to the<br />resource's generation, which is updated on mutation by the API Server. |  | Optional: \{\} <br /> |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#condition-v1-meta) array_ | conditions represent the current state of the resource.<br />Each condition has a unique type and reflects the status of a specific aspect of the resource.<br />Standard condition types include:<br />- "Progressing": the resource is being created or updated<br />- "Ready": the resource is fully functional<br />- "Degraded": the resource failed to reach or maintain its desired state<br />The status of each condition is one of True, False, or Unknown. |  | Optional: \{\} <br /> |
| `attributes` _object (keys:string, values:string)_ | attributes hold state of the resource as key/value pairs. |  | MaxProperties: 64 <br />Optional: \{\} <br /> |


#### KDexPage



KDexPage is the Schema for the kdexpages API

A KDexPage defines a web page under a KDexHost. It brings together various reusable components like
KDexPageArchetype, KDexPageFooter, KDexPageHeader, KDexPageNavigation, KDexScriptLibrary, KDexTheme and content
components like raw HTML or KDexApps and KDexTranslations to produce internationalized, rendered HTML pages.



_Appears in:_
- [KDexPageList](#kdexpagelist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexPage` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexPageSpec](#kdexpagespec)_ | spec defines the desired state of KDexPage |  | Required: \{\} <br /> |


#### KDexPageArchetype



KDexPageArchetype is the Schema for the kdexpagearchetypes API

A KDexPageArchetype defines a reusable archetype from which web pages can be derived. When creating a KDexPage
(i.e. a web page) a developer states which archetype is to be used. This allows the structure to be decoupled from
the content.



_Appears in:_
- [KDexPageArchetypeList](#kdexpagearchetypelist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexPageArchetype` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexPageArchetypeSpec](#kdexpagearchetypespec)_ | spec defines the desired state of KDexPageArchetype |  | Required: \{\} <br /> |


#### KDexPageArchetypeList



KDexPageArchetypeList contains a list of KDexPageArchetype





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexPageArchetypeList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexPageArchetype](#kdexpagearchetype) array_ |  |  |  |


#### KDexPageArchetypeSpec



KDexPageArchetypeSpec defines the desired state of KDexPageArchetype



_Appears in:_
- [KDexClusterPageArchetype](#kdexclusterpagearchetype)
- [KDexPageArchetype](#kdexpagearchetype)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `content` _string_ | content is a Go HTML template (using delimiters '[[' and ']]') that defines the structure of an HTML page. |  | MinLength: 5 <br />Required: \{\} <br /> |
| `defaultFooterRef` _[KDexObjectReference](#kdexobjectreference)_ | defaultFooterRef is an optional reference to a KDexPageFooter resource. If not specified, no footer will be displayed. Use the `.Footer` property to position its content in the template. |  | Optional: \{\} <br /> |
| `defaultHeaderRef` _[KDexObjectReference](#kdexobjectreference)_ | defaultHeaderRef is an optional reference to a KDexPageHeader resource. If not specified, no header will be displayed. Use the `.Header` property to position its content in the template. |  | Optional: \{\} <br /> |
| `defaultNavigationRefs` _object (keys:string, values:[KDexObjectReference](#kdexobjectreference))_ | defaultNavigationRefs is an optional map of keyed navigation object references. Use `.Navigation.<key>` to position the navigation's content in the template. When not empty, the 'main' key must be specified. |  | MaxProperties: 10 <br />Optional: \{\} <br /> |
| `scriptLibraryRef` _[KDexObjectReference](#kdexobjectreference)_ | scriptLibraryRef is an optional reference to a KDexScriptLibrary resource. |  | Optional: \{\} <br /> |


#### KDexPageFooter



KDexPageFooter is the Schema for the kdexpagefooters API

A KDexPageFooter is a reusable footer component for composing KDexPages. It can specify a content template and
an associated KDexScriptLibrary for driving imperative logic that might be necessary to implement the footer.



_Appears in:_
- [KDexPageFooterList](#kdexpagefooterlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexPageFooter` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexPageFooterSpec](#kdexpagefooterspec)_ | spec defines the desired state of KDexPageFooter |  | Required: \{\} <br /> |


#### KDexPageFooterList



KDexPageFooterList contains a list of KDexPageFooter





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexPageFooterList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexPageFooter](#kdexpagefooter) array_ |  |  |  |


#### KDexPageFooterSpec



KDexPageFooterSpec defines the desired state of KDexPageFooter



_Appears in:_
- [KDexClusterPageFooter](#kdexclusterpagefooter)
- [KDexPageFooter](#kdexpagefooter)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `content` _string_ | content is a Go HTML template (using delimiters '[[' and ']]') that defines the content of an App Server page footer section. Use the `.Footer` property to position its content in the template. |  | MinLength: 5 <br />Required: \{\} <br /> |
| `scriptLibraryRef` _[KDexObjectReference](#kdexobjectreference)_ | scriptLibraryRef is an optional reference to a KDexScriptLibrary resource. |  | Optional: \{\} <br /> |


#### KDexPageHeader



KDexPageHeader is the Schema for the kdexpageheaders API

A KDexPageHeader is a reusable header component for composing KDexPages. It can specify a content template and
an associated KDexScriptLibrary for driving imperative logic that might be necessary to implement the header.



_Appears in:_
- [KDexPageHeaderList](#kdexpageheaderlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexPageHeader` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexPageHeaderSpec](#kdexpageheaderspec)_ | spec defines the desired state of KDexPageHeader |  | Required: \{\} <br /> |


#### KDexPageHeaderList



KDexPageHeaderList contains a list of KDexPageHeader





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexPageHeaderList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexPageHeader](#kdexpageheader) array_ |  |  |  |


#### KDexPageHeaderSpec



KDexPageHeaderSpec defines the desired state of KDexPageHeader



_Appears in:_
- [KDexClusterPageHeader](#kdexclusterpageheader)
- [KDexPageHeader](#kdexpageheader)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `content` _string_ | content is a Go HTML template (using delimiters '[[' and ']]') that defines the content of an App Server page header section. Use the `.Header` property to position its content in the template. |  | MinLength: 5 <br />Required: \{\} <br /> |
| `scriptLibraryRef` _[KDexObjectReference](#kdexobjectreference)_ | scriptLibraryRef is an optional reference to a KDexScriptLibrary resource. |  | Optional: \{\} <br /> |


#### KDexPageList



KDexPageList contains a list of KDexPage





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexPageList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexPage](#kdexpage) array_ |  |  |  |


#### KDexPageNavigation



KDexPageNavigation is the Schema for the kdexpagenavigations API

A KDexPageNavigation is a reusable navigation component for composing KDexPages. It can specify a content
template and an associated KDexScriptLibrary for driving imperative logic that might be necessary to implement the
navigation.



_Appears in:_
- [KDexPageNavigationList](#kdexpagenavigationlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexPageNavigation` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexPageNavigationSpec](#kdexpagenavigationspec)_ | spec defines the desired state of KDexPageNavigation |  | Required: \{\} <br /> |


#### KDexPageNavigationList



KDexPageNavigationList contains a list of KDexPageNavigation





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexPageNavigationList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexPageNavigation](#kdexpagenavigation) array_ |  |  |  |


#### KDexPageNavigationSpec



KDexPageNavigationSpec defines the desired state of KDexPageNavigation



_Appears in:_
- [KDexClusterPageNavigation](#kdexclusterpagenavigation)
- [KDexPageNavigation](#kdexpagenavigation)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `content` _string_ | content is a Go HTML template (using delimiters '[[' and ']]') that defines the content of an App Server page navigation. Use the `.Navigation["<name>"]` property to position its content in the template. |  | MinLength: 5 <br />Required: \{\} <br /> |
| `scriptLibraryRef` _[KDexObjectReference](#kdexobjectreference)_ | scriptLibraryRef is an optional reference to a KDexScriptLibrary resource. |  | Optional: \{\} <br /> |


#### KDexPageSpec



KDexPageSpec defines the desired state of KDexPage



_Appears in:_
- [KDexPage](#kdexpage)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `contentEntries` _[ContentEntry](#contententry) array_ | contentEntries is a set of content entries to bind to this page. They may be either raw HTML fragments or KDexApp references. |  | ExactlyOneOf: [appRef rawHTML] <br />MaxItems: 32 <br />Optional: \{\} <br /> |
| `hostRef` _[LocalObjectReference](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#localobjectreference-v1-core)_ | hostRef is a reference to the KDexHost that this binding is for. |  | Required: \{\} <br /> |
| `label` _string_ | label is the value used in menus and page titles before localization occurs (or when no translation exists for the current language). |  | MaxLength: 256 <br />MinLength: 3 <br />Required: \{\} <br /> |
| `tags` _[Tag](#tag) array_ | Tags are used for grouping and searching functions. |  | MaxItems: 16 <br />Optional: \{\} <br /> |
| `contact` _[ContactInfo](#contactinfo)_ | Contact provides contact information for the function's owner. |  | Optional: \{\} <br /> |
| `navigationHints` _[NavigationHints](#navigationhints)_ | navigationHints are optional navigation properties that if omitted result in the page being hidden from the navigation. |  | Optional: \{\} <br /> |
| `overrideFooterRef` _[KDexObjectReference](#kdexobjectreference)_ | overrideFooterRef is an optional reference to a KDexPageFooter resource. If not specified, the footer from the archetype will be used. |  | Optional: \{\} <br /> |
| `overrideHeaderRef` _[KDexObjectReference](#kdexobjectreference)_ | overrideHeaderRef is an optional reference to a KDexPageHeader resource. If not specified, the header from the archetype will be used. |  | Optional: \{\} <br /> |
| `overrideNavigationRefs` _object (keys:string, values:[KDexObjectReference](#kdexobjectreference))_ | overrideNavigationRefs is an optional map of keyed navigation object references. When not empty, the 'main' key must be specified. These navigations will be merged with the navigations from the archetype. |  | MaxProperties: 10 <br />Optional: \{\} <br /> |
| `pageArchetypeRef` _[KDexObjectReference](#kdexobjectreference)_ | pageArchetypeRef is a reference to the KDexPageArchetype that this binding is for. If not specified a default will be used. If no default is found the page will be considered degraded. |  | Optional: \{\} <br /> |
| `parentPageRef` _[LocalObjectReference](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#localobjectreference-v1-core)_ | parentPageRef is a reference to the KDexPage bellow which this page will appear in the main navigation. If not set, the page will be placed in the top level of the navigation. |  | Optional: \{\} <br /> |
| `basePath` _string_ | basePath is the shortest path by which the page may be accessed. It must not contain path parameters. This path will be used in site navigation. For a localized page (the default) it is also registered under a literal "/<lang>" prefix for every non-default language. |  | Pattern: `^/` <br />Required: \{\} <br /> |
| `patternPath` _string_ | patternPath, which must be prefixed by BasePath, is an extension of basePath that adds pattern matching as defined by https://pkg.go.dev/net/http#hdr-Patterns-ServeMux. For a localized page it is also registered under a literal "/<lang>" prefix for every non-default language. Not allowed on a text page (mimeType set). |  | Optional: \{\} <br /> |
| `scriptLibraryRef` _[KDexObjectReference](#kdexobjectreference)_ | scriptLibraryRef is an optional reference to a KDexScriptLibrary resource. |  | Optional: \{\} <br /> |
| `security` _[SecurityRequirement](#securityrequirement)_ | Optional security requirements that override top-level security. |  |  |
| `localized` _boolean_ | localized controls whether language-prefixed routes (/<lang>/…) are<br />registered for this page. Default true. Set false for a page that must live<br />at exactly one path (robots.txt, llms.txt, sitemap.xml). | true | Optional: \{\} <br /> |
| `mimeType` _string_ | mimeType, when set, serves the page as a raw text document of this type<br />instead of composing HTML from an archetype. |  | Enum: [txt json yaml markdown xml] <br />Optional: \{\} <br /> |
| `body` _string_ | body is the content served when mimeType is set. It runs through the same<br />[[ ]] template + translation pipeline as a rawHTML content entry. |  | MaxLength: 65536 <br />Optional: \{\} <br /> |
| `rewrite` _[RewriteSpec](#rewritespec)_ | rewrite, when set, makes this page an internal alias of another KDexPage or KDexFunction on the same host. Mutually exclusive with contentEntries and mimeType/body. |  | Optional: \{\} <br /> |


#### KDexRole



KDexRole is the Schema for the kdexroles API



_Appears in:_
- [KDexRoleList](#kdexrolelist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexRole` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexRoleSpec](#kdexrolespec)_ | spec defines the desired state of KDexRole |  | Required: \{\} <br /> |


#### KDexRoleBinding



KDexRoleBinding is the Schema for the kdexrolebindings API



_Appears in:_
- [KDexRoleBindingList](#kdexrolebindinglist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexRoleBinding` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexRoleBindingSpec](#kdexrolebindingspec)_ | spec defines the desired state of KDexRoleBinding |  | Required: \{\} <br /> |


#### KDexRoleBindingList



KDexRoleBindingList contains a list of KDexRoleBinding





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexRoleBindingList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexRoleBinding](#kdexrolebinding) array_ |  |  |  |


#### KDexRoleBindingSpec



KDexRoleBindingSpec defines the desired state of KDexRoleBinding



_Appears in:_
- [KDexRoleBinding](#kdexrolebinding)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `hostRef` _[LocalObjectReference](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#localobjectreference-v1-core)_ | hostRef is a reference to the KDexHost that this binding is for. |  | Required: \{\} <br /> |
| `roles` _string array_ | roles is a list of KDexRole names bound to this subject. |  | MinItems: 1 <br />Required: \{\} <br /> |
| `subject` _string_ | subject is the subject identifier. It should be from the OIDC provider (e.g. Google).<br />However, if the ServiceAccount referenced by the host has secrets attached labelled with<br />"kdex.dev/secret-type=subject" then it contains a local identity managed<br />through the Secret.<br />subject must be non-empty. It accepts the host-manager matcher's three<br />forms: an exact identifier (OIDC/local "sub"), the "*" wildcard (match<br />any subject), or a "/regex/" slash-delimited Go regex. minLength=1<br />admits "*" and short identifiers; the previous minLength=5 wrongly<br />rejected the documented "*" wildcard and any sub-5-char username.<br />See kdex-tech/kdex-crds#3.<br />To restrict a "*" or "/regex/" subject to a kind of principal, use<br />subjectKinds. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `subjectKinds` _[SubjectKind](#subjectkind) array_ | subjectKinds restricts the binding to subjects of the listed kinds.<br />When absent, the binding applies to a subject of any kind.<br />"User" is a human (OIDC or local identity), including the tokens a<br />dynamically registered (DCR) app holds on a person's behalf; "Client"<br />is an operator-configured auth client acting as itself<br />(client_credentials). When the subject's kind is not listed, the<br />binding does not contribute. "ServiceAccount" is the reserved next kind. |  | Enum: [User Client] <br />MaxItems: 8 <br />MinItems: 1 <br />Optional: \{\} <br /> |


#### KDexRoleList



KDexRoleList contains a list of KDexRole





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexRoleList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexRole](#kdexrole) array_ |  |  |  |


#### KDexRoleSpec



KDexRoleSpec defines the desired state of KDexRole



_Appears in:_
- [KDexRole](#kdexrole)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `hostRef` _[LocalObjectReference](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#localobjectreference-v1-core)_ | hostRef is a reference to the KDexHost that this binding is for. |  | Required: \{\} <br /> |
| `rules` _[PolicyRule](#policyrule) array_ | Rules holds all the PolicyRules for this KDexRole |  | MaxItems: 64 <br />MinItems: 1 <br />Required: \{\} <br /> |


#### KDexScriptLibrary



KDexScriptLibrary is the Schema for the kdexscriptlibraries API

A KDexScriptLibrary is a reusable collection of JavaScript for powering the imperative aspects of KDexPages.
Most other components of the model are able to reference KDexScriptLibrary as well in order to encapsulate component
specific logic.



_Appears in:_
- [KDexScriptLibraryList](#kdexscriptlibrarylist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexScriptLibrary` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexScriptLibrarySpec](#kdexscriptlibraryspec)_ | spec defines the desired state of KDexScriptLibrary |  | Required: \{\} <br /> |


#### KDexScriptLibraryList



KDexScriptLibraryList contains a list of KDexScriptLibrary





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexScriptLibraryList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexScriptLibrary](#kdexscriptlibrary) array_ |  |  |  |


#### KDexScriptLibrarySpec



KDexScriptLibrarySpec defines the desired state of KDexScriptLibrary



_Appears in:_
- [KDexClusterScriptLibrary](#kdexclusterscriptlibrary)
- [KDexScriptLibrary](#kdexscriptlibrary)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `packageReference` _[PackageReference](#packagereference)_ | packageReference specifies the name and version of an NPM package that contains the script. The package.json must describe an ES module. |  | Optional: \{\} <br /> |
| `scripts` _[ScriptDef](#scriptdef) array_ | scripts is a set of script references. They may contain URLs that point to resources hosted at some public address, npm module references or they may contain tag contents. |  | ExactlyOneOf: [script scriptSrc] <br />MaxItems: 8 <br />Optional: \{\} <br /> |
| `ingressPath` _string_ | ingressPath is a prefix beginning with '/-/' plus additional characters. This indicates where in the Ingress/HTTPRoute the Backend will be mounted.<br />This value is determined by the implementation that embeds the Backend and cannot be changed. |  | Optional: \{\} <br />Pattern: `^/-/.+` <br /> |
| `env` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#envvar-v1-core) array_ | env is an optional list of environment variables to set in the container. |  | Optional: \{\} <br /> |
| `replicas` _integer_ | replicas is the number of desired pods. This is a pointer to distinguish between explicit<br />zero and not specified. Defaults to 1. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#resourcerequirements-v1-core)_ | resources defines the compute resources required by the container.<br />More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/ |  | Optional: \{\} <br /> |
| `serverImage` _string_ | serverImage is the name of Backend image.<br />More info: https://kubernetes.io/docs/concepts/containers/images |  | MinLength: 5 <br />Optional: \{\} <br /> |
| `serverImagePullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#pullpolicy-v1-core)_ | Policy for pulling the Backend server image. Possible values are:<br />Always: the kubelet always attempts to pull the reference. Container creation will fail If the pull fails.<br />Never: the kubelet never pulls the reference and only uses a local image or artifact. Container creation will fail if the reference isn't present.<br />IfNotPresent: the kubelet pulls if the reference isn't already present on disk. Container creation will fail if the reference isn't present and the pull fails.<br />Defaults to Always if :latest tag is specified, or IfNotPresent otherwise. |  | Optional: \{\} <br /> |
| `staticImage` _string_ | staticImage is the name of an OCI image that contains static resources that will be served by the Backend. This may not apply if the serverImage is set to a custom implementation.<br />More info: https://kubernetes.io/docs/concepts/containers/images |  | MinLength: 5 <br />Optional: \{\} <br /> |
| `staticImagePullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#pullpolicy-v1-core)_ | Policy for pulling the OCI theme image. Possible values are:<br />Always: the kubelet always attempts to pull the reference. Container creation will fail If the pull fails.<br />Never: the kubelet never pulls the reference and only uses a local image or artifact. Container creation will fail if the reference isn't present.<br />IfNotPresent: the kubelet pulls if the reference isn't already present on disk. Container creation will fail if the reference isn't present and the pull fails.<br />Defaults to Always if :latest tag is specified, or IfNotPresent otherwise. |  | Optional: \{\} <br /> |


#### KDexTheme



KDexTheme is the Schema for the kdexthemes API

A KDexTheme is a reusable collection of design styles and associated digital assets necessary for providing the
visual aspects of KDexPages decoupling appearance from structure and content.



_Appears in:_
- [KDexThemeList](#kdexthemelist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexTheme` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexThemeSpec](#kdexthemespec)_ | spec defines the desired state of KDexTheme |  | Required: \{\} <br /> |


#### KDexThemeList



KDexThemeList contains a list of KDexTheme





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexThemeList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexTheme](#kdextheme) array_ |  |  |  |


#### KDexThemeSpec



KDexThemeSpec defines the desired state of KDexTheme



_Appears in:_
- [KDexClusterTheme](#kdexclustertheme)
- [KDexTheme](#kdextheme)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `assets` _[Assets](#assets)_ | assets is a set of elements that define a portable set of design rules. |  | ExactlyOneOf: [linkHref metaId style] <br />MaxItems: 32 <br /> |
| `scriptLibraryRef` _[KDexObjectReference](#kdexobjectreference)_ | scriptLibraryRef is an optional reference to a KDexScriptLibrary resource. |  | Optional: \{\} <br /> |
| `ingressPath` _string_ | ingressPath is a prefix beginning with '/-/' plus additional characters. This indicates where in the Ingress/HTTPRoute the Backend will be mounted.<br />This value is determined by the implementation that embeds the Backend and cannot be changed. |  | Optional: \{\} <br />Pattern: `^/-/.+` <br /> |
| `env` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#envvar-v1-core) array_ | env is an optional list of environment variables to set in the container. |  | Optional: \{\} <br /> |
| `replicas` _integer_ | replicas is the number of desired pods. This is a pointer to distinguish between explicit<br />zero and not specified. Defaults to 1. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#resourcerequirements-v1-core)_ | resources defines the compute resources required by the container.<br />More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/ |  | Optional: \{\} <br /> |
| `serverImage` _string_ | serverImage is the name of Backend image.<br />More info: https://kubernetes.io/docs/concepts/containers/images |  | MinLength: 5 <br />Optional: \{\} <br /> |
| `serverImagePullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#pullpolicy-v1-core)_ | Policy for pulling the Backend server image. Possible values are:<br />Always: the kubelet always attempts to pull the reference. Container creation will fail If the pull fails.<br />Never: the kubelet never pulls the reference and only uses a local image or artifact. Container creation will fail if the reference isn't present.<br />IfNotPresent: the kubelet pulls if the reference isn't already present on disk. Container creation will fail if the reference isn't present and the pull fails.<br />Defaults to Always if :latest tag is specified, or IfNotPresent otherwise. |  | Optional: \{\} <br /> |
| `staticImage` _string_ | staticImage is the name of an OCI image that contains static resources that will be served by the Backend. This may not apply if the serverImage is set to a custom implementation.<br />More info: https://kubernetes.io/docs/concepts/containers/images |  | MinLength: 5 <br />Optional: \{\} <br /> |
| `staticImagePullPolicy` _[PullPolicy](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#pullpolicy-v1-core)_ | Policy for pulling the OCI theme image. Possible values are:<br />Always: the kubelet always attempts to pull the reference. Container creation will fail If the pull fails.<br />Never: the kubelet never pulls the reference and only uses a local image or artifact. Container creation will fail if the reference isn't present.<br />IfNotPresent: the kubelet pulls if the reference isn't already present on disk. Container creation will fail if the reference isn't present and the pull fails.<br />Defaults to Always if :latest tag is specified, or IfNotPresent otherwise. |  | Optional: \{\} <br /> |


#### KDexTranslation



KDexTranslation is the Schema for the kdextranslations API

KDexTranslations allow KDexPages to be internationalized by making translations available in as many languages
as necessary.



_Appears in:_
- [KDexTranslationList](#kdextranslationlist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexTranslation` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexNamespacedTranslationSpec](#kdexnamespacedtranslationspec)_ | spec defines the desired state of KDexTranslation |  | Required: \{\} <br /> |


#### KDexTranslationList



KDexTranslationList contains a list of KDexTranslation





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexTranslationList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexTranslation](#kdextranslation) array_ |  |  |  |


#### KDexTranslationSpec



KDexTranslationSpec defines the desired state of KDexTranslation



_Appears in:_
- [KDexClusterTranslation](#kdexclustertranslation)
- [KDexInternalTranslationSpec](#kdexinternaltranslationspec)
- [KDexNamespacedTranslationSpec](#kdexnamespacedtranslationspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `translations` _[Translation](#translation) array_ | translations is an array of objects where each one specifies a language (lang) and a map (keysAndValues) consisting of key/value pairs. If the lang property is not unique in the array and its keysAndValues map contains the same keys, the last one takes precedence. |  | MaxItems: 32 <br />MinItems: 1 <br />Required: \{\} <br /> |


#### KDexUtilityPage



KDexUtilityPage is the Schema for the kdexutilitypages API

A KDexUtilityPage defines a utility page (Announcement, Error, Login) that can be referenced by a KDexHost.
It shares much of its structure with KDexPage but is specialized for system-level pages that do not
necessarily sit within the standard site navigation tree.



_Appears in:_
- [KDexUtilityPageList](#kdexutilitypagelist)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexUtilityPage` | | |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  | Optional: \{\} <br /> |
| `spec` _[KDexUtilityPageSpec](#kdexutilitypagespec)_ | spec defines the desired state of KDexUtilityPage |  | Required: \{\} <br /> |


#### KDexUtilityPageList



KDexUtilityPageList contains a list of KDexUtilityPage





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `kdex.dev/v1alpha1` | | |
| `kind` _string_ | `KDexUtilityPageList` | | |
| `metadata` _[ListMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#listmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `items` _[KDexUtilityPage](#kdexutilitypage) array_ |  |  |  |


#### KDexUtilityPageSpec



KDexUtilityPageSpec defines the desired state of KDexUtilityPage



_Appears in:_
- [KDexClusterUtilityPage](#kdexclusterutilitypage)
- [KDexInternalUtilityPageSpec](#kdexinternalutilitypagespec)
- [KDexUtilityPage](#kdexutilitypage)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `type` _[KDexUtilityPageType](#kdexutilitypagetype)_ | type indicates the purpose of this utility page. |  | Enum: [Announcement Consent Error Login] <br />Required: \{\} <br /> |
| `contentEntries` _[ContentEntry](#contententry) array_ | contentEntries is a set of content entries to bind to this page. They may be either raw HTML fragments or KDexApp references. |  | ExactlyOneOf: [appRef rawHTML] <br />MaxItems: 8 <br />MinItems: 1 <br />Required: \{\} <br /> |
| `overrideFooterRef` _[KDexObjectReference](#kdexobjectreference)_ | overrideFooterRef is an optional reference to a KDexPageFooter resource. If not specified, the footer from the archetype will be used. |  | Optional: \{\} <br /> |
| `overrideHeaderRef` _[KDexObjectReference](#kdexobjectreference)_ | overrideHeaderRef is an optional reference to a KDexPageHeader resource. If not specified, the header from the archetype will be used. |  | Optional: \{\} <br /> |
| `overrideNavigationRefs` _object (keys:string, values:[KDexObjectReference](#kdexobjectreference))_ | overrideNavigationRefs is an optional map of keyed navigation object references. When not empty, the 'main' key must be specified. These navigations will be merged with the navigations from the archetype. |  | MaxProperties: 10 <br />Optional: \{\} <br /> |
| `pageArchetypeRef` _[KDexObjectReference](#kdexobjectreference)_ | pageArchetypeRef is a reference to the KDexPageArchetype that this binding is for. If not specified a default will be used. If no default is found the page will be considered degraded. |  | Optional: \{\} <br /> |
| `scriptLibraryRef` _[KDexObjectReference](#kdexobjectreference)_ | scriptLibraryRef is an optional reference to a KDexScriptLibrary resource. |  | Optional: \{\} <br /> |


#### KDexUtilityPageType

_Underlying type:_ _string_

KDexUtilityPageType defines the type of utility page.

_Validation:_
- Enum: [Announcement Consent Error Login]

_Appears in:_
- [KDexInternalUtilityPageSpec](#kdexinternalutilitypagespec)
- [KDexUtilityPageSpec](#kdexutilitypagespec)

| Field | Description |
| --- | --- |
| `Announcement` | AnnouncementUtilityPageType represents an announcement page.<br /> |
| `Error` | ErrorUtilityPageType represents an error page.<br /> |
| `Consent` | ConsentUtilityPageType represents an OAuth consent page.<br /> |
| `Login` | LoginUtilityPageType represents a login page.<br /> |


#### Metadata



KDexFunctionMetadata defines the metadata for the function.



_Appears in:_
- [KDexFunctionMetadata](#kdexfunctionmetadata)
- [KDexPageSpec](#kdexpagespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `tags` _[Tag](#tag) array_ | Tags are used for grouping and searching functions. |  | MaxItems: 16 <br />Optional: \{\} <br /> |
| `contact` _[ContactInfo](#contactinfo)_ | Contact provides contact information for the function's owner. |  | Optional: \{\} <br /> |


#### MintToken



MintToken configures the host's `mint_token` MCP capability — the
caller-driven minting of short-lived, attenuated, optionally bounded-use
host-audience JWTs surfaced on OAuth2-protected MCP functions. When nil or
enabled=false the tool is not advertised and mint calls are rejected.



_Appears in:_
- [Auth](#auth)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `enabled` _boolean_ | enabled turns the mint_token capability on for this host. |  | Optional: \{\} <br /> |
| `ttlCapSeconds` _integer_ | ttlCapSeconds is the hard server-side ceiling (and default) applied to a<br />requested ttl_seconds. Defaults to 60 when zero. | 60 | Minimum: 1 <br />Optional: \{\} <br /> |
| `usesCap` _integer_ | usesCap is the hard server-side ceiling applied to a requested uses count.<br />Defaults to 32 when zero. A value of 1 forces single-use for all grants. | 32 | Minimum: 1 <br />Optional: \{\} <br /> |
| `destructiveVerbs` _string array_ | destructiveVerbs lists entitlement verbs whose presence in a requested<br />entitlement forces uses=1 and the shortest ttl. Defaults to<br />["delete","own"] when nil. |  | Optional: \{\} <br /> |
| `urlDelivery` _boolean_ | urlDelivery permits minting a capability as a redeemable<br />/-/transfer/<handle> URL (delivery:"url") in addition to the default<br />bearer token. Off unless set: handing out a credential-less link is a<br />distinct risk from minting a bearer token, so a host opts in explicitly. |  | Optional: \{\} <br /> |
| `capabilityTtlCapSeconds` _integer_ | capabilityTtlCapSeconds is the server-side ttl ceiling applied ONLY to the<br />REST /-/capabilities/mint surface. The MCP mint_token tool always uses<br />ttlCapSeconds regardless of this field. When unset (zero) it falls back to<br />ttlCapSeconds, so a host that never sets it behaves exactly as before —<br />which is why this field, unlike ttlCapSeconds, carries no default: a<br />default of 60 would override the fall-back and cap the REST surface at 60<br />even where ttlCapSeconds is higher. The two surfaces exist for different<br />callers — the MCP tool mints short-lived bearers for immediate off-context<br />REST calls, while /-/capabilities/mint serves CI jobs and ops scripts that<br />legitimately need longer-lived capabilities — so a host can raise the REST<br />ceiling without loosening the MCP one. |  | Minimum: 1 <br />Optional: \{\} <br /> |


#### ModulePolicy

_Underlying type:_ _string_

ModulePolicy defines the policy for the use of JavaScript Modules.

_Validation:_
- Enum: [ExternalDependencies Loose ModulesRequired Strict]

_Appears in:_
- [KDexHostSpec](#kdexhostspec)
- [KDexInternalHostSpec](#kdexinternalhostspec)

| Field | Description |
| --- | --- |
| `Loose` | LooseModulePolicy means that a) JavaScript references are not required to be JavaScript modules and b) JavaScript references may contain embed dependencies.<br /> |
| `ExternalDependencies` | ExternalDependenciesModulePolicy means that a) JavaScript references are not required to be JavaScript modules and b) JavaScript references may not contain embed dependencies.<br /> |
| `ModulesRequired` | ModulesRequiredModulePolicy means that a) JavaScript references are required to be JavaScript modules and b) JavaScript references may contain embed dependencies.<br /> |
| `Strict` | StrictModulePolicy means that a) JavaScript references are required to be JavaScript modules and b) JavaScript references may not contain embed dependencies.<br /> |


#### NavigationHints







_Appears in:_
- [KDexPageSpec](#kdexpagespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `icon` _string_ | icon is the name of the icon to display next to the menu entry for this page. |  | Optional: \{\} <br /> |
| `weight` _[Quantity](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#quantity-resource-api)_ | weight is a property that influences the position of the page menu entry. Items at each level are sorted first by ascending weight and then ascending lexicographically. |  | Optional: \{\} <br /> |


#### OIDCProvider







_Appears in:_
- [Auth](#auth)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `oidcProviderURL` _string_ | oidcProviderURL is the ISSUER URL of the OIDC provider, e.g.<br />`https://accounts.google.com` -- NOT the discovery document URL.<br />The client appends `/.well-known/openid-configuration` to this value<br />itself, and then requires the `issuer` advertised in that document to<br />equal what was passed in. A discovery URL therefore fails twice over:<br />the doubled path 404s, and even if it resolved the issuer comparison<br />rejects it. |  | MaxLength: 2048 <br />Required: \{\} <br /> |
| `scopes` _string array_ | scopes is a list of additional OAuth 2.0 scopes to request from the<br />provider. They are appended to the always-requested `openid`, `profile`<br />and `email`.<br />These are SCOPES, not roles: a value here is sent to the provider in the<br />`scope` parameter, and most providers reject the whole authorization<br />request with `invalid_scope` when handed something they do not publish<br />in `scopes_supported`. Put role names in a KDexRoleBinding instead.<br />Include `offline_access` to ask the provider for a refresh token, which<br />lets the host re-derive the session from the provider on renewal instead<br />of replaying the claims captured at login -- and so notice an account<br />that has since been suspended or had its consent withdrawn. Requesting<br />it also forces a consent prompt on every login. |  | MaxItems: 32 <br />Optional: \{\} <br />items:MaxLength: 256 <br /> |
| `roleBindingClaim` _string_ | roleBindingClaim is the OIDC/identity claim whose value KDexRoleBinding.Subject<br />is matched against. Default "sub" preserves matching the opaque provider<br />subject. Set to "email" (with a provider like Google that issues an opaque<br />numeric sub) so operators can author bindings against a human-readable,<br />regex-matchable value (an exact address, or /@acme\.com$/). When the named<br />claim is absent or empty for a login (e.g. a local or PAT credential),<br />matching falls back to "sub". | sub | MaxLength: 256 <br />Optional: \{\} <br /> |
| `requireEmailVerified` _boolean_ | requireEmailVerified gates use of the email claim as the role-binding key on<br />email_verified == true in the login claims. It only has effect when<br />roleBindingClaim == "email". Unset defaults to TRUE (a pointer, so "unset"<br />resolves to the SECURE value rather than Go's zero-value false): an unverified<br />email is a role-authoring key an attacker could assert at a permissive IdP.<br />Google satisfies this automatically. Set explicitly to false only for a<br />trusted enterprise IdP that does not emit email_verified. |  | Optional: \{\} <br /> |


#### Observer







_Appears in:_
- [KDexFaaSAdaptorSpec](#kdexfaasadaptorspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `args` _string array_ | args is an optional array of arguments that will be passed to the generator command. |  | Optional: \{\} <br /> |
| `command` _string array_ | command is an optional array that contains the code generator command and any flags necessary. |  | Optional: \{\} <br /> |
| `image` _string_ | image is the image to use for observing the function state. |  | Required: \{\} <br /> |
| `env` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#envvar-v1-core) array_ | env is the environment variables to set in the observer. |  | Optional: \{\} <br /> |
| `schedule` _string_ | schedule is the schedule in Cron format, see https://en.wikipedia.org/wiki/Cron. | */5 * * * * | Optional: \{\} <br /> |
| `serviceAccountName` _string_ | serviceAccountName is the name of the service account to use for observing the function state. |  | Optional: \{\} <br /> |
| `maxBuildRetries` _integer_ | maxBuildRetries caps the number of auto-retries the observer<br />will fire for kpack Build pods that died from preemption signals<br />(spot eviction, node shutdown, voluntary disruption). Defaults<br />to 3 when nil. Set to 0 to disable observer-driven retries. |  | Minimum: 0 <br />Optional: \{\} <br /> |
| `retryCooldown` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#duration-v1-meta)_ | retryCooldown is the minimum interval between consecutive<br />observer-driven Build retries for the same KDexFunction.<br />Defaults to 4 * schedule (~20 min at the default "*/5 * * * *"<br />schedule). Use to dampen retry storms during a regional<br />preemption event. |  | Optional: \{\} <br /> |
| `nodeSelector` _object (keys:string, values:string)_ | nodeSelector is an optional map of node labels the observer<br />Job pods must match. When unset, observer pods schedule<br />wherever the cluster scheduler picks — typically wherever an<br />untainted amd64 node happens to be available, which may not<br />align with operator intent. |  | Optional: \{\} <br /> |
| `tolerations` _[Toleration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#toleration-v1-core) array_ | tolerations is an optional list of tolerations to apply to<br />observer Job pods. Use with NodeSelector to steer observers<br />to a specific tainted node pool (e.g. a per-env Spot<br />workload pool). |  | Optional: \{\} <br /> |


#### OpenAPI



OpenAPI holds the configuration for the host's OpenAPI support.



_Appears in:_
- [KDexHostSpec](#kdexhostspec)
- [KDexInternalHostSpec](#kdexinternalhostspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `typesToInclude` _[TypeToInclude](#typetoinclude) array_ | typesToInclude specifies which route types will be outputted to the OpenAPI endpoint. | [BACKEND FUNCTION PAGE SYSTEM] | Enum: [BACKEND FUNCTION PAGE SYSTEM] <br /> |


#### PackageReference



PackageReference specifies the name and version of an NPM package. Prefereably the package should be available from
the public npm registry. If the package is not available from the public npm registry, a secretRef should be
associated with the ServiceAccount named in ServiceAccountRef to authenticate to the npm registry.
That package must contain an ES module for use in the browser.



_Appears in:_
- [KDexAppSpec](#kdexappspec)
- [KDexInternalPackageReferencesSpec](#kdexinternalpackagereferencesspec)
- [KDexScriptLibrarySpec](#kdexscriptlibraryspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `exportMapping` _string_ | exportMapping is a mapping of the module's exports that will be used when the module import is written. e.g. `import [exportMapping] from [module_name];`. If exportMapping is not provided the module will be written as `import [module_name];` |  | Optional: \{\} <br /> |
| `name` _string_ | name contains a scoped npm package name. |  | Pattern: `^@[a-z0-9-~][a-z0-9-._~]*\/[a-z0-9-~][a-z0-9-._~]*$` <br />Required: \{\} <br /> |
| `registry` _string_ | registry is the URL of the NPM registry that holds the package. If not set the default registry will be used. |  | Optional: \{\} <br /> |
| `secretRef` _[KDexObjectReference](#kdexobjectreference)_ | secretRef is a reference to a secret containing authentication credentials for the NPM registry that holds the package.<br />The Secret must match the following:<br />- is annotated with 'kdex.dev/secret-type = npm' (single)<br />    - must contain key '.npmrc' (formatted as a complete .npmrc file)<br />    - the .npmrc file must contain a credential entry for the registry specified in the PackageReference<br />- is in the host's own namespace: secretRef.namespace is not supported (host-manager#242) |  | Optional: \{\} <br /> |
| `version` _string_ | version contains a specific npm package version. |  | Required: \{\} <br /> |


#### PathItem







_Appears in:_
- [API](#api)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `connect` _[RawExtension](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#rawextension-runtime-pkg)_ |  |  | Optional: \{\} <br />Type: object <br /> |
| `delete` _[RawExtension](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#rawextension-runtime-pkg)_ |  |  | Optional: \{\} <br />Type: object <br /> |
| `description` _string_ |  |  | Optional: \{\} <br /> |
| `get` _[RawExtension](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#rawextension-runtime-pkg)_ |  |  | Optional: \{\} <br />Type: object <br /> |
| `head` _[RawExtension](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#rawextension-runtime-pkg)_ |  |  | Optional: \{\} <br />Type: object <br /> |
| `options` _[RawExtension](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#rawextension-runtime-pkg)_ |  |  | Optional: \{\} <br />Type: object <br /> |
| `parameters` _[RawExtension](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#rawextension-runtime-pkg) array_ |  |  | Optional: \{\} <br /> |
| `patch` _[RawExtension](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#rawextension-runtime-pkg)_ |  |  | Optional: \{\} <br />Type: object <br /> |
| `post` _[RawExtension](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#rawextension-runtime-pkg)_ |  |  | Optional: \{\} <br />Type: object <br /> |
| `put` _[RawExtension](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#rawextension-runtime-pkg)_ |  |  | Optional: \{\} <br />Type: object <br /> |
| `summary` _string_ |  |  | Optional: \{\} <br /> |
| `trace` _[RawExtension](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#rawextension-runtime-pkg)_ |  |  | Optional: \{\} <br />Type: object <br /> |


#### Paths







_Appears in:_
- [KDexPageSpec](#kdexpagespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `basePath` _string_ | basePath is the shortest path by which the page may be accessed. It must not contain path parameters. This path will be used in site navigation. For a localized page (the default) it is also registered under a literal "/<lang>" prefix for every non-default language. |  | Pattern: `^/` <br />Required: \{\} <br /> |
| `patternPath` _string_ | patternPath, which must be prefixed by BasePath, is an extension of basePath that adds pattern matching as defined by https://pkg.go.dev/net/http#hdr-Patterns-ServeMux. For a localized page it is also registered under a literal "/<lang>" prefix for every non-default language. Not allowed on a text page (mimeType set). |  | Optional: \{\} <br /> |


#### PolicyRule



PolicyRule holds information that describes a policy rule, but does not
contain information about who the rule applies to or which namespace the
rule applies to.

A rule is exactly one shape: STRUCTURED (resources + verbs, optional
resourceNames) OR OPAQUE (scopes). This mirrors the union in Kubernetes RBAC
(resource rules vs. nonResourceURLs).



_Appears in:_
- [KDexRoleSpec](#kdexrolespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `resourceNames` _string array_ | resourceNames is an optional allow list of names that the rule applies to. An empty set means the rule applies to all instances of the resources.<br />A name must not contain ':', '\{' or '\}': a ':' would be read as a segment separator, and '\{name\}' looks like a requirement placeholder<br />but a grant is never bound, so it would only ever match the literal text. Percent-encode such characters as the entitlements<br />canonical encoding does (e.g. 'foo:bar' -> 'foo%3Abar'). A role cannot grant "the caller's own id"; that is a requirement<br />placeholder (x-entitlement-binding) checked against a concrete grant. |  | MaxItems: 64 <br />Optional: \{\} <br />items:MaxLength: 253 <br /> |
| `resources` _string array_ | resources is a list of resources this rule applies to. '*' represents all resources. Required for a structured rule; omit for an opaque (scopes) rule. |  | MaxItems: 64 <br />Optional: \{\} <br />items:MaxLength: 253 <br /> |
| `verbs` _string array_ | verbs is a list of verbs that apply to ALL the resources contained in this rule. '*' represents all verbs. Required for a structured rule; omit for an opaque (scopes) rule. |  | MaxItems: 64 <br />Optional: \{\} <br />items:MaxLength: 253 <br /> |
| `scopes` _string array_ | scopes is an optional list of OPAQUE capability entitlements granted verbatim (e.g. "vector_stores_create").<br />An opaque scope is colon-less: it matches a requirement by exact string only and is immune to wildcard grants,<br />so a context-less capability is never inherited via verbs:[all]. Mutually exclusive with resources / verbs / resourceNames. |  | MaxItems: 64 <br />Optional: \{\} <br />items:MaxLength: 253 <br /> |


#### Registries







_Appears in:_
- [KDexHostSpec](#kdexhostspec)
- [KDexInternalHostSpec](#kdexinternalhostspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `imageRegistry` _string_ | imageRegistry is the default image registry used by this host. If not set the value will be inherited from the default configuration.<br />Credentials should be provided as a Secret associated to the ServiceAccount referenced by spec.serviceAccountRef. |  | Optional: \{\} <br /> |
| `npmRegistry` _string_ | npmRegistry is the default npm registry used by this host. If not set the value will be inherited from the default configuration.<br />Credentials should be provided as a Secret associated to the ServiceAccount referenced by spec.serviceAccountRef. |  | Optional: \{\} <br /> |


#### RewriteSpec



RewriteSpec makes a KDexPage an internal alias of another KDexPage or
KDexFunction on the same host: the page's routes serve the target's response
without a redirect. See kdex-tech/host-manager#217.



_Appears in:_
- [KDexPageSpec](#kdexpagespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `targetRef` _[KDexObjectReference](#kdexobjectreference)_ | targetRef names the KDexPage or KDexFunction whose response this page serves. It is resolved in the page's own namespace; namespace is ignored. |  | Required: \{\} <br /> |
| `path` _string_ | path is joined to the target's basePath with exactly one '/'. \{name\} placeholders are substituted from this page's patternPath wildcards. Empty means the target's own registered route. |  | MaxLength: 512 <br />Optional: \{\} <br />Pattern: `^[^:?#]*$` <br /> |
| `canonical` _boolean_ | canonical, when true, adds `Link: <target URL>; rel="canonical"` so the alias does not compete with the target in search indexes. |  | Optional: \{\} <br /> |


#### Routing



Routing defines the desired routing configuration for the host.



_Appears in:_
- [KDexHostSpec](#kdexhostspec)
- [KDexInternalHostSpec](#kdexinternalhostspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `domains` _string array_ | domains are the names by which this host is addressed. The first domain listed is the preferred domain. The domains may contain wildcard prefix in the form '*.'. Longest match always wins. |  | MinItems: 1 <br />Required: \{\} <br /> |
| `ingressClassName` _string_ | ingressClassName is the name of an IngressClass cluster resource. Ingress<br />controller implementations use this field to know whether they should be<br />serving this Ingress resource, by a transitive connection<br />(controller -> IngressClass -> Ingress resource). Although the<br />`kubernetes.io/ingress.class` annotation (simple constant name) was never<br />formally defined, it was widely supported by Ingress controllers to create<br />a direct binding between Ingress controller and Ingress resources. Newly<br />created Ingress resources should prefer using the field. However, even<br />though the annotation is officially deprecated, for backwards compatibility<br />reasons, ingress controllers should still honor that annotation if present. |  | Optional: \{\} <br /> |
| `scheme` _string_ | scheme is the scheme to use for the host. If not specified https is assumed. | https | Optional: \{\} <br /> |
| `strategy` _[RoutingStrategy](#routingstrategy)_ | strategy is the routing strategy to use. If not specified Ingress is assumed. | Ingress | Enum: [Ingress HTTPRoute] <br />Optional: \{\} <br /> |
| `parentRefs` _ParentReference array_ | parentRefs is the list of Gateways the generated HTTPRoute attaches to<br />when strategy is HTTPRoute. Each entry follows the<br />gateway.networking.k8s.io/v1 ParentReference shape (name, namespace,<br />sectionName, port, kind, group). Ignored when strategy is Ingress.<br />When unset under HTTPRoute strategy, the host-manager falls back to<br />the operator's chart-level default parent Gateway. |  | Optional: \{\} <br /> |
| `hsts` _[HSTS](#hsts)_ | hsts tunes the Strict-Transport-Security header host-manager sends on<br />rendered pages when scheme is https. Unset sends max-age=31536000 with<br />neither includeSubDomains nor preload. |  | Optional: \{\} <br /> |


#### RoutingStrategy

_Underlying type:_ _string_

RoutingStrategy defines the routing strategy to use.

_Validation:_
- Enum: [Ingress HTTPRoute]

_Appears in:_
- [Routing](#routing)

| Field | Description |
| --- | --- |
| `HTTPRoute` | HTTPRouteRoutingStrategy uses HTTPRoute to expose the host.<br /> |
| `Ingress` | IngressRoutingStrategy uses Ingress to expose the host.<br /> |


#### Runtime







_Appears in:_
- [Backend](#backend)
- [KDexAppSpec](#kdexappspec)
- [KDexHostSpec](#kdexhostspec)
- [KDexInternalHostSpec](#kdexinternalhostspec)
- [KDexScriptLibrarySpec](#kdexscriptlibraryspec)
- [KDexThemeSpec](#kdexthemespec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `env` _[EnvVar](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#envvar-v1-core) array_ | env is an optional list of environment variables to set in the container. |  | Optional: \{\} <br /> |
| `replicas` _integer_ | replicas is the number of desired pods. This is a pointer to distinguish between explicit<br />zero and not specified. Defaults to 1. |  | Optional: \{\} <br /> |
| `resources` _[ResourceRequirements](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#resourcerequirements-v1-core)_ | resources defines the compute resources required by the container.<br />More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/ |  | Optional: \{\} <br /> |


#### ScalingConfig



ScalingConfig defines scaling parameters.



_Appears in:_
- [KDexFunctionSpec](#kdexfunctionspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `activationScale` _integer_ | activationScale controls the minimum number of replicas that will be created<br />when the Function scales up from zero. After the Function has reached this<br />scale one time, this value is ignored. This means that the Function will<br />scale down after the activation scale is reached if the actual traffic<br />received needs a smaller scale.<br />When the Function is created, the larger of activation scale and lower<br />bound is automatically chosen as the initial target scale.<br />Knative's autoscaling webhook requires activation-scale >= 2 when set.<br />The CRD therefore carries NO default (a baked default of 1 made every<br />scaling-block CR un-deployable) and a Minimum of 2. When unset, the<br />pointer stays nil, host-manager omits the<br />autoscaling.knative.dev/activation-scale annotation, and Knative falls<br />back to its own behavior. See kdex-tech/kdex-crds#8. |  | Minimum: 2 <br />Optional: \{\} <br /> |
| `initialScale` _integer_ | initialScale controls the initial target scale a Function must reach<br />immediately after it is created before it is marked as Ready. After the<br />Function has reached this scale one time, this value is ignored. This<br />means that the Function will scale down after the initial target scale<br />is reached if the actual traffic received only needs a smaller scale.<br />When the Function is created, the larger of initialScale and<br />minScale is automatically chosen as the initial target scale. | 1 | Optional: \{\} <br /> |
| `maxScale` _integer_ | maxScale controls the maximum number of replicas that each Function<br />should have. The autoscaler will attempt to never have more than this<br />number of replicas running, or in the process of being created, at any<br />one point in time. | 0 | Optional: \{\} <br /> |
| `metric` _string_ | metric defines which metric type is watched by the Autoscaler. | concurrency | Enum: [concurrency rps] <br />Optional: \{\} <br /> |
| `minScale` _integer_ | minScale controls the minimum number of replicas that each Function<br />should have. The autoscaler will attempt to never have less than this<br />number of replicas at any one point in time. | 0 | Optional: \{\} <br /> |
| `panicThresholdPercentage` _integer_ | panicThresholdPercentage defines when the Autoscaler will move from stable<br />mode into panic mode. | 200 | Maximum: 1000 <br />Minimum: 110 <br />Optional: \{\} <br /> |
| `panicWindowPercentage` _integer_ | The panic window is defined as a percentage of the stable window to<br />assure that both are relative to each other in a working way.<br />panicWindowPercentage indicates how the window over which historical<br />data is evaluated will shrink upon entering panic mode. For example,<br />a value of 10.0 means that in panic mode the window will be 10% of the<br />stable window size. | 10 | Maximum: 100 <br />Minimum: 1 <br />Optional: \{\} <br /> |
| `scaleDownDelay` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#duration-v1-meta)_ | scaleDownDelay specifies a time window which must pass at reduced<br />concurrency before a scale-down decision is applied. This can be useful,<br />for example, to keep containers around for a configurable duration to<br />avoid a cold start penalty if new requests come in. Unlike setting a lower<br />bound, the revision will eventually be scaled down if reduced concurrency<br />is maintained for the delay period. | 0s | Optional: \{\} <br /> |
| `scaleToZeroPodRetentionPeriod` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#duration-v1-meta)_ | scaleToZeroPodRetentionPeriod determines the minimum amount of time that<br />the last pod will remain active after the Autoscaler decides to scale pods<br />to zero. This can be useful to avoid a cold start penalty if new requests<br />come in. Unlike setting a lower bound, the revision will eventually be<br />scaled down if reduced concurrency is maintained for the delay period. | 0s | Optional: \{\} <br /> |
| `stableWindow` _[Duration](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#duration-v1-meta)_ | stableWindow defines the sliding time window over which metrics are<br />averaged to provide the input for scaling decisions when the autoscaler<br />is not in Panic mode. | 60s | Optional: \{\} <br /> |
| `target` _integer_ | target provides the Autoscaler with a target value that it tries to<br />maintain for the configured metric. This value is metric agnostic. This<br />means the target is simply an integer value, which can be applied for any<br />metric type. |  | Optional: \{\} <br /> |
| `targetUtilizationPercentage` _integer_ | targetUtilizationPercentage specifies what percentage of the previously<br />specified target should actually be targeted by the Autoscaler. This is<br />also known as specifying the hotness at which a replica runs, which causes<br />the Autoscaler to scale up before the defined hard limit is reached. | 70 | Optional: \{\} <br /> |


#### ScriptDef





_Validation:_
- ExactlyOneOf: [script scriptSrc]

_Appears in:_
- [KDexAppSpec](#kdexappspec)
- [KDexScriptLibrarySpec](#kdexscriptlibraryspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `script` _string_ | script is the content that will be added to a `<script>` element when rendered. |  | Optional: \{\} <br /> |
| `scriptSrc` _string_ | scriptSrc is a value for a `<script>` `src` attribute. It must be either and absolute URL with a protocol and host<br />or it must be relative to the `ingressPath` field of the specified Backend. |  | Optional: \{\} <br /> |
| `footScript` _boolean_ | footScript is a flag for script or scriptSrc that indicates if the tag should be added in the head of the page or at the foot. The default is false (add to head). To add the script to the foot of the page set footScript to true. | false | Optional: \{\} <br /> |
| `attributes` _object (keys:string, values:string)_ | attributes are key/value pairs that will be added to the element when rendered. |  | MaxProperties: 10 <br />Optional: \{\} <br /> |




#### SecurityRequirement

_Underlying type:_ _object_

SecurityRequirement maps a security scheme name (e.g., 'bearer', 'oauth2') to a list of required scopes.
Scopes follow the 'resource:resourceName:verb' format.
Note: resourceName must be URL-encoded if it contains colons (':') to prevent misinterpretation
by the entitlement pattern splitting logic.



_Appears in:_
- [KDexHostSpec](#kdexhostspec)
- [KDexInternalHostSpec](#kdexinternalhostspec)
- [KDexPageSpec](#kdexpagespec)



#### ServiceBackend



ServiceBackend points at an existing Kubernetes Service. The function's
basePath is stripped from incoming requests before they are forwarded;
Path (default "/") is prepended on the upstream side. Cross-namespace
references are permitted by the schema and gated at runtime by
NetworkPolicy.



_Appears in:_
- [FunctionBackend](#functionbackend)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | Name of the target Service. |  | MinLength: 1 <br />Required: \{\} <br /> |
| `namespace` _string_ | Namespace of the target Service. Defaults to the KDexFunction's namespace. Another namespace must be listed in<br />the KDexHost's spec.referenceNamespaces, or the backend is refused. |  | Optional: \{\} <br /> |
| `port` _[IntOrString](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.35/#intorstring-intstr-util)_ | Port on the target Service. Accepts either a numeric port or a Service<br />named port (resolved against Service.Spec.Ports at reconcile time). |  | Required: \{\} <br /> |
| `scheme` _string_ | Scheme is the URL scheme used to reach the Service. Defaults to http. | http | Enum: [http https] <br />Optional: \{\} <br /> |
| `path` _string_ | Path prefix prepended to the upstream request after the function's<br />basePath is stripped. Defaults to "/". |  | Optional: \{\} <br />Pattern: `^/.*` <br /> |


#### Source



Source contains source information.



_Appears in:_
- [FunctionOrigin](#functionorigin)
- [KDexFunctionStatus](#kdexfunctionstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `builder` _[Builder](#builder)_ | builder is used to build the source code into an image. |  | Optional: \{\} <br /> |
| `path` _string_ | path is the path to the source code in the repository. |  | Optional: \{\} <br /> |
| `repository` _string_ | repository is the git repository address to the source code. |  | Required: \{\} <br /> |
| `revision` _string_ | revision is the git revision (tag, branch or commit hash) to the source code. |  | Required: \{\} <br /> |
| `regenerate` _boolean_ | regenerate, when true, instructs the host-manager controller<br />to run the codegen Job on every reconcile even though source<br />is set — matching the behavior when source is unset. The<br />Job pushes regenerated handler stubs to a gen/<host>/<func><br />branch in the source repository so the developer can review<br />and merge. Default false: source is treated as authoritative<br />and no codegen runs. |  | Optional: \{\} <br /> |




#### SubjectKind

_Underlying type:_ _string_

SubjectKind is the kind of principal a KDexRoleBinding can be restricted to.

_Validation:_
- Enum: [User Client]

_Appears in:_
- [KDexRoleBindingSpec](#kdexrolebindingspec)

| Field | Description |
| --- | --- |
| `User` | SubjectKindUser is a human principal (OIDC or local identity).<br /> |
| `Client` | SubjectKindClient is an operator-configured auth client acting as<br />itself (client_credentials, and the API tokens and function tokens<br />issued to it). A dynamically registered (DCR) app only ever holds a<br />person's tokens, which are User.<br /> |


#### Tag







_Appears in:_
- [KDexFunctionMetadata](#kdexfunctionmetadata)
- [KDexPageSpec](#kdexpagespec)
- [Metadata](#metadata)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  | Required: \{\} <br /> |
| `description` _string_ |  |  | Optional: \{\} <br /> |
| `url` _string_ |  |  | Optional: \{\} <br /> |


#### Translation







_Appears in:_
- [KDexInternalTranslationSpec](#kdexinternaltranslationspec)
- [KDexNamespacedTranslationSpec](#kdexnamespacedtranslationspec)
- [KDexTranslationSpec](#kdextranslationspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `lang` _string_ | lang is a string containing a BCP 47 language tag that identifies the set of translations.<br />See https://developer.mozilla.org/en-US/docs/Glossary/BCP_47_language_tag. |  | Required: \{\} <br /> |
| `keysAndValues` _object (keys:string, values:string)_ | keysAndValues is a map of key=/value pairs where the key is the identifier and the value is the translation of that key in the language specified by the lang property. |  | MaxProperties: 256 <br />MinProperties: 1 <br />Required: \{\} <br /> |


#### TypeToInclude

_Underlying type:_ _string_



_Validation:_
- Enum: [BACKEND FUNCTION PAGE SYSTEM]

_Appears in:_
- [OpenAPI](#openapi)

| Field | Description |
| --- | --- |
| `BACKEND` |  |
| `FUNCTION` |  |
| `PAGE` |  |
| `SYSTEM` |  |


#### UtilityPages



UtilityPages defines the utility pages for a host.



_Appears in:_
- [KDexHostSpec](#kdexhostspec)
- [KDexInternalHostSpec](#kdexinternalhostspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `announcementRef` _[KDexObjectReference](#kdexobjectreference)_ | announcementRef is a reference to a KDexUtilityPage or KDexClusterUtilityPage that defines the announcement page. |  | Optional: \{\} <br /> |
| `errorRef` _[KDexObjectReference](#kdexobjectreference)_ | errorRef is a reference to a KDexUtilityPage or KDexClusterUtilityPage that defines the error page. |  | Optional: \{\} <br /> |
| `loginRef` _[KDexObjectReference](#kdexobjectreference)_ | loginRef is a reference to a KDexUtilityPage or KDexClusterUtilityPage that defines the login page. |  | Optional: \{\} <br /> |
| `consentRef` _[KDexObjectReference](#kdexobjectreference)_ | consentRef is a reference to a KDexUtilityPage or KDexClusterUtilityPage that defines the consent page. |  | Optional: \{\} <br /> |


