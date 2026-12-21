package v1alpha1

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"

	openapi "github.com/getkin/kin-openapi/openapi3"
	"github.com/kdex-tech/dmapper"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	runtime "k8s.io/apimachinery/pkg/runtime"
	gatewayv1 "sigs.k8s.io/gateway-api/apis/v1"
)

const (
	href = "href"
	id   = "id"
	src  = "src"
)

var basePathRegex regexp.Regexp = *regexp.MustCompile(`^(?<basePath>/\w+/\w+)`)
var pathItemPathRegex regexp.Regexp = *regexp.MustCompile(`^(?<basePath>/\w+/\w+)(/.*)?`)

// +kubebuilder:validation:XValidation:rule="self.paths.all(k, k.startsWith(self.basePath))",message="all keys of .spec.api.paths must be prefixed by .spec.api.basePath"
type API struct {
	// basePath is the base URL path for the function: 2 to 8 path segments, each
	// starting with a word character ([0-9A-Za-z_]) and otherwise made up of word
	// characters or hyphens. It must match ^(/\w[\w-]*){2,8}$ and be at most 64
	// characters (e.g., /v1/users, /api/v1/vector_stores, /v1/credential-check).
	//
	// The pattern is anchored at BOTH ends deliberately. host-manager interpolates
	// this value into the RFC 9728 resource_metadata parameter of a WWW-Authenticate
	// header, which is an HTTP quoted-string; when the pattern was anchored only at
	// the start, an author could smuggle a quote through it and inject a second
	// resource_metadata parameter pointing an RFC 9728 client at an attacker-run
	// authorization server. Requiring every segment to begin with a word character
	// additionally keeps the host's reserved /-/ route prefix unauthorable.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MaxLength=64
	// +kubebuilder:validation:Pattern=`^(/\w[\w-]*){2,8}$`
	BasePath string `json:"basePath" protobuf:"bytes,1,req,name=basePath"`

	// paths is a map of paths that exist below the basePath. All keys of the map must be paths prefixed by .spec.api.basePath.
	//
	// host-manager serves only declared paths; any other path under basePath
	// answers 404. Each key is a Go ServeMux pattern. A key may end in a trailing
	// catch-all segment {name...} (e.g., /api/v1/notes/{rest...}) to declare a
	// subtree: it routes the subtree root (/api/v1/notes) and every path beneath
	// it under its own operations' security. The catch-all is a path remainder
	// and is never an entitlement binding target. A key without a catch-all
	// matches exactly: /api/v1/notes does not match /api/v1/notes/ or anything
	// deeper. A key that is not a valid pattern, or that conflicts with another
	// key, leaves the function unrouted.
	//
	// At most 32 paths. Each path adds its full operations to the object, and
	// client-side apply copies the whole manifest into the
	// kubectl.kubernetes.io/last-applied-configuration annotation, which counts
	// against the 256 KiB annotation limit. Deliver large spec.api functions
	// with server-side apply.
	// +kubebuilder:validation:MinProperties=1
	// +kubebuilder:validation:MaxProperties=32
	// +kubebuilder:validation:Required
	Paths map[string]PathItem `json:"paths" protobuf:"bytes,2,req,name=paths"`

	// schemas is a map of reusable OpenAPI schema objects, referenced from operation
	// definitions as "#/components/schemas/<name>".
	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:MaxProperties=10
	// +kubebuilder:validation:Optional
	Schemas map[string]runtime.RawExtension `json:"schemas,omitempty" protobuf:"bytes,3,req,name=schemas"`
}

func (a *API) BasePathRegex() regexp.Regexp {
	return basePathRegex
}

func (in *API) GetSchemas() map[string]*openapi.SchemaRef {
	sm := map[string]*openapi.SchemaRef{}
	for k, _raw := range in.Schemas {
		var s = &openapi.SchemaRef{}
		_ = s.UnmarshalJSON(_raw.Raw)
		sm[k] = s
	}
	return sm
}

func (a *API) ItemPathRegex() regexp.Regexp {
	return pathItemPathRegex
}

func (in *API) SetSchemas(sm map[string]*openapi.SchemaRef) {
	if len(sm) == 0 {
		return
	}
	_raw := map[string]runtime.RawExtension{}
	for k, s := range sm {
		raw, _ := s.MarshalJSON()
		_raw[k] = runtime.RawExtension{Raw: raw}
	}
	in.Schemas = _raw
}

// +kubebuilder:validation:ExactlyOneOf=linkHref;metaId;style
type Asset struct {
	// attributes are key/value pairs that will be added to the element as attributes when rendered.
	// +kubebuilder:validation:MaxProperties=10
	// +kubebuilder:validation:Optional
	Attributes map[string]string `json:"attributes,omitempty" protobuf:"bytes,1,rep,name=attributes"`

	// linkHref is the content of a `<link>` href attribute. The URL may be absolute with protocol and host or it must be prefixed by the IngressPath of the Backend.
	// +kubebuilder:validation:Optional
	LinkHref string `json:"linkHref,omitempty" protobuf:"bytes,2,opt,name=linkHref"`

	// metaId is required just for semantics of CRD field validation.
	// +kubebuilder:validation:Optional
	MetaID string `json:"metaId,omitempty" protobuf:"bytes,3,opt,name=metaId"`

	// style is the text content to be added into a `<style>` element when rendered.
	// +kubebuilder:validation:Optional
	Style string `json:"style,omitempty" protobuf:"bytes,7,opt,name=style"`
}

func (a *Asset) ToTag() string {
	var buffer bytes.Buffer

	if a.LinkHref != "" {
		buffer.WriteString("<link")
		for key, value := range a.Attributes {
			if key == href {
				continue
			}
			buffer.WriteRune(' ')
			buffer.WriteString(key)
			buffer.WriteString("=\"")
			buffer.WriteString(value)
			buffer.WriteRune('"')
		}
		buffer.WriteString(" href=\"")
		buffer.WriteString(a.LinkHref)
		buffer.WriteString("\"/>")
	} else if a.MetaID != "" {
		buffer.WriteString("<meta")
		for key, value := range a.Attributes {
			if key == id {
				continue
			}
			buffer.WriteRune(' ')
			buffer.WriteString(key)
			buffer.WriteString("=\"")
			buffer.WriteString(value)
			buffer.WriteRune('"')
		}
		buffer.WriteString(" id=\"")
		buffer.WriteString(a.MetaID)
		buffer.WriteString("\"/>")
	} else if a.Style != "" {
		buffer.WriteString("<style")
		for key, value := range a.Attributes {
			buffer.WriteRune(' ')
			buffer.WriteString(key)
			buffer.WriteString("=\"")
			buffer.WriteString(value)
			buffer.WriteRune('"')
		}
		buffer.WriteString(">\n")
		buffer.WriteString(a.Style)
		buffer.WriteString("\n</style>")
	}

	return buffer.String()
}

// +kubebuilder:validation:MaxItems=32
type Assets []Asset

func (a *Assets) String() string {
	var buffer bytes.Buffer
	separator := ""

	for _, asset := range *a {
		buffer.WriteString(separator)
		separator = "\n"
		buffer.WriteString(asset.ToTag())
	}

	return buffer.String()
}

type Auth struct {
	// anonymousEntitlements is an array of entitlements granted in anonymous (not logged in) access scenarios.
	// In the spirit of least privilege security no entitlements are granted by default. However, in order to make
	// a host's pages generally accessible the scope `page:read` should be granted.
	// +kubebuilder:validation:Optional
	AnonymousEntitlements []string `json:"anonymousEntitlements,omitempty" protobuf:"bytes,1,rep,name=anonymousEntitlements"`

	// apiToken is the configuration for this host's PASETO API tokens.
	// +kubebuilder:validation:Optional
	APIToken *APIToken `json:"apiToken,omitempty" protobuf:"bytes,8,opt,name=apiToken"`

	// dynamicClientRegistration enables RFC 7591 OAuth 2.0 Dynamic Client
	// Registration for this host (the /-/oauth/register endpoint and the
	// registration_endpoint advertisement in the authorization-server
	// metadata). When nil or enabled=false, DCR is OFF and the endpoint
	// returns 404 — existing hosts are unaffected. Required for zero-touch
	// MCP-client onboarding.
	// +kubebuilder:validation:Optional
	DynamicClientRegistration *DynamicClientRegistration `json:"dynamicClientRegistration,omitempty" protobuf:"bytes,9,opt,name=dynamicClientRegistration"`

	// mintToken configures the mint_token MCP capability. Nil/absent ⇒ off.
	// +kubebuilder:validation:Optional
	MintToken *MintToken `json:"mintToken,omitempty" protobuf:"bytes,10,opt,name=mintToken"`

	// autoExtendSession should be set to true if the refresh token auto extension should be enabled.
	// +kubebuilder:validation:Optional
	// +kubebuilder:default:=true
	AutoExtendSession bool `json:"autoExtendSession" protobuf:"bytes,2,opt,name=autoExtendSession"`

	// claimMappings is an array of CEL expressions for extracting custom claims from
	// identity sources and mapping the results onto the Primary Access Token (PAT).
	// This is used to map OIDC claims but can also be used with external data
	// sources like LDAP or others via identity integration.
	//
	// Rules apply in order and each sees earlier rules' output in `self`. A
	// rule whose target already holds a list ACCUMULATES by default: its list
	// result is unioned onto the existing list (existing items first, then new
	// items not already present), so a rule such as `self.extra_grants`
	// targeting `entitlements` adds to the static grants rather than replacing
	// them, and restating `self.entitlements` is harmless. Values already at
	// the target, including claims asserted by the identity provider, stay.
	// Scalars and maps replace. Set `merge: Replace` on a rule meant to
	// filter, transform, normalise or override a list already at its own
	// target.
	//
	// A rule may not target a reserved claim (sub, iss, aud, exp, nbf, iat,
	// jti, scope, scp, act, grant_type, auth_method, idp, knd, pat_bridge,
	// kdx_cap, client_id, kdx_attenuated, kdx_grants_withheld, or any path
	// beneath them): the host decides those.
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:MaxItems=16
	// +kubebuilder:validation:items:XValidation:rule="!['sub','iss','aud','exp','nbf','iat','jti','scope','scp','act','grant_type','auth_method','idp','knd','pat_bridge','kdx_cap','client_id','kdx_attenuated','kdx_grants_withheld'].exists(c, self.targetPropPath == c || self.targetPropPath.startsWith(c + '.'))",message="a claimMapping must not target a reserved token claim"
	ClaimMappings []dmapper.MappingRule `json:"claimMappings,omitempty" protobuf:"bytes,3,rep,name=claimMappings"`

	// defaultLandingPaths is an ordered list of page basePaths a caller is
	// redirected to after the page gate denies the page they requested — for
	// example a gated `/` after login when the caller lacks access to it. The
	// first entry the caller is entitled to render wins, checked exactly like
	// the page gate; entries the caller cannot reach, or that name no page, are
	// skipped. When the list is empty/unset or nothing matches, the host falls
	// back to the first authorized page in navigation order. Entries are
	// canonical basePaths ("/dashboard"); the language prefix is applied
	// automatically at redirect time.
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:MaxItems=16
	// +kubebuilder:validation:items:MaxLength=512
	// +kubebuilder:validation:items:Pattern=`^/.*`
	// +kubebuilder:validation:items:XValidation:rule="!self.startsWith('/-/')",message="defaultLandingPaths entries must not be under the reserved /-/ prefix"
	DefaultLandingPaths []string `json:"defaultLandingPaths,omitempty" protobuf:"bytes,11,rep,name=defaultLandingPaths"`

	// jwt is the configuation for JWT token support.
	// +kubebuilder:validation:Optional
	JWT *JWT `json:"jwt,omitempty" protobuf:"bytes,2,opt,name=jwt"`

	// maxSessionAge enforce a "hard" expiration of the session. This prevents a session from being maintained indefinitely.
	// +kubebuilder:validation:Optional
	// +kubebuilder:default:="24h"
	MaxSessionAge string `json:"maxSessionAge" protobuf:"bytes,4,req,name=maxSessionAge"`

	// oidcProvider is the configuration for an optional OIDC provider.
	// +kubebuilder:validation:Optional
	OIDCProvider *OIDCProvider `json:"oidcProvider,omitempty" protobuf:"bytes,4,opt,name=oidcProvider"`

	// refreshTokenTTL indicates the maximum period of inactivity. If a user is inactive for longer than this they must re-authenticate.
	// +kubebuilder:validation:Optional
	// +kubebuilder:default:="12h"
	RefreshTokenTTL string `json:"refreshTokenTTL" protobuf:"bytes,4,req,name=refreshTokenTTL"`
}

// APIToken is the per-host configuration for PASETO API tokens. It enables
// white-labelling: the host's minted API tokens carry a brand-specific prefix
// in place of the PASETO "v4.public." protocol header, so distinct domains
// hosted by the same K-CNAS deployment present clearly separated, branded
// tokens. The prefix is a transport-only substitution applied outside the
// cryptographic envelope (the original header is restored before verification),
// so it never affects the signature. Verifiers (functions bound to the host)
// receive the prefix via host-injected metadata to reconstruct the header.
type APIToken struct {
	// tokenPrefix replaces the PASETO "v4.public." header on this host's minted
	// API tokens with the given brand prefix (e.g. "acme_pat_"). When empty,
	// tokens are emitted as bare "v4.public." PASETO strings (no prefixing).
	// The pattern forbids "." and whitespace so the prefix can never collide
	// with the header it replaces.
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Pattern=`^[A-Za-z0-9_-]+$`
	// +kubebuilder:validation:MaxLength=32
	TokenPrefix string `json:"tokenPrefix,omitempty" protobuf:"bytes,1,opt,name=tokenPrefix"`

	// maxTTL is the longest lifetime this host mints an API token for, as a Go
	// duration (e.g. "2160h"). It bounds every mint path: self-mint,
	// impersonation, and the MCP token exchange. A mint request whose ttl
	// exceeds it is refused with a 400 naming the maximum (it is never
	// silently shortened), and a request with no ttl gets the 24h default
	// capped at this maximum. The value is published as max_ttl in
	// /.well-known/pks.json. When unset, mint lifetimes are unbounded.
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:MaxLength=32
	// +kubebuilder:validation:XValidation:rule=`duration(self) > duration('0s')`,message="maxTTL must be a positive Go duration such as 2160h"
	MaxTTL string `json:"maxTTL,omitempty" protobuf:"bytes,2,opt,name=maxTTL"`
}

// DynamicClientRegistration is the per-host configuration for RFC 7591 OAuth
// 2.0 Dynamic Client Registration. Dynamically-registered clients are public
// (PKCE-required, no client secret) and are persisted in the host's bundled
// Valkey with a TTL rather than as Secrets, so a public /-/oauth/register
// endpoint never writes cluster objects.
type DynamicClientRegistration struct {
	// enabled turns on the /-/oauth/register endpoint and advertises a
	// registration_endpoint in the authorization-server metadata.
	// +kubebuilder:validation:Optional
	// +kubebuilder:default:=false
	Enabled bool `json:"enabled" protobuf:"varint,1,opt,name=enabled"`

	// clientTTL is how long a dynamically-registered client record lives in
	// Valkey, refreshed on each use. Go duration string.
	// +kubebuilder:validation:Optional
	// +kubebuilder:default:="720h"
	ClientTTL string `json:"clientTTL,omitempty" protobuf:"bytes,2,opt,name=clientTTL"`

	// maxClients caps the number of live dynamically-registered clients per
	// host; registrations past this are rejected (TTL eviction reclaims slots).
	// +kubebuilder:validation:Optional
	// +kubebuilder:default:=1000
	// +kubebuilder:validation:Minimum=1
	MaxClients int32 `json:"maxClients,omitempty" protobuf:"varint,3,opt,name=maxClients"`

	// allowedRedirectSchemes restricts which redirect_uri schemes are accepted
	// at registration. Two values are named POLICIES that constrain the URL's
	// structure; every other value is matched as a literal URI scheme:
	//   - "http-loopback": http, but only to a loopback host — http://127.0.0.1,
	//     http://[::1], or http://localhost (native-app loopback, RFC 8252 §7.3).
	//   - "private-use": any non-http(s) reverse-DNS/dotted scheme, e.g.
	//     com.example.app:// (RFC 8252 §7.1; a bare single-label scheme is
	//     rejected under this policy).
	//   - any other value is a literal scheme allow: "https" permits https://…,
	//     "cursor" permits cursor://… (Cursor's native callback), "vscode"
	//     permits vscode://…, and so on — no per-scheme support code needed.
	// Regardless of the list, a bare "http" literal is never honored (use
	// "http-loopback") and dangerous schemes (javascript/data/file/vbscript/blob)
	// are always rejected. When a registration carries several redirect_uris,
	// only those whose scheme is allowed are kept (the rest are dropped, per
	// RFC 7591 §3.2.1); the request fails only when none is allowed. All
	// dynamically-registered clients are public + PKCE with an exact-matched
	// redirect_uri at /authorize.
	// +kubebuilder:validation:Optional
	// +kubebuilder:default:={"https","http-loopback"}
	AllowedRedirectSchemes []string `json:"allowedRedirectSchemes,omitempty" protobuf:"bytes,4,rep,name=allowedRedirectSchemes"`
}

// MintToken configures the host's `mint_token` MCP capability — the
// caller-driven minting of short-lived, attenuated, optionally bounded-use
// host-audience JWTs surfaced on OAuth2-protected MCP functions. When nil or
// enabled=false the tool is not advertised and mint calls are rejected.
type MintToken struct {
	// enabled turns the mint_token capability on for this host.
	// +kubebuilder:validation:Optional
	Enabled bool `json:"enabled" protobuf:"varint,1,opt,name=enabled"`

	// ttlCapSeconds is the hard server-side ceiling (and default) applied to a
	// requested ttl_seconds. Defaults to 60 when zero.
	// +kubebuilder:validation:Optional
	// +kubebuilder:default:=60
	// +kubebuilder:validation:Minimum=1
	TTLCapSeconds int `json:"ttlCapSeconds,omitempty" protobuf:"varint,2,opt,name=ttlCapSeconds"`

	// usesCap is the hard server-side ceiling applied to a requested uses count.
	// Defaults to 32 when zero. A value of 1 forces single-use for all grants.
	// +kubebuilder:validation:Optional
	// +kubebuilder:default:=32
	// +kubebuilder:validation:Minimum=1
	UsesCap int `json:"usesCap,omitempty" protobuf:"varint,3,opt,name=usesCap"`

	// destructiveVerbs lists entitlement verbs whose presence in a requested
	// entitlement forces uses=1 and the shortest ttl. Defaults to
	// ["delete","own"] when nil.
	// +kubebuilder:validation:Optional
	DestructiveVerbs []string `json:"destructiveVerbs,omitempty" protobuf:"bytes,4,rep,name=destructiveVerbs"`

	// urlDelivery permits minting a capability as a redeemable
	// /-/transfer/<handle> URL (delivery:"url") in addition to the default
	// bearer token. Off unless set: handing out a credential-less link is a
	// distinct risk from minting a bearer token, so a host opts in explicitly.
	// +kubebuilder:validation:Optional
	URLDelivery bool `json:"urlDelivery,omitempty" protobuf:"varint,5,opt,name=urlDelivery"`

	// capabilityTtlCapSeconds is the server-side ttl ceiling applied ONLY to the
	// REST /-/capabilities/mint surface. The MCP mint_token tool always uses
	// ttlCapSeconds regardless of this field. When unset (zero) it falls back to
	// ttlCapSeconds, so a host that never sets it behaves exactly as before —
	// which is why this field, unlike ttlCapSeconds, carries no default: a
	// default of 60 would override the fall-back and cap the REST surface at 60
	// even where ttlCapSeconds is higher. The two surfaces exist for different
	// callers — the MCP tool mints short-lived bearers for immediate off-context
	// REST calls, while /-/capabilities/mint serves CI jobs and ops scripts that
	// legitimately need longer-lived capabilities — so a host can raise the REST
	// ceiling without loosening the MCP one.
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Minimum=1
	CapabilityTTLCapSeconds int `json:"capabilityTtlCapSeconds,omitempty" protobuf:"varint,6,opt,name=capabilityTtlCapSeconds"`
}

// Backend defines a deployment for serving resources specific to the refer.
type Backend struct {
	// ingressPath is a prefix beginning with '/-/' plus additional characters. This indicates where in the Ingress/HTTPRoute the Backend will be mounted.
	// This value is determined by the implementation that embeds the Backend and cannot be changed.
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Pattern=`^/-/.+`
	IngressPath string `json:"ingressPath,omitempty" protobuf:"bytes,1,opt,name=ingressPath"`

	Runtime `json:",inline" protobuf:"bytes,2,req,name=runtime"`

	// serverImage is the name of Backend image.
	// More info: https://kubernetes.io/docs/concepts/containers/images
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:MinLength=5
	ServerImage string `json:"serverImage,omitempty" protobuf:"bytes,3,opt,name=serverImage"`

	// Policy for pulling the Backend server image. Possible values are:
	// Always: the kubelet always attempts to pull the reference. Container creation will fail If the pull fails.
	// Never: the kubelet never pulls the reference and only uses a local image or artifact. Container creation will fail if the reference isn't present.
	// IfNotPresent: the kubelet pulls if the reference isn't already present on disk. Container creation will fail if the reference isn't present and the pull fails.
	// Defaults to Always if :latest tag is specified, or IfNotPresent otherwise.
	// +kubebuilder:validation:Optional
	ServerImagePullPolicy corev1.PullPolicy `json:"serverImagePullPolicy,omitempty" protobuf:"bytes,4,opt,name=serverImagePullPolicy,casttype=PullPolicy"`

	// staticImage is the name of an OCI image that contains static resources that will be served by the Backend. This may not apply if the serverImage is set to a custom implementation.
	// More info: https://kubernetes.io/docs/concepts/containers/images
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:MinLength=5
	StaticImage string `json:"staticImage,omitempty" protobuf:"bytes,5,opt,name=staticImage"`

	// Policy for pulling the OCI theme image. Possible values are:
	// Always: the kubelet always attempts to pull the reference. Container creation will fail If the pull fails.
	// Never: the kubelet never pulls the reference and only uses a local image or artifact. Container creation will fail if the reference isn't present.
	// IfNotPresent: the kubelet pulls if the reference isn't already present on disk. Container creation will fail if the reference isn't present and the pull fails.
	// Defaults to Always if :latest tag is specified, or IfNotPresent otherwise.
	// +kubebuilder:validation:Optional
	StaticImagePullPolicy corev1.PullPolicy `json:"staticImagePullPolicy,omitempty" protobuf:"bytes,6,opt,name=staticImagePullPolicy,casttype=PullPolicy"`
}

func (b *Backend) IsConfigured(defaultServerImage string) bool {
	if b.StaticImage != "" || (b.ServerImage != "" && b.ServerImage != defaultServerImage) {
		return true
	}

	return false
}

// ContactInfo defines contact details.
type ContactInfo struct {
	// Name of the contact.
	// +kubebuilder:validation:Optional
	Name string `json:"name,omitempty" protobuf:"bytes,1,opt,name=name"`

	// Email of the contact.
	// +kubebuilder:validation:Optional
	Email string `json:"email,omitempty" protobuf:"bytes,2,opt,name=email"`
}

type Builder struct {
	// builderRef is a reference to the kpack.io/v1alpha2/Builder or kpack.io/v1alpha2/ClusterBuilder to use for building the image.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:XValidation:rule=`self.kind == "Builder" || self.kind == "ClusterBuilder"`,message="'kind' must be either kpack.io/v1alpha2/Builder or kpack.io/v1alpha2/ClusterBuilder"
	BuilderRef KDexObjectReference `json:"builderRef" protobuf:"bytes,1,req,name=builderRef"`

	// env is the environment variables to set in the builder.
	// +kubebuilder:validation:Optional
	Env []corev1.EnvVar `json:"env,omitempty" protobuf:"bytes,2,rep,name=env"`

	// Languages is a list of languages that this builder supports.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinItems=1
	Languages []string `json:"languages" protobuf:"bytes,3,rep,name=languages"`

	// Name is the builder name (e.g., tiny, base, full).
	// +kubebuilder:validation:Required
	Name string `json:"name" protobuf:"bytes,4,req,name=name"`

	// serviceAccountName is the name of the service account to use for building the image.
	// +kubebuilder:validation:Optional
	ServiceAccountName string `json:"serviceAccountName,omitempty" protobuf:"bytes,5,opt,name=serviceAccountName"`

	// tolerations are forwarded onto the kpack.io/Image's
	// spec.build.tolerations, which kpack passes onto the per-build
	// Pod. Use to land BUILD pods on a tainted node pool, e.g. a
	// GKE Spot pool that auto-applies cloud.google.com/gke-spot=true:NoSchedule.
	// +kubebuilder:validation:Optional
	Tolerations []corev1.Toleration `json:"tolerations,omitempty" protobuf:"bytes,6,rep,name=tolerations"`

	// nodeSelector is forwarded onto the kpack.io/Image's
	// spec.build.nodeSelector. Use to pin BUILD pods to a specific
	// node pool when more than one pool can satisfy the build's
	// architecture requirement.
	// +kubebuilder:validation:Optional
	NodeSelector map[string]string `json:"nodeSelector,omitempty" protobuf:"bytes,7,rep,name=nodeSelector"`

	// resources are forwarded onto the kpack.io/Image's
	// spec.build.resources. Use to cap or guarantee CPU/memory for
	// the BUILD pod; especially relevant for compile-heavy languages
	// (Go, Rust) whose link/compile steps can exceed the default
	// best-effort QoS budget and trigger node-level OOM kills.
	// +kubebuilder:validation:Optional
	Resources *corev1.ResourceRequirements `json:"resources,omitempty" protobuf:"bytes,8,opt,name=resources"`

	// cache configures the kpack build cache PVC sized per Builder.
	// Forwarded onto the kpack.io/Image's spec.cache.volume.size.
	// kpack's own default when this field is unset on the Image is "2G",
	// which is too small for typical Go/Rust dep trees; host-manager
	// falls back to "10Gi" when this field is nil so that the default
	// is reasonable without per-function tuning. The PVC's StorageClass
	// is the cluster default. Once a PVC is provisioned at a given size,
	// k8s forbids shrinking it (the kpack controller will error out
	// every reconcile until the field is bumped back up or the PVC is
	// deleted); bump this value up freely, never down.
	// +kubebuilder:validation:Optional
	Cache *BuildCache `json:"cache,omitempty" protobuf:"bytes,9,opt,name=cache"`
}

// BuildCache configures the kpack build cache PVC for a Builder.
type BuildCache struct {
	// volumeSize is the requested PVC size for the kpack build cache.
	// Forwarded onto the kpack.io/Image's spec.cache.volume.size.
	// +kubebuilder:validation:Required
	// +kubebuilder:default="10Gi"
	VolumeSize resource.Quantity `json:"volumeSize" protobuf:"bytes,1,req,name=volumeSize"`
}

type ContentEntryApp struct {
	// appRef is a reference to the KDexApp to include in this binding.
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:XValidation:rule=`self.kind == "KDexApp" || self.kind == "KDexClusterApp"`,message="'kind' must be either KDexApp or KDexClusterApp"
	AppRef *KDexObjectReference `json:"appRef,omitempty" protobuf:"bytes,1,opt,name=appRef"`

	// customElementName is the name of the KDexApp custom element to render in the specified slot (if present in the template).
	// +kubebuilder:validation:Optional
	CustomElementName string `json:"customElementName,omitempty" protobuf:"bytes,2,opt,name=customElementName"`

	// attributes are key/value pairs that will be added to the custom element as attributes when rendered.
	// +kubebuilder:validation:MaxProperties=10
	// +kubebuilder:validation:Optional
	Attributes map[string]string `json:"attributes,omitempty" protobuf:"bytes,3,rep,name=attributes"`
}

type ContentEntryStatic struct {
	// rawHTML is a Go HTML template (using delimiters '[[' and ']]') to be rendered in the specified slot (if present in the template).
	// +kubebuilder:validation:Optional
	RawHTML string `json:"rawHTML,omitempty" protobuf:"bytes,1,opt,name=rawHTML"`
}

// +kubebuilder:validation:ExactlyOneOf=appRef;rawHTML
// +kubebuilder:validation:XValidation:rule=`!has(self.appRef) || self.customElementName != ""`,message="appRef must be accompanied by customElementName"
type ContentEntry struct {
	// slot is the unique name to which this entry will be bound.
	// +kubebuilder:validation:Required
	Slot string `json:"slot" protobuf:"bytes,1,req,name=slot"`

	ContentEntryApp `json:",inline" protobuf:"bytes,2,opt,name=contentEntryApp"`

	ContentEntryStatic `json:",inline" protobuf:"bytes,3,opt,name=contentEntryStatic"`
}

// CustomElement defines a custom element exposed by a micro-frontend application.
type CustomElement struct {
	// name of the custom element.
	// +kubebuilder:validation:Required
	Name string `json:"name" protobuf:"bytes,1,req,name=name"`

	// description of the custom element.
	// +kubebuilder:validation:Optional
	Description string `json:"description,omitempty" protobuf:"bytes,2,opt,name=description"`
}

type Deployer struct {
	// args is an optional array of arguments that will be passed to the generator command.
	// +kubebuilder:validation:Optional
	Args []string `json:"args,omitempty"`

	// command is an optional array that contains the code generator command and any flags necessary.
	// +kubebuilder:validation:Optional
	Command []string `json:"command,omitempty"`

	// image is the image to use for deploying executables into a FaaS runtime.
	// +kubebuilder:validation:Required
	Image string `json:"image" protobuf:"bytes,1,req,name=image"`

	// env is the environment variables to set in the deployer.
	// +kubebuilder:validation:Optional
	Env []corev1.EnvVar `json:"env,omitempty" protobuf:"bytes,2,rep,name=env"`

	// serviceAccountName is the name of the service account to use for deploying executables into a FaaS runtime.
	// +kubebuilder:validation:Optional
	ServiceAccountName string `json:"serviceAccountName,omitempty" protobuf:"bytes,3,opt,name=serviceAccountName"`

	// tolerations applied to every Knative Service runtime pod
	// spawned by this deployer. Forwarded onto the runtime pod's
	// spec.template.spec.tolerations. Use when the cluster steers
	// function workloads to a tainted pool (e.g.
	// cloud.google.com/gke-spot=true:NoSchedule,
	// kubernetes.io/arch=arm64:NoSchedule, a custom
	// component=workload taint). REPLACE semantics: when a
	// KDexFunction sets its own spec.tolerations the per-function
	// value is used; otherwise this default applies. Requires the
	// cluster to enable Knative's kubernetes.podspec-tolerations
	// feature flag.
	// +kubebuilder:validation:Optional
	Tolerations []corev1.Toleration `json:"tolerations,omitempty" protobuf:"bytes,4,rep,name=tolerations"`

	// nodeSelector applied to every Knative Service runtime pod
	// spawned by this deployer. Forwarded onto the runtime pod's
	// spec.template.spec.nodeSelector. REPLACE semantics like
	// Tolerations above. Requires the cluster to enable Knative's
	// kubernetes.podspec-nodeselector feature flag.
	// +kubebuilder:validation:Optional
	NodeSelector map[string]string `json:"nodeSelector,omitempty" protobuf:"bytes,5,rep,name=nodeSelector"`

	// jobTolerations is an optional list of tolerations applied to the
	// deployer JOB pod itself — the short-lived pod host-manager runs to
	// deploy a function's Knative Service — NOT the runtime pod. This is
	// deliberately distinct from Tolerations above, which is PAYLOAD
	// forwarded onto the Knative Service runtime pod's
	// spec.template.spec.tolerations. Use jobTolerations (with
	// jobNodeSelector) to steer the deployer Job onto a specific tainted
	// pool; without it the Job can only land on an untainted pool, so a
	// cluster that taints every pool by purpose has no lever over it.
	// Mirrors Observer.tolerations, which does the same for observer Job
	// pods.
	// +kubebuilder:validation:Optional
	JobTolerations []corev1.Toleration `json:"jobTolerations,omitempty" protobuf:"bytes,6,rep,name=jobTolerations"`

	// jobNodeSelector is an optional map of node labels the deployer JOB
	// pod must match. Distinct from NodeSelector above (which is runtime-pod
	// payload) for the same reason jobTolerations is distinct from
	// Tolerations — see jobTolerations. Mirrors Observer.nodeSelector.
	// +kubebuilder:validation:Optional
	JobNodeSelector map[string]string `json:"jobNodeSelector,omitempty" protobuf:"bytes,7,rep,name=jobNodeSelector"`
}

type Observer struct {
	// args is an optional array of arguments that will be passed to the generator command.
	// +kubebuilder:validation:Optional
	Args []string `json:"args,omitempty"`

	// command is an optional array that contains the code generator command and any flags necessary.
	// +kubebuilder:validation:Optional
	Command []string `json:"command,omitempty"`

	// image is the image to use for observing the function state.
	// +kubebuilder:validation:Required
	Image string `json:"image" protobuf:"bytes,1,req,name=image"`

	// env is the environment variables to set in the observer.
	// +kubebuilder:validation:Optional
	Env []corev1.EnvVar `json:"env,omitempty" protobuf:"bytes,2,rep,name=env"`

	// schedule is the schedule in Cron format, see https://en.wikipedia.org/wiki/Cron.
	// +kubebuilder:validation:Optional
	// +kubebuilder:default="*/5 * * * *"
	Schedule string `json:"schedule,omitempty" protobuf:"bytes,3,opt,name=schedule"`

	// serviceAccountName is the name of the service account to use for observing the function state.
	// +kubebuilder:validation:Optional
	ServiceAccountName string `json:"serviceAccountName,omitempty" protobuf:"bytes,4,opt,name=serviceAccountName"`

	// maxBuildRetries caps the number of auto-retries the observer
	// will fire for kpack Build pods that died from preemption signals
	// (spot eviction, node shutdown, voluntary disruption). Defaults
	// to 3 when nil. Set to 0 to disable observer-driven retries.
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Minimum=0
	MaxBuildRetries *int32 `json:"maxBuildRetries,omitempty" protobuf:"varint,5,opt,name=maxBuildRetries"`

	// retryCooldown is the minimum interval between consecutive
	// observer-driven Build retries for the same KDexFunction.
	// Defaults to 4 * schedule (~20 min at the default "*/5 * * * *"
	// schedule). Use to dampen retry storms during a regional
	// preemption event.
	// +kubebuilder:validation:Optional
	RetryCooldown *metav1.Duration `json:"retryCooldown,omitempty" protobuf:"bytes,6,opt,name=retryCooldown"`

	// nodeSelector is an optional map of node labels the observer
	// Job pods must match. When unset, observer pods schedule
	// wherever the cluster scheduler picks — typically wherever an
	// untainted amd64 node happens to be available, which may not
	// align with operator intent.
	// +kubebuilder:validation:Optional
	NodeSelector map[string]string `json:"nodeSelector,omitempty" protobuf:"bytes,7,rep,name=nodeSelector"`

	// tolerations is an optional list of tolerations to apply to
	// observer Job pods. Use with NodeSelector to steer observers
	// to a specific tainted node pool (e.g. a per-env Spot
	// workload pool).
	// +kubebuilder:validation:Optional
	Tolerations []corev1.Toleration `json:"tolerations,omitempty" protobuf:"bytes,8,rep,name=tolerations"`
}

type Executable struct {
	// image is a reference to executable artifact. In most cases this will be a Docker image. In some other cases
	// it may be an artifact native to FaaS Adaptor's target runtime.
	// +kubebuilder:validation:Optional
	Image string `json:"image,omitempty" protobuf:"bytes,1,opt,name=image"`
}

// FunctionOrigin defines the origin of the function implementation.
// There are four possible ways to obtain a deployable function:
// 1. Executable: A pre-built container image or VM image.
// 2. Source: A reference to source code that will be compiled and built into a container image or VM image.
// 3. Generator: A configuration for a code generator that will produce source code stubs for the selected language.
// 4. Nothing: A code generator config will be derived from the defaults provided by the FaaS Adaptor.
// +kubebuilder:validation:AtMostOneOf:=executable;generator;source
type FunctionOrigin struct {
	// executable is a reference to a pre-built container image or VM image.
	// +kubebuilder:validation:Optional
	Executable *Executable `json:"executable,omitempty" protobuf:"bytes,1,opt,name=executable"`

	// generator holds the values to configure and execute the code generator.
	// +kubebuilder:validation:Optional
	Generator *Generator `json:"generator,omitempty" protobuf:"bytes,2,opt,name=generator"`

	// source contains source code location information.
	// +kubebuilder:validation:Optional
	Source *Source `json:"source,omitempty" protobuf:"bytes,3,opt,name=source"`
}

type Generator struct {
	// args is an optional array of arguments that will be passed to the generator command.
	// +kubebuilder:validation:Optional
	Args []string `json:"args,omitempty"`

	// command is an optional array that contains the code generator command and any flags necessary.
	// +kubebuilder:validation:Optional
	Command []string `json:"command,omitempty"`

	// Entrypoint is the specific function handler/method to execute.
	// +kubebuilder:validation:Optional
	Entrypoint string `json:"entrypoint,omitempty" protobuf:"bytes,1,opt,name=entrypoint"`

	// git is the configuration for the Git repository where generated code will be committed to a branch.
	// +kubebuilder:validation:Required
	Git Git `json:"git"`

	// image is the image containing the generator implementation; cli or scripts.
	// +kubebuilder:validation:Required
	Image string `json:"image"`

	// Language is the programming language of the function (e.g., go, python, nodejs).
	// +kubebuilder:validation:Required
	Language string `json:"language,omitempty" protobuf:"bytes,6,opt,name=language"`

	// serviceAccountName is the name of the service account to use for the generator job.
	// +kubebuilder:validation:Optional
	ServiceAccountName string `json:"serviceAccountName,omitempty" protobuf:"bytes,7,opt,name=serviceAccountName"`
}

type Git struct {
	// functionSubDirectory is the optional path to a subdirectory in the repository in which generated code will be placed.
	// +kubebuilder:validation:Optional
	// +kubebuilder:default:="."
	FunctionSubDirectory string `json:"functionSubDirectory,omitempty"`

	// image is the name of the container image to run for git.
	// +kubebuilder:validation:Required
	Image string `json:"image"`

	// committerEmail is the email address that will be used for git commits.
	// +kubebuilder:validation:Required
	CommitterEmail string `json:"committerEmail"`

	// committerName is the name that will be used for git commits.
	// +kubebuilder:validation:Required
	CommitterName string `json:"committerName"`
}

type JWT struct {

	// cookieName is the name of the Cookie in which the JWT token will be stored. (default is "auth_token")
	// +kubebuilder:validation:Optional
	// +kubebuilder:default:="auth_token"
	CookieName string `json:"cookieName" protobuf:"bytes,2,opt,name=cookieName"`

	// tokenTTL is the length of time for which the token is valid
	// +kubebuilder:validation:Optional
	// +kubebuilder:default:="1h"
	TokenTTL string `json:"tokenTTL" protobuf:"bytes,4,req,name=tokenTTL"`
}

type KDexObjectStatus struct {
	// For Kubernetes API conventions, see:
	// https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties

	// observedGeneration is the most recent generation observed for this resource. It corresponds to the
	// resource's generation, which is updated on mutation by the API Server.
	// +kubebuilder:validation:Optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty" protobuf:"varint,1,opt,name=observedGeneration"`

	// conditions represent the current state of the resource.
	// Each condition has a unique type and reflects the status of a specific aspect of the resource.
	//
	// Standard condition types include:
	// - "Progressing": the resource is being created or updated
	// - "Ready": the resource is fully functional
	// - "Degraded": the resource failed to reach or maintain its desired state
	//
	// The status of each condition is one of True, False, or Unknown.
	// +listType=map
	// +listMapKey=type
	// +patchMergeKey=type
	// +patchStrategy=merge
	// +kubebuilder:validation:Optional
	Conditions []metav1.Condition `json:"conditions,omitempty" patchStrategy:"merge" patchMergeKey:"type" protobuf:"bytes,2,rep,name=conditions"`

	// attributes hold state of the resource as key/value pairs.
	// +kubebuilder:validation:MaxProperties=64
	// +kubebuilder:validation:Optional
	Attributes map[string]string `json:"attributes,omitempty" protobuf:"bytes,3,rep,name=attributes"`
}

// +structType=atomic
type KDexObjectReference struct {
	// Name of the referent.
	// +kubebuilder:validation:Required
	Name string `json:"name" protobuf:"bytes,1,req,name=name"`

	// Kind is the type of resource being referenced
	// +kubebuilder:validation:Required
	Kind string `json:"kind" protobuf:"bytes,2,req,name=kind"`

	// Namespace, if set, causes the lookup for the namespace scoped Kind of the referent to use the specified
	// namespace. If not set, the namespace of the resource will be used to lookup the namespace scoped Kind of the
	// referent. A namespace other than the referrer's own must be listed in the KDexHost's spec.referenceNamespaces,
	// or the reference is refused.
	// If the referring resource is cluster scoped, this field is ignored.
	// Defaulted to nil.
	// +kubebuilder:validation:Optional
	Namespace string `json:"namespace,omitempty" protobuf:"bytes,3,opt,name=namespace"`
}

// KDexFunctionMetadata defines the metadata for the function.
type Metadata struct {
	// Tags are used for grouping and searching functions.
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:MaxItems=16
	// +patchMergeKey=name
	// +patchStrategy=merge
	// +listType=map
	// +listMapKey=name
	Tags []Tag `json:"tags,omitempty" patchStrategy:"merge" patchMergeKey:"name" protobuf:"bytes,1,rep,name=tags"`

	// Contact provides contact information for the function's owner.
	// +kubebuilder:validation:Optional
	Contact *ContactInfo `json:"contact,omitempty" protobuf:"bytes,2,opt,name=contact"`
}

// ModulePolicy defines the policy for the use of JavaScript Modules.
// +kubebuilder:validation:Enum=ExternalDependencies;Loose;ModulesRequired;Strict
type ModulePolicy string

const (
	// LooseModulePolicy means that a) JavaScript references are not required to be JavaScript modules and b) JavaScript references may contain embed dependencies.
	LooseModulePolicy ModulePolicy = "Loose"
	// ExternalDependenciesModulePolicy means that a) JavaScript references are not required to be JavaScript modules and b) JavaScript references may not contain embed dependencies.
	ExternalDependenciesModulePolicy ModulePolicy = "ExternalDependencies"
	// ModulesRequiredModulePolicy means that a) JavaScript references are required to be JavaScript modules and b) JavaScript references may contain embed dependencies.
	ModulesRequiredModulePolicy ModulePolicy = "ModulesRequired"
	// StrictModulePolicy means that a) JavaScript references are required to be JavaScript modules and b) JavaScript references may not contain embed dependencies.
	StrictModulePolicy ModulePolicy = "Strict"
)

type NavigationHints struct {
	// icon is the name of the icon to display next to the menu entry for this page.
	// +kubebuilder:validation:Optional
	Icon string `json:"icon,omitempty" protobuf:"bytes,1,opt,name=icon"`

	// weight is a property that influences the position of the page menu entry. Items at each level are sorted first by ascending weight and then ascending lexicographically.
	// +kubebuilder:validation:Optional
	Weight *resource.Quantity `json:"weight,omitempty" protobuf:"bytes,2,opt,name=weight"`
}

type OIDCProvider struct {

	// oidcProviderURL is the ISSUER URL of the OIDC provider, e.g.
	// `https://accounts.google.com` -- NOT the discovery document URL.
	//
	// The client appends `/.well-known/openid-configuration` to this value
	// itself, and then requires the `issuer` advertised in that document to
	// equal what was passed in. A discovery URL therefore fails twice over:
	// the doubled path 404s, and even if it resolved the issuer comparison
	// rejects it.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MaxLength=2048
	// +kubebuilder:validation:XValidation:rule="!self.endsWith('/.well-known/openid-configuration')",message="oidcProviderURL must be the issuer URL, not the discovery document URL: drop the /.well-known/openid-configuration suffix"
	OIDCProviderURL string `json:"oidcProviderURL" protobuf:"bytes,4,req,name=oidcProviderURL"`

	// scopes is a list of additional OAuth 2.0 scopes to request from the
	// provider. They are appended to the always-requested `openid`, `profile`
	// and `email`.
	//
	// These are SCOPES, not roles: a value here is sent to the provider in the
	// `scope` parameter, and most providers reject the whole authorization
	// request with `invalid_scope` when handed something they do not publish
	// in `scopes_supported`. Put role names in a KDexRoleBinding instead.
	//
	// Include `offline_access` to ask the provider for a refresh token, which
	// lets the host re-derive the session from the provider on renewal instead
	// of replaying the claims captured at login -- and so notice an account
	// that has since been suspended or had its consent withdrawn. Requesting
	// it also forces a consent prompt on every login.
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:MaxItems=32
	// +kubebuilder:validation:items:MaxLength=256
	Scopes []string `json:"scopes,omitempty" protobuf:"bytes,5,rep,name=scopes"`

	// roleBindingClaim is the OIDC/identity claim whose value KDexRoleBinding.Subject
	// is matched against. Default "sub" preserves matching the opaque provider
	// subject. Set to "email" (with a provider like Google that issues an opaque
	// numeric sub) so operators can author bindings against a human-readable,
	// regex-matchable value (an exact address, or /@acme\.com$/). When the named
	// claim is absent or empty for a login (e.g. a local or PAT credential),
	// matching falls back to "sub".
	// +kubebuilder:validation:Optional
	// +kubebuilder:default="sub"
	// +kubebuilder:validation:MaxLength=256
	RoleBindingClaim string `json:"roleBindingClaim,omitempty" protobuf:"bytes,6,opt,name=roleBindingClaim"`

	// requireEmailVerified gates use of the email claim as the role-binding key on
	// email_verified == true in the login claims. It only has effect when
	// roleBindingClaim == "email". Unset defaults to TRUE (a pointer, so "unset"
	// resolves to the SECURE value rather than Go's zero-value false): an unverified
	// email is a role-authoring key an attacker could assert at a permissive IdP.
	// Google satisfies this automatically. Set explicitly to false only for a
	// trusted enterprise IdP that does not emit email_verified.
	// +kubebuilder:validation:Optional
	RequireEmailVerified *bool `json:"requireEmailVerified,omitempty" protobuf:"varint,7,opt,name=requireEmailVerified"`
}

// OpenAPI holds the configuration for the host's OpenAPI support.
type OpenAPI struct {
	// typesToInclude specifies which route types will be outputted to the OpenAPI endpoint.
	// +kubebuilder:default:={"BACKEND","FUNCTION","PAGE","SYSTEM"}
	TypesToInclude []TypeToInclude `json:"typesToInclude" protobuf:"bytes,5,rep,name=typesToInclude"`
}

// PackageReference specifies the name and version of an NPM package. Prefereably the package should be available from
// the public npm registry. If the package is not available from the public npm registry, a secretRef should be
// associated with the ServiceAccount named in ServiceAccountRef to authenticate to the npm registry.
// That package must contain an ES module for use in the browser.
type PackageReference struct {
	// exportMapping is a mapping of the module's exports that will be used when the module import is written. e.g. `import [exportMapping] from [module_name];`. If exportMapping is not provided the module will be written as `import [module_name];`
	// +kubebuilder:validation:Optional
	ExportMapping string `json:"exportMapping,omitempty" protobuf:"bytes,3,opt,name=exportMapping"`

	// name contains a scoped npm package name.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Pattern=^@[a-z0-9-~][a-z0-9-._~]*\/[a-z0-9-~][a-z0-9-._~]*$
	Name string `json:"name" protobuf:"bytes,1,req,name=name"`

	// registry is the URL of the NPM registry that holds the package. If not set the default registry will be used.
	// +kubebuilder:validation:Optional
	Registry string `json:"registry,omitempty" protobuf:"bytes,2,opt,name=registry"`

	// secretRef is a reference to a secret containing authentication credentials for the NPM registry that holds the package.
	//
	// The Secret must match the following:
	//
	// - is annotated with 'kdex.dev/secret-type = npm' (single)
	//     - must contain key '.npmrc' (formatted as a complete .npmrc file)
	//     - the .npmrc file must contain a credential entry for the registry specified in the PackageReference
	// - is in the host's own namespace: secretRef.namespace is not supported (host-manager#242)
	//
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:XValidation:rule=`self.kind == "Secret"`,message="'kind' must be Secret"
	// +kubebuilder:validation:XValidation:rule=`!has(self.__namespace__) || self.__namespace__ == ""`,message="secretRef.namespace is not supported: the Secret must be in the host's own namespace"
	SecretRef *KDexObjectReference `json:"secretRef,omitempty" protobuf:"bytes,4,opt,name=secretRef"`

	// version contains a specific npm package version.
	// +kubebuilder:validation:Required
	Version string `json:"version" protobuf:"bytes,2,req,name=version"`
}

func (p *PackageReference) ToImportStatement() string {
	var buffer bytes.Buffer

	buffer.WriteString("import ")
	if p.ExportMapping != "" {
		buffer.WriteString(p.ExportMapping)
		buffer.WriteString(" from ")
	}
	buffer.WriteString("\"")
	buffer.WriteString(p.Name)
	buffer.WriteString("\";")

	return buffer.String()
}

func (p *PackageReference) ToScriptTag() string {
	return fmt.Sprintf(importStatementTemplate, p.ToImportStatement())
}

type PathItem struct {
	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Type=object
	Connect *runtime.RawExtension `json:"connect,omitempty" yaml:"connect,omitempty"`

	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Type=object
	Delete *runtime.RawExtension `json:"delete,omitempty" yaml:"delete,omitempty"`

	// +kubebuilder:validation:Optional
	Description string `json:"description,omitempty" yaml:"description,omitempty"`

	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Type=object
	Get *runtime.RawExtension `json:"get,omitempty" yaml:"get,omitempty"`

	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Type=object
	Head *runtime.RawExtension `json:"head,omitempty" yaml:"head,omitempty"`

	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Type=object
	Options *runtime.RawExtension `json:"options,omitempty" yaml:"options,omitempty"`

	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Optional
	Parameters []runtime.RawExtension `json:"parameters,omitempty" yaml:"parameters,omitempty"`

	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Type=object
	Patch *runtime.RawExtension `json:"patch,omitempty" yaml:"patch,omitempty"`

	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Type=object
	Post *runtime.RawExtension `json:"post,omitempty" yaml:"post,omitempty"`

	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Type=object
	Put *runtime.RawExtension `json:"put,omitempty" yaml:"put,omitempty"`

	// +kubebuilder:validation:Optional
	Summary string `json:"summary,omitempty" yaml:"summary,omitempty"`

	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Type=object
	Trace *runtime.RawExtension `json:"trace,omitempty" yaml:"trace,omitempty"`
}

func (pi *PathItem) GetConnect() *openapi.Operation {
	if pi.Connect == nil {
		return nil
	}
	var op openapi.Operation
	_ = op.UnmarshalJSON(pi.Connect.Raw)
	return &op
}

func (pi *PathItem) GetDelete() *openapi.Operation {
	if pi.Delete == nil {
		return nil
	}
	var op openapi.Operation
	_ = op.UnmarshalJSON(pi.Delete.Raw)
	return &op
}

func (pi *PathItem) GetGet() *openapi.Operation {
	if pi.Get == nil {
		return nil
	}
	var op openapi.Operation
	_ = op.UnmarshalJSON(pi.Get.Raw)
	return &op
}

func (pi *PathItem) GetHead() *openapi.Operation {
	if pi.Head == nil {
		return nil
	}
	var op openapi.Operation
	_ = op.UnmarshalJSON(pi.Head.Raw)
	return &op
}

func (pi *PathItem) GetOp(method string) *openapi.Operation {
	switch method {
	case "CONNECT":
		return pi.GetConnect()
	case "DELETE":
		return pi.GetDelete()
	case "GET":
		return pi.GetGet()
	case "HEAD":
		return pi.GetHead()
	case "OPTIONS":
		return pi.GetOptions()
	case "PATCH":
		return pi.GetPatch()
	case "POST":
		return pi.GetPost()
	case "PUT":
		return pi.GetPut()
	case "TRACE":
		return pi.GetTrace()
	}
	return nil
}

func (pi *PathItem) GetOptions() *openapi.Operation {
	if pi.Options == nil {
		return nil
	}
	var op openapi.Operation
	_ = op.UnmarshalJSON(pi.Options.Raw)
	return &op
}

func (pi *PathItem) GetParameters() []openapi.Parameter {
	ps := make([]openapi.Parameter, 0, len(pi.Parameters))
	for _, _raw := range pi.Parameters {
		var p = openapi.Parameter{}
		_ = p.UnmarshalJSON(_raw.Raw)
		ps = append(ps, p)
	}
	return ps
}

func (pi *PathItem) GetPatch() *openapi.Operation {
	if pi.Patch == nil {
		return nil
	}
	var op openapi.Operation
	_ = op.UnmarshalJSON(pi.Patch.Raw)
	return &op
}

func (pi *PathItem) GetPost() *openapi.Operation {
	if pi.Post == nil {
		return nil
	}
	var op openapi.Operation
	_ = op.UnmarshalJSON(pi.Post.Raw)
	return &op
}

func (pi *PathItem) GetPut() *openapi.Operation {
	if pi.Put == nil {
		return nil
	}
	var op openapi.Operation
	_ = op.UnmarshalJSON(pi.Put.Raw)
	return &op
}

func (pi *PathItem) GetTrace() *openapi.Operation {
	if pi.Trace == nil {
		return nil
	}
	var op openapi.Operation
	_ = op.UnmarshalJSON(pi.Trace.Raw)
	return &op
}

func (pi *PathItem) SetConnect(op *openapi.Operation) {
	if op == nil {
		return
	}
	raw, _ := op.MarshalJSON()
	pi.Connect = &runtime.RawExtension{Raw: raw}
}

func (pi *PathItem) SetDelete(op *openapi.Operation) {
	if op == nil {
		return
	}
	raw, _ := op.MarshalJSON()
	pi.Delete = &runtime.RawExtension{Raw: raw}
}

func (pi *PathItem) SetGet(op *openapi.Operation) {
	if op == nil {
		return
	}
	raw, _ := op.MarshalJSON()
	pi.Get = &runtime.RawExtension{Raw: raw}
}

func (pi *PathItem) SetHead(op *openapi.Operation) {
	if op == nil {
		return
	}
	raw, _ := op.MarshalJSON()
	pi.Head = &runtime.RawExtension{Raw: raw}
}

func (pi *PathItem) SetOp(method string, op *openapi.Operation) {
	switch method {
	case "CONNECT":
		pi.SetConnect(op)
	case "DELETE":
		pi.SetDelete(op)
	case "GET":
		pi.SetGet(op)
	case "HEAD":
		pi.SetHead(op)
	case "OPTIONS":
		pi.SetOptions(op)
	case "PATCH":
		pi.SetPatch(op)
	case "POST":
		pi.SetPost(op)
	case "PUT":
		pi.SetPut(op)
	case "TRACE":
		pi.SetTrace(op)
	}
}

func (pi *PathItem) SetOptions(op *openapi.Operation) {
	if op == nil {
		return
	}
	raw, _ := op.MarshalJSON()
	pi.Options = &runtime.RawExtension{Raw: raw}
}

func (pi *PathItem) SetParameters(ps []openapi.Parameter) {
	if len(ps) == 0 {
		return
	}
	_raw := []runtime.RawExtension{}
	for _, p := range ps {
		raw, _ := p.MarshalJSON()
		_raw = append(_raw, runtime.RawExtension{Raw: raw})
	}
	pi.Parameters = _raw
}

func (pi *PathItem) SetPatch(op *openapi.Operation) {
	if op == nil {
		return
	}
	raw, _ := op.MarshalJSON()
	pi.Patch = &runtime.RawExtension{Raw: raw}
}

func (pi *PathItem) SetPost(op *openapi.Operation) {
	if op == nil {
		return
	}
	raw, _ := op.MarshalJSON()
	pi.Post = &runtime.RawExtension{Raw: raw}
}

func (pi *PathItem) SetPut(op *openapi.Operation) {
	if op == nil {
		return
	}
	raw, _ := op.MarshalJSON()
	pi.Put = &runtime.RawExtension{Raw: raw}
}

func (pi *PathItem) SetTrace(op *openapi.Operation) {
	if op == nil {
		return
	}
	raw, _ := op.MarshalJSON()
	pi.Trace = &runtime.RawExtension{Raw: raw}
}

// +kubebuilder:validation:XValidation:rule="!has(self.patternPath) || self.patternPath.startsWith(self.basePath)",message="if patternPath is specified, basePath must be a prefix of patternPath"
type Paths struct {
	// basePath is the shortest path by which the page may be accessed. It must not contain path parameters. This path will be used in site navigation. For a localized page (the default) it is also registered under a literal "/<lang>" prefix for every non-default language.
	// +kubebuilder:validation:Pattern=`^/`
	// +kubebuilder:validation:Required
	BasePath string `json:"basePath" protobuf:"bytes,1,opt,name=basePath"`

	// patternPath, which must be prefixed by BasePath, is an extension of basePath that adds pattern matching as defined by https://pkg.go.dev/net/http#hdr-Patterns-ServeMux. For a localized page it is also registered under a literal "/<lang>" prefix for every non-default language. Not allowed on a text page (mimeType set).
	// +kubebuilder:validation:Optional
	PatternPath string `json:"patternPath,omitempty" protobuf:"bytes,2,opt,name=patternPath"`
}

// RewriteSpec makes a KDexPage an internal alias of another KDexPage or
// KDexFunction on the same host: the page's routes serve the target's response
// without a redirect. See kdex-tech/host-manager#217.
type RewriteSpec struct {
	// targetRef names the KDexPage or KDexFunction whose response this page serves. It is resolved in the page's own namespace; namespace is ignored.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:XValidation:rule="self.name.size() > 0",message="rewrite.targetRef.name must not be empty"
	// +kubebuilder:validation:XValidation:rule=`self.kind == "KDexPage" || self.kind == "KDexFunction"`,message="'kind' must be either KDexPage or KDexFunction"
	TargetRef KDexObjectReference `json:"targetRef" protobuf:"bytes,1,req,name=targetRef"`

	// path is joined to the target's basePath with exactly one '/'. {name} placeholders are substituted from this page's patternPath wildcards. Empty means the target's own registered route.
	// +kubebuilder:validation:MaxLength=512
	// +kubebuilder:validation:Pattern=`^[^:?#]*$`
	// +kubebuilder:validation:XValidation:rule="!self.contains('//') && !self.matches('(^|/)[.][.]?(/|$)')",message="rewrite.path must not contain '//', '.' or '..' segments"
	// +kubebuilder:validation:Optional
	Path string `json:"path,omitempty" protobuf:"bytes,2,opt,name=path"`

	// canonical, when true, adds `Link: <target URL>; rel="canonical"` so the alias does not compete with the target in search indexes.
	// +kubebuilder:validation:Optional
	Canonical bool `json:"canonical,omitempty" protobuf:"varint,3,opt,name=canonical"`
}

type Registries struct {
	// imageRegistry is the default image registry used by this host. If not set the value will be inherited from the default configuration.
	// Credentials should be provided as a Secret associated to the ServiceAccount referenced by spec.serviceAccountRef.
	// +kubebuilder:validation:Optional
	ImageRegistry string `json:"imageRegistry,omitempty" protobuf:"bytes,1,opt,name=imageRegistry"`

	// npmRegistry is the default npm registry used by this host. If not set the value will be inherited from the default configuration.
	// Credentials should be provided as a Secret associated to the ServiceAccount referenced by spec.serviceAccountRef.
	// +kubebuilder:validation:Optional
	NpmRegistry string `json:"npmRegistry,omitempty" protobuf:"bytes,2,opt,name=npmRegistry"`
}

// Routing defines the desired routing configuration for the host.
type Routing struct {
	// domains are the names by which this host is addressed. The first domain listed is the preferred domain. The domains may contain wildcard prefix in the form '*.'. Longest match always wins.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:Items:Format=hostname
	Domains []string `json:"domains" protobuf:"bytes,1,rep,name=domains"`

	// ingressClassName is the name of an IngressClass cluster resource. Ingress
	// controller implementations use this field to know whether they should be
	// serving this Ingress resource, by a transitive connection
	// (controller -> IngressClass -> Ingress resource). Although the
	// `kubernetes.io/ingress.class` annotation (simple constant name) was never
	// formally defined, it was widely supported by Ingress controllers to create
	// a direct binding between Ingress controller and Ingress resources. Newly
	// created Ingress resources should prefer using the field. However, even
	// though the annotation is officially deprecated, for backwards compatibility
	// reasons, ingress controllers should still honor that annotation if present.
	// +kubebuilder:validation:Optional
	IngressClassName *string `json:"ingressClassName,omitempty" protobuf:"bytes,2,opt,name=ingressClassName"`

	// scheme is the scheme to use for the host. If not specified https is assumed.
	// +kubebuilder:validation:Optional
	// +kubebuilder:default:="https"
	Scheme string `json:"scheme" protobuf:"bytes,3,opt,name=scheme"`

	// strategy is the routing strategy to use. If not specified Ingress is assumed.
	// +kubebuilder:validation:Optional
	// +kubebuilder:default:="Ingress"
	Strategy RoutingStrategy `json:"strategy,omitempty" protobuf:"bytes,4,opt,name=strategy,casttype=RoutingStrategy"`

	// parentRefs is the list of Gateways the generated HTTPRoute attaches to
	// when strategy is HTTPRoute. Each entry follows the
	// gateway.networking.k8s.io/v1 ParentReference shape (name, namespace,
	// sectionName, port, kind, group). Ignored when strategy is Ingress.
	// When unset under HTTPRoute strategy, the host-manager falls back to
	// the operator's chart-level default parent Gateway.
	// +kubebuilder:validation:Optional
	ParentRefs []gatewayv1.ParentReference `json:"parentRefs,omitempty" protobuf:"bytes,5,rep,name=parentRefs"`

	// hsts tunes the Strict-Transport-Security header host-manager sends on
	// rendered pages when scheme is https. Unset sends max-age=31536000 with
	// neither includeSubDomains nor preload.
	// +kubebuilder:validation:Optional
	HSTS *HSTS `json:"hsts,omitempty" protobuf:"bytes,6,opt,name=hsts"`
}

// HSTS tunes the Strict-Transport-Security response header.
// +kubebuilder:validation:XValidation:rule="!has(self.preload) || !self.preload || (has(self.includeSubDomains) && self.includeSubDomains && (!has(self.maxAge) || self.maxAge >= 31536000))",message="preload requires includeSubDomains and a maxAge of at least 31536000"
type HSTS struct {
	// maxAge in seconds. 0 sends max-age=0, which tells browsers to forget
	// the policy (the way to back one out). Unset means 31536000.
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=63072000
	MaxAge *int32 `json:"maxAge,omitempty" protobuf:"varint,1,opt,name=maxAge"`
	// includeSubDomains extends the policy to every subdomain. Opt-in:
	// it pins tenant subdomains of the same apex.
	// +kubebuilder:validation:Optional
	IncludeSubDomains bool `json:"includeSubDomains,omitempty" protobuf:"varint,2,opt,name=includeSubDomains"`
	// preload adds the preload token. The HSTS preload list requires
	// includeSubDomains and a max-age of at least 31536000.
	// +kubebuilder:validation:Optional
	Preload bool `json:"preload,omitempty" protobuf:"varint,3,opt,name=preload"`
}

// RoutingStrategy defines the routing strategy to use.
// +kubebuilder:validation:Enum=Ingress;HTTPRoute
type RoutingStrategy string

const (
	// HTTPRouteRoutingStrategy uses HTTPRoute to expose the host.
	HTTPRouteRoutingStrategy RoutingStrategy = "HTTPRoute"
	// IngressRoutingStrategy uses Ingress to expose the host.
	IngressRoutingStrategy RoutingStrategy = "Ingress"
)

type Runtime struct {
	// env is an optional list of environment variables to set in the container.
	// +kubebuilder:validation:Optional
	// +patchMergeKey=name
	// +patchStrategy=merge
	// +listType=map
	// +listMapKey=name
	Env []corev1.EnvVar `json:"env,omitempty" patchStrategy:"merge" patchMergeKey:"name" protobuf:"bytes,1,rep,name=env"`

	// replicas is the number of desired pods. This is a pointer to distinguish between explicit
	// zero and not specified. Defaults to 1.
	// +kubebuilder:validation:Optional
	Replicas *int32 `json:"replicas,omitempty" protobuf:"varint,2,opt,name=replicas"`

	// resources defines the compute resources required by the container.
	// More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
	// +kubebuilder:validation:Optional
	Resources *corev1.ResourceRequirements `json:"resources,omitempty" protobuf:"bytes,3,opt,name=resources"`
}

// ScalingConfig defines scaling parameters.
type ScalingConfig struct {
	// activationScale controls the minimum number of replicas that will be created
	// when the Function scales up from zero. After the Function has reached this
	// scale one time, this value is ignored. This means that the Function will
	// scale down after the activation scale is reached if the actual traffic
	// received needs a smaller scale.
	//
	// When the Function is created, the larger of activation scale and lower
	// bound is automatically chosen as the initial target scale.
	//
	// Knative's autoscaling webhook requires activation-scale >= 2 when set.
	// The CRD therefore carries NO default (a baked default of 1 made every
	// scaling-block CR un-deployable) and a Minimum of 2. When unset, the
	// pointer stays nil, host-manager omits the
	// autoscaling.knative.dev/activation-scale annotation, and Knative falls
	// back to its own behavior. See kdex-tech/kdex-crds#8.
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Minimum=2
	ActivationScale *int32 `json:"activationScale,omitempty" protobuf:"varint,1,opt,name=activationScale"`

	// initialScale controls the initial target scale a Function must reach
	// immediately after it is created before it is marked as Ready. After the
	// Function has reached this scale one time, this value is ignored. This
	// means that the Function will scale down after the initial target scale
	// is reached if the actual traffic received only needs a smaller scale.
	//
	// When the Function is created, the larger of initialScale and
	// minScale is automatically chosen as the initial target scale.
	//
	// +kubebuilder:validation:Optional
	// +kubebuilder:default:=1
	InitialScale *int32 `json:"initialScale,omitempty" protobuf:"varint,2,opt,name=initialScale"`

	// maxScale controls the maximum number of replicas that each Function
	// should have. The autoscaler will attempt to never have more than this
	// number of replicas running, or in the process of being created, at any
	// one point in time.
	// +kubebuilder:validation:Optional
	// +kubebuilder:default:=0
	MaxScale *int32 `json:"maxScale,omitempty" protobuf:"varint,3,opt,name=maxScale"`

	// metric defines which metric type is watched by the Autoscaler.
	// +kubebuilder:validation:Enum="concurrency";"rps"
	// +kubebuilder:validation:Optional
	// +kubebuilder:default:="concurrency"
	Metric *string `json:"metric,omitempty" protobuf:"bytes,4,opt,name=metric"`

	// minScale controls the minimum number of replicas that each Function
	// should have. The autoscaler will attempt to never have less than this
	// number of replicas at any one point in time.
	// +kubebuilder:validation:Optional
	// +kubebuilder:default:=0
	MinScale *int32 `json:"minScale,omitempty" protobuf:"varint,5,opt,name=minScale"`

	// panicThresholdPercentage defines when the Autoscaler will move from stable
	// mode into panic mode.
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Minimum=110
	// +kubebuilder:validation:Maximum=1000
	// +kubebuilder:default:=200
	PanicThresholdPercentage *int32 `json:"panicThresholdPercentage,omitempty" protobuf:"varint,6,opt,name=panicThresholdPercentage"`

	// The panic window is defined as a percentage of the stable window to
	// assure that both are relative to each other in a working way.
	//
	// panicWindowPercentage indicates how the window over which historical
	// data is evaluated will shrink upon entering panic mode. For example,
	// a value of 10.0 means that in panic mode the window will be 10% of the
	// stable window size.
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=100
	// +kubebuilder:default:=10
	PanicWindowPercentage *int32 `json:"panicWindowPercentage,omitempty" protobuf:"varint,7,opt,name=panicWindowPercentage"`

	// scaleDownDelay specifies a time window which must pass at reduced
	// concurrency before a scale-down decision is applied. This can be useful,
	// for example, to keep containers around for a configurable duration to
	// avoid a cold start penalty if new requests come in. Unlike setting a lower
	// bound, the revision will eventually be scaled down if reduced concurrency
	// is maintained for the delay period.
	// +kubebuilder:validation:Optional
	// +kubebuilder:default:="0s"
	ScaleDownDelay *metav1.Duration `json:"scaleDownDelay,omitempty" protobuf:"bytes,8,opt,name=scaleDownDelay"`

	// scaleToZeroPodRetentionPeriod determines the minimum amount of time that
	// the last pod will remain active after the Autoscaler decides to scale pods
	// to zero. This can be useful to avoid a cold start penalty if new requests
	// come in. Unlike setting a lower bound, the revision will eventually be
	// scaled down if reduced concurrency is maintained for the delay period.
	// +kubebuilder:validation:Optional
	// +kubebuilder:default:="0s"
	ScaleToZeroPodRetentionPeriod *metav1.Duration `json:"scaleToZeroPodRetentionPeriod,omitempty" protobuf:"bytes,9,opt,name=scaleToZeroPodRetentionPeriod"`

	// stableWindow defines the sliding time window over which metrics are
	// averaged to provide the input for scaling decisions when the autoscaler
	// is not in Panic mode.
	// +kubebuilder:validation:Optional
	// +kubebuilder:default:="60s"
	StableWindow *metav1.Duration `json:"stableWindow,omitempty" protobuf:"bytes,10,opt,name=stableWindow"`

	// target provides the Autoscaler with a target value that it tries to
	// maintain for the configured metric. This value is metric agnostic. This
	// means the target is simply an integer value, which can be applied for any
	// metric type.
	// +kubebuilder:validation:Optional
	Target *int32 `json:"target,omitempty" protobuf:"varint,11,opt,name=target"`

	// targetUtilizationPercentage specifies what percentage of the previously
	// specified target should actually be targeted by the Autoscaler. This is
	// also known as specifying the hotness at which a replica runs, which causes
	// the Autoscaler to scale up before the defined hard limit is reached.
	// +kubebuilder:validation:Optional
	// +kubebuilder:default:=70
	TargetUtilizationPercentage *int32 `json:"targetUtilizationPercentage,omitempty" protobuf:"varint,12,opt,name=targetUtilizationPercentage"`
}

// +kubebuilder:validation:ExactlyOneOf=script;scriptSrc
type ScriptDef struct {
	// script is the content that will be added to a `<script>` element when rendered.
	// +kubebuilder:validation:Optional
	Script string `json:"script,omitempty" protobuf:"bytes,1,opt,name=script"`

	// scriptSrc is a value for a `<script>` `src` attribute. It must be either and absolute URL with a protocol and host
	// or it must be relative to the `ingressPath` field of the specified Backend.
	// +kubebuilder:validation:Optional
	ScriptSrc string `json:"scriptSrc,omitempty" protobuf:"bytes,2,opt,name=scriptSrc"`

	// footScript is a flag for script or scriptSrc that indicates if the tag should be added in the head of the page or at the foot. The default is false (add to head). To add the script to the foot of the page set footScript to true.
	// +kubebuilder:validation:Optional
	// +kubebuilder:default:=false
	FootScript bool `json:"footScript,omitempty" protobuf:"varint,3,opt,name=footScript"`

	// attributes are key/value pairs that will be added to the element when rendered.
	// +kubebuilder:validation:MaxProperties=10
	// +kubebuilder:validation:Optional
	Attributes map[string]string `json:"attributes,omitempty" protobuf:"bytes,4,rep,name=attributes"`
}

func (s *ScriptDef) ToFootTag() string {
	if s.FootScript {
		return s.ToTag()
	}

	return ""
}

func (s *ScriptDef) ToHeadTag() string {
	if s.FootScript {
		return ""
	}

	return s.ToTag()
}

func (s *ScriptDef) ToTag() string {
	var buffer bytes.Buffer

	if s.ScriptSrc != "" {
		buffer.WriteString("<script")
		for key, value := range s.Attributes {
			if key == src {
				continue
			}
			buffer.WriteRune(' ')
			buffer.WriteString(key)
			buffer.WriteString("=\"")
			buffer.WriteString(value)
			buffer.WriteRune('"')
		}
		buffer.WriteString(" src=\"")
		buffer.WriteString(s.ScriptSrc)
		buffer.WriteString("\"></script>")
	} else if s.Script != "" {
		buffer.WriteString("<script")
		for key, value := range s.Attributes {
			if key == src {
				continue
			}
			buffer.WriteRune(' ')
			buffer.WriteString(key)
			buffer.WriteString("=\"")
			buffer.WriteString(value)
			buffer.WriteRune('"')
		}
		buffer.WriteString(">\n")
		buffer.WriteString(s.Script)
		buffer.WriteString("\n</script>")
	}

	return buffer.String()
}

type Secrets []corev1.Secret

func (s Secrets) Filter(predicate func(corev1.Secret) bool) []corev1.Secret {
	slices.SortFunc(s, func(a, b corev1.Secret) int {
		// Sort to Descending - newest to oldest
		return b.CreationTimestamp.Compare(a.CreationTimestamp.Time)
	})

	filtered := []corev1.Secret{}
	for _, secret := range s {
		if predicate(secret) {
			filtered = append(filtered, secret)
		}
	}
	return filtered
}

func (s Secrets) Find(predicate func(corev1.Secret) bool) *corev1.Secret {
	slices.SortFunc(s, func(a, b corev1.Secret) int {
		// Sort to Descending - newest to oldest
		return b.CreationTimestamp.Compare(a.CreationTimestamp.Time)
	})

	for i := range s {
		if predicate(s[i]) {
			return &s[i]
		}
	}
	return nil
}

// SecurityRequirement maps a security scheme name (e.g., 'bearer', 'oauth2') to a list of required scopes.
// Scopes follow the 'resource:resourceName:verb' format.
// Note: resourceName must be URL-encoded if it contains colons (':') to prevent misinterpretation
// by the entitlement pattern splitting logic.
type SecurityRequirement map[string][]string

// Source contains source information.
type Source struct {
	// builder is used to build the source code into an image.
	// +kubebuilder:validation:Optional
	Builder *Builder `json:"builder,omitempty" protobuf:"bytes,1,opt,name=builder"`

	// path is the path to the source code in the repository.
	// +kubebuilder:validation:Optional
	Path string `json:"path,omitempty" protobuf:"bytes,2,opt,name=path"`

	// repository is the git repository address to the source code.
	// +kubebuilder:validation:Required
	Repository string `json:"repository" protobuf:"bytes,3,req,name=repository"`

	// revision is the git revision (tag, branch or commit hash) to the source code.
	// +kubebuilder:validation:Required
	Revision string `json:"revision" protobuf:"bytes,4,req,name=revision"`

	// regenerate, when true, instructs the host-manager controller
	// to run the codegen Job on every reconcile even though source
	// is set — matching the behavior when source is unset. The
	// Job pushes regenerated handler stubs to a gen/<host>/<func>
	// branch in the source repository so the developer can review
	// and merge. Default false: source is treated as authoritative
	// and no codegen runs.
	// +kubebuilder:validation:Optional
	Regenerate *bool `json:"regenerate,omitempty" protobuf:"varint,5,opt,name=regenerate"`
}

type StyleDef struct {
	// style is the text content to be added into a `<style>` element when rendered.
	// +kubebuilder:validation:Optional
	Style string `json:"style,omitempty" protobuf:"bytes,1,opt,name=style"`

	// attributes are key/value pairs that will be added to the element as attributes when rendered.
	// +kubebuilder:validation:MaxProperties=10
	// +kubebuilder:validation:Optional
	Attributes map[string]string `json:"attributes,omitempty" protobuf:"bytes,2,rep,name=attributes"`
}

func (s *StyleDef) ToFootTag() string {
	return s.ToTag()
}

func (s *StyleDef) ToHeadTag() string {
	return s.ToTag()
}

func (s *StyleDef) ToTag() string {
	if s.Style == "" {
		return ""
	}

	var buffer bytes.Buffer

	buffer.WriteString("<style")
	for key, value := range s.Attributes {
		buffer.WriteRune(' ')
		buffer.WriteString(key)
		buffer.WriteString("=\"")
		buffer.WriteString(value)
		buffer.WriteRune('"')
	}
	buffer.WriteString(">\n")
	buffer.WriteString(s.Style)
	buffer.WriteString("\n</style>")

	return buffer.String()
}

type Tag struct {
	// +kubebuilder:validation:Required
	Name string `json:"name" protobuf:"bytes,1,req,name=name"`

	// +kubebuilder:validation:Optional
	Description string `json:"description,omitempty" protobuf:"bytes,2,opt,name=description"`

	// +kubebuilder:validation:Optional
	URL string `json:"url,omitempty" protobuf:"bytes,3,opt,name=url"`
}

type Translation struct {
	// lang is a string containing a BCP 47 language tag that identifies the set of translations.
	// See https://developer.mozilla.org/en-US/docs/Glossary/BCP_47_language_tag.
	// +kubebuilder:validation:Required
	Lang string `json:"lang" protobuf:"bytes,1,req,name=lang"`

	// keysAndValues is a map of key=/value pairs where the key is the identifier and the value is the translation of that key in the language specified by the lang property.
	// +kubebuilder:validation:MaxProperties=256
	// +kubebuilder:validation:MinProperties=1
	// +kubebuilder:validation:Required
	KeysAndValues map[string]string `json:"keysAndValues" protobuf:"bytes,2,rep,name=keysAndValues"`
}

// +kubebuilder:validation:Enum=BACKEND;FUNCTION;PAGE;SYSTEM
type TypeToInclude string

const (
	TypeBACKEND  TypeToInclude = "BACKEND"
	TypeFUNCTION TypeToInclude = "FUNCTION"
	TypePAGE     TypeToInclude = "PAGE"
	TypeSYSTEM   TypeToInclude = "SYSTEM"
)
