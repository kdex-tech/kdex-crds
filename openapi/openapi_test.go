package openapi

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	openapi "github.com/getkin/kin-openapi/openapi3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"
	kdexv1alpha1 "kdex.dev/crds/api/v1alpha1"
	"sigs.k8s.io/yaml"
)

func TestBuildOpenAPI(t *testing.T) {
	serverUrl := "http://test"
	tests := []struct {
		name         string
		functionName string
		paths        map[string]PathInfo
		filter       Filter
		assertions   func(t *testing.T, o *openapi.T)
	}{
		{
			name:         "no paths",
			functionName: "no-paths",
			assertions: func(t *testing.T, o *openapi.T) {
				assert.NotNil(t, o)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := Builder{
				TypesToInclude: []PathType{
					BackendPathType, FunctionPathType, PagePathType, SystemPathType,
				},
			}
			got := b.BuildOpenAPI(serverUrl, tt.functionName, tt.paths, tt.filter)
			tt.assertions(t, got)
		})
	}
}

// TestBuildOneOffByteIdentical pins the one-off document byte-for-byte against
// the openapi-spec.json the in-cluster codegen Job committed for real
// KDexFunctions (host-manager internal/generate marshals it with
// json.MarshalIndent(doc, "", "  "); entry-point.sh's echo adds the trailing
// newline). Client-side codegen depends on this: if the document drifts, a
// function regenerated locally differs from the one the cluster generates.
//
//   - tenancy-service: schemas, plus the used-scheme filter (only the
//     referenced bearer scheme and the Unauthorized response are emitted).
//   - user-service-auth: a public function that references no scheme.
func TestBuildOneOffByteIdentical(t *testing.T) {
	const serverURL = "https://dev.knowdrive.ai"

	for _, name := range []string{"tenancy-service", "user-service-auth"} {
		t.Run(name, func(t *testing.T) {
			crBytes, err := os.ReadFile(filepath.Join("testdata", "oneoff", name+".kdexfunction.yaml"))
			require.NoError(t, err)
			var fn kdexv1alpha1.KDexFunction
			require.NoError(t, yaml.Unmarshal(crBytes, &fn))

			doc, err := NewOneOffBuilder().BuildOneOff(serverURL, &fn)
			require.NoError(t, err)
			got, err := json.MarshalIndent(doc, "", "  ")
			require.NoError(t, err)
			got = append(got, '\n')

			want, err := os.ReadFile(filepath.Join("testdata", "oneoff", name+".openapi-spec.json"))
			require.NoError(t, err)
			assert.Equal(t, string(want), string(got))
		})
	}
}

// The one-off document must carry only the schemes its operations reference,
// even though the builder knows all of them.
func TestBuildOneOffEmitsOnlyReferencedSchemes(t *testing.T) {
	fn := &kdexv1alpha1.KDexFunction{}
	fn.Name = "fn"
	fn.Spec.API.BasePath = "/v1/fn"
	item := kdexv1alpha1.PathItem{}
	item.SetGet(&openapi.Operation{
		OperationID: "getThing",
		Security:    &openapi.SecurityRequirements{{"apiKeyHeader": {"things:*:read"}}},
		Responses:   openapi.NewResponses(),
	})
	fn.Spec.API.Paths = map[string]kdexv1alpha1.PathItem{"/v1/fn/thing": item}

	doc, err := NewOneOffBuilder().BuildOneOff("http://test", fn)
	require.NoError(t, err)

	assert.Equal(t, []string{"apiKeyHeader"}, slices.Collect(maps.Keys(doc.Components.SecuritySchemes)))
	assert.NotNil(t, doc.Components.Responses["Unauthorized"])
	assert.Empty(t, doc.Security, "a one-off document declares no document-level security")
}

// A requirement with no scopes ({bearer: []}) still names its scheme: the
// one-off document must define it, or a generator that ignores an unresolved
// scheme name would emit an unauthenticated operation (FUNCTION_CONTRACT.md
// §2.1).
func TestBuildOneOffRegistersScopelessSchemes(t *testing.T) {
	fn := &kdexv1alpha1.KDexFunction{}
	fn.Name = "fn"
	fn.Spec.API.BasePath = "/v1/fn"
	item := kdexv1alpha1.PathItem{}
	item.SetGet(&openapi.Operation{
		OperationID: "getThing",
		Security: &openapi.SecurityRequirements{
			{"bearer": {}},
			{"apiKeyHeader": {}},
		},
		Responses: openapi.NewResponses(),
	})
	fn.Spec.API.Paths = map[string]kdexv1alpha1.PathItem{"/v1/fn/thing": item}

	doc, err := NewOneOffBuilder().BuildOneOff("http://test", fn)
	require.NoError(t, err)

	assert.Equal(t, []string{"apiKeyHeader", "bearer"}, slices.Sorted(maps.Keys(doc.Components.SecuritySchemes)))
	assert.NotNil(t, doc.Components.Responses["Unauthorized"])
}

// TestBuildOneOffDeterministic pins a multi-path, multi-tag function: the
// one-off document is generator input and is hashed, so the same CR must give
// the same bytes on every build (map iteration must not leak into doc.Tags).
// Unlike the goldens above, multi-tag is not a cluster capture: its golden was
// produced by this package and reviewed by hand.
func TestBuildOneOffDeterministic(t *testing.T) {
	const serverURL = "https://dev.example.com"
	const name = "multi-tag"

	crBytes, err := os.ReadFile(filepath.Join("testdata", "oneoff", name+".kdexfunction.yaml"))
	require.NoError(t, err)
	var fn kdexv1alpha1.KDexFunction
	require.NoError(t, yaml.Unmarshal(crBytes, &fn))

	build := func() string {
		doc, err := NewOneOffBuilder().BuildOneOff(serverURL, &fn)
		require.NoError(t, err)
		got, err := json.MarshalIndent(doc, "", "  ")
		require.NoError(t, err)
		return string(got) + "\n"
	}

	first := build()
	for i := range 49 {
		require.Equal(t, first, build(), "build %d differs from the first", i+2)
	}

	want, err := os.ReadFile(filepath.Join("testdata", "oneoff", name+".openapi-spec.json"))
	require.NoError(t, err)
	assert.Equal(t, string(want), first)
}

// Two base paths that define the same schema name get a deterministic
// conflict key in the catalog, derived from the later base path.
func TestBuildOpenAPISchemaConflictKeyIsDeterministic(t *testing.T) {
	schema := func(desc string) map[string]*openapi.SchemaRef {
		return map[string]*openapi.SchemaRef{"Thing": {Value: &openapi.Schema{Description: desc}}}
	}
	paths := map[string]PathInfo{
		"/v1/a": {API: OpenAPI{BasePath: "/v1/a", Schemas: schema("a")}, Type: FunctionPathType},
		"/v1/b": {API: OpenAPI{BasePath: "/v1/b", Schemas: schema("b")}, Type: FunctionPathType},
	}
	b := Builder{TypesToInclude: AllPathTypes}

	sum := sha256.Sum256([]byte("/v1/b"))
	wantKey := "Thing:conflict:" + hex.EncodeToString(sum[:])[:8]

	for range 50 {
		doc := b.BuildOpenAPI("http://test", "host", paths, Filter{})
		assert.Equal(t, []string{"Thing", wantKey}, slices.Sorted(maps.Keys(doc.Components.Schemas)))
		assert.Equal(t, "a", doc.Components.Schemas["Thing"].Value.Description)
		assert.Equal(t, "b", doc.Components.Schemas[wantKey].Value.Description)
	}
}

// The catalog bytes feed host-manager's ETag, so the same input must give the
// same bytes on every build: map iteration must not leak into doc.Security.
func TestBuildOpenAPIDeterministic(t *testing.T) {
	api := func(fn string) OpenAPI {
		return *FromKDexAPI(&rawFn(map[string]kdexv1alpha1.PathItem{
			"/v1/" + fn + "/x": {Get: rawOp(okOp)},
			"/v1/" + fn + "/y": {Post: rawOp(okOp)},
		}, map[string]string{"Thing": `{"type":"string"}`}).Spec.API)
	}
	paths := map[string]PathInfo{
		"/v1/a": {API: api("a"), Type: FunctionPathType},
		"/v1/b": {API: api("b"), Type: FunctionPathType},
	}
	b := Builder{SecuritySchemes: SecuritySchemes(), TypesToInclude: AllPathTypes}

	build := func() string {
		got, err := json.MarshalIndent(b.BuildOpenAPI("http://test", "host", paths, Filter{}), "", "  ")
		require.NoError(t, err)
		return string(got)
	}

	first := build()
	for i := range 49 {
		require.Equal(t, first, build(), "build %d differs from the first", i+2)
	}
}

// rawFn is a function whose spec.api is given as raw JSON, the way a CR
// reaches the builder.
func rawFn(paths map[string]kdexv1alpha1.PathItem, schemas map[string]string) *kdexv1alpha1.KDexFunction {
	fn := &kdexv1alpha1.KDexFunction{}
	fn.Name = "fn"
	fn.Spec.API.BasePath = "/v1/fn"
	fn.Spec.API.Paths = paths
	for name, raw := range schemas {
		if fn.Spec.API.Schemas == nil {
			fn.Spec.API.Schemas = map[string]runtime.RawExtension{}
		}
		fn.Spec.API.Schemas[name] = runtime.RawExtension{Raw: []byte(raw)}
	}
	return fn
}

func rawOp(raw string) *runtime.RawExtension {
	return &runtime.RawExtension{Raw: []byte(raw)}
}

const okOp = `{"operationId":"op","responses":{"200":{"description":"OK"}}}`

// Two keys that normalise to one OpenAPI path would silently lose one key's
// operations, so the one-off builder refuses them, naming both keys sorted.
func TestBuildOneOffRefusesCollidingPaths(t *testing.T) {
	for name, keys := range map[string][2]string{
		"trailing slash": {"/v1/fn/x/", "/v1/fn/x"},
		"end anchor":     {"/v1/fn/x/{$}", "/v1/fn/x"},
		"wildcard":       {"/v1/fn/x/{rest...}", "/v1/fn/x/{rest}"},
	} {
		t.Run(name, func(t *testing.T) {
			fn := rawFn(map[string]kdexv1alpha1.PathItem{
				keys[0]: {Get: rawOp(okOp)},
				keys[1]: {Post: rawOp(okOp)},
			}, nil)

			doc, err := NewOneOffBuilder().BuildOneOff("http://test", fn)

			require.Error(t, err)
			assert.Nil(t, doc)
			sorted := slices.Sorted(slices.Values(keys[:]))
			assert.Contains(t, err.Error(), fmt.Sprintf("spec.api.paths keys %q and %q", sorted[0], sorted[1]))
		})
	}
}

// The catalog must not fail the host for one bad function: on a collision the
// lexically smaller source key wins, on every build.
func TestBuildOpenAPICollisionSmallerKeyWins(t *testing.T) {
	api := FromKDexAPI(&rawFn(map[string]kdexv1alpha1.PathItem{
		"/v1/fn/x/": {Get: rawOp(`{"operationId":"withSlash","responses":{"200":{"description":"OK"}}}`)},
		"/v1/fn/x":  {Get: rawOp(`{"operationId":"noSlash","responses":{"200":{"description":"OK"}}}`)},
	}, nil).Spec.API)
	paths := map[string]PathInfo{"/v1/fn": {API: *api, Type: FunctionPathType}}
	b := Builder{TypesToInclude: AllPathTypes}

	for range 50 {
		doc := b.BuildOpenAPI("http://test", "host", paths, Filter{})
		require.Equal(t, 1, doc.Paths.Len())
		assert.Equal(t, "noSlash", doc.Paths.Value("/v1/fn/x").Get.OperationID)
	}
}

// Raw JSON that fails to decode, or decodes to nothing, must not become a
// silently emptied operation or schema in generator input.
func TestBuildOneOffRefusesMalformedRaw(t *testing.T) {
	tests := []struct {
		name    string
		fn      *kdexv1alpha1.KDexFunction
		wantErr string
	}{
		{
			name: "operation that fails to decode",
			fn: rawFn(map[string]kdexv1alpha1.PathItem{
				"/v1/fn/x": {Get: rawOp(`{"responses": 5, "operationId":"x"}`)},
			}, nil),
			wantErr: `spec.api.paths["/v1/fn/x"].get: malformed operation`,
		},
		{
			name: "operation that decodes to nothing",
			fn: rawFn(map[string]kdexv1alpha1.PathItem{
				"/v1/fn/x": {Get: rawOp(okOp), Delete: rawOp(`{}`)},
			}, nil),
			wantErr: `spec.api.paths["/v1/fn/x"].delete: empty operation`,
		},
		{
			name: "parameter that fails to decode",
			fn: rawFn(map[string]kdexv1alpha1.PathItem{
				"/v1/fn/x": {Get: rawOp(okOp), Parameters: []runtime.RawExtension{{Raw: []byte(`{"in": 5}`)}}},
			}, nil),
			wantErr: `spec.api.paths["/v1/fn/x"].parameters[0]: malformed parameter`,
		},
		{
			name: "schema that fails to decode",
			fn: rawFn(map[string]kdexv1alpha1.PathItem{
				"/v1/fn/x": {Get: rawOp(okOp)},
			}, map[string]string{"S": `[1]`}),
			wantErr: `spec.api.schemas["S"]: malformed schema`,
		},
		{
			name: "schema that decodes to nothing",
			fn: rawFn(map[string]kdexv1alpha1.PathItem{
				"/v1/fn/x": {Get: rawOp(okOp)},
			}, map[string]string{"S": `null`}),
			wantErr: `spec.api.schemas["S"]: empty schema`,
		},
		{
			name: "operation with no raw JSON",
			fn: rawFn(map[string]kdexv1alpha1.PathItem{
				"/v1/fn/x": {Get: rawOp(okOp), Post: &runtime.RawExtension{}},
			}, nil),
			wantErr: `spec.api.paths["/v1/fn/x"].post: empty operation`,
		},
		{
			name: "parameter with no raw JSON",
			fn: rawFn(map[string]kdexv1alpha1.PathItem{
				"/v1/fn/x": {Get: rawOp(okOp), Parameters: []runtime.RawExtension{{}}},
			}, nil),
			wantErr: `spec.api.paths["/v1/fn/x"].parameters[0]: empty parameter`,
		},
		{
			name: "schema with no raw JSON",
			fn: rawFn(map[string]kdexv1alpha1.PathItem{
				"/v1/fn/x": {Get: rawOp(okOp)},
			}, map[string]string{"S": ``}),
			wantErr: `spec.api.schemas["S"]: empty schema`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc, err := NewOneOffBuilder().BuildOneOff("http://test", tt.fn)

			require.Error(t, err)
			assert.Nil(t, doc)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

// An empty schema object is the OpenAPI "any value" schema, not a malformed one.
func TestBuildOneOffAcceptsEmptySchemaObject(t *testing.T) {
	fn := rawFn(map[string]kdexv1alpha1.PathItem{
		"/v1/fn/x": {Get: rawOp(okOp)},
	}, map[string]string{"Any": `{}`})

	doc, err := NewOneOffBuilder().BuildOneOff("http://test", fn)

	require.NoError(t, err)
	assert.Contains(t, doc.Components.Schemas, "Any")
}

// The names host-manager matches when it strips and bridges API tokens. They
// are a wire contract (FUNCTION_CONTRACT.md §5.2, §6.1), so a change here is a
// breaking change for every host, not a refactor.
func TestSecurityNamesArePinned(t *testing.T) {
	assert.Equal(t, "X-API-TOKEN", APITokenHeader)
	assert.Equal(t, "api_token", APITokenQuery)
	assert.Equal(t, "/-/token", TokenPath)
	assert.Equal(t, "/-/oauth/authorize", OAuthAuthorizePath)

	schemes := *SecuritySchemes()
	assert.Equal(t, APITokenHeader, schemes["apiKeyCookie"].Value.Name)
	assert.Equal(t, APITokenHeader, schemes["apiKeyHeader"].Value.Name)
	assert.Equal(t, APITokenQuery, schemes["apiKeyQuery"].Value.Name)
	flows := schemes["oauth2"].Value.Flows
	for _, f := range []*openapi.OAuthFlow{flows.AuthorizationCode, flows.ClientCredentials, flows.Password} {
		assert.Equal(t, TokenPath, f.TokenURL)
	}
}

func TestSecuritySchemes(t *testing.T) {
	schemes := SecuritySchemes()
	names := slices.Sorted(maps.Keys(*schemes))
	assert.Equal(t, []string{"apiKeyCookie", "apiKeyHeader", "apiKeyQuery", "bearer", "oauth2", "oidc"}, names)
	assert.Equal(t, OAuthAuthorizePath, (*schemes)["oauth2"].Value.Flows.AuthorizationCode.AuthorizationURL)
}
