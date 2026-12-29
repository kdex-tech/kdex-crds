// Package openapi builds the OpenAPI 3.0 documents KDex publishes: the
// host-wide catalog served at /-/openapi and the one-off document for a single
// KDexFunction, which is the input to function code generation.
//
// It lives in kdex-crds so that every producer of those documents -- the
// host-manager catalog and in-cluster codegen Job, and client-side codegen
// (fngogen local / build-spec) -- runs ONE implementation. The one-off document
// is the contract a function image is generated from (FUNCTION_CONTRACT.md
// §2.1), so two copies drifting apart would let local and in-cluster codegen
// produce different servers from the same CR.
package openapi

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	openapi "github.com/getkin/kin-openapi/openapi3"
	kdexv1alpha1 "kdex.dev/crds/api/v1alpha1"
)

// The route types a PathInfo can have. Each path in the host catalog carries
// its type as the x-kdex-type extension, and Builder.TypesToInclude and
// Filter.Type select by it.
const (
	// BackendPathType is a route the host proxies to a backend Service
	// declared by a KDex resource (e.g. static app or theme content).
	BackendPathType PathType = "BACKEND"
	// FunctionPathType is a route served by a KDexFunction.
	FunctionPathType PathType = "FUNCTION"
	// PagePathType is a route rendered as a KDexPage.
	PagePathType PathType = "PAGE"
	// SystemPathType is a route the host itself serves (e.g. under /-/).
	SystemPathType PathType = "SYSTEM"
)

var wildcardRegex = regexp.MustCompile(`\.\.\.\}`)

// Builder renders KDex OpenAPI documents: the host catalog (BuildOpenAPI)
// and the one-off document of a single function (BuildOneOff). A zero
// Builder includes no path types; NewOneOffBuilder returns the configuration
// client-side codegen uses.
type Builder struct {
	// Contact is the document's info.contact, if any.
	Contact *openapi.Contact
	// License is the document's info.license, if any.
	License *openapi.License
	// Security is the document-level security of a catalog built without
	// SecuritySchemes. When SecuritySchemes is non-empty the builder sets the
	// document-level security itself.
	Security *openapi.SecurityRequirements
	// SecuritySchemes is the host's scheme registry (see SecuritySchemes()).
	// The catalog carries every scheme; the one-off document only those its
	// operations name. Nil or empty: the host has auth disabled.
	SecuritySchemes *openapi.SecuritySchemes
	// TypesToInclude lists the path types rendered; paths of other types are
	// skipped. It mirrors KDexHost spec.openapi.typesToInclude.
	TypesToInclude []PathType
}

// BuildOneOff renders the one-off document of a single KDexFunction: its
// spec.api plus the security schemes its operations name, the standard
// responses and serverUrl as the only server. It is the generator input of
// FUNCTION_CONTRACT.md §2.1, and its output is deterministic for a given
// Builder, serverUrl and function.
//
// It refuses (nil document, non-nil error) a spec.api the document cannot
// represent faithfully, reporting every problem:
//   - two spec.api.paths keys that normalise to the same OpenAPI path ("/x" and
//     "/x/", "/x/{$}" and "/x", "/x/{p...}" and "/x/{p}"), naming both keys,
//     sorted;
//   - an operation, path parameter or schema whose raw JSON is empty, fails to
//     decode or decodes to nothing (e.g. `null`, or `{}` for an operation),
//     naming the path and method, the parameter index, or the schema name.
func (b *Builder) BuildOneOff(serverUrl string, fn *kdexv1alpha1.KDexFunction) (*openapi.T, error) {
	if err := validateOneOffAPI(&fn.Spec.API); err != nil {
		return nil, err
	}

	api := FromKDexAPI(&fn.Spec.API)
	info := PathInfo{
		API:  *api,
		Type: FunctionPathType,
	}
	paths := map[string]PathInfo{
		fn.Spec.API.BasePath: info,
	}

	return b.buildOpenAPI(serverUrl, fn.Name, paths, Filter{}, true), nil
}

// BuildOpenAPI renders the host catalog served at /-/openapi: every path in
// paths whose type is in b.TypesToInclude and that matches filter, with every
// host security scheme and a document-level security list.
//
// Unlike BuildOneOff it never fails, so one bad function cannot take down the
// host catalog, and its output is deterministic. Base paths, their path keys
// and the security schemes are visited in sorted order. When two source keys
// normalise to the same OpenAPI path, the first visited (the lexically
// smaller base path, then the lexically smaller key) wins and the other's
// operations are dropped. A schema name already taken by an earlier base
// path is renamed "<name>:conflict:<8 hex digits of sha256(base path)>".
func (b *Builder) BuildOpenAPI(
	serverUrl string,
	name string,
	paths map[string]PathInfo,
	filter Filter,
) *openapi.T {
	return b.buildOpenAPI(serverUrl, name, paths, filter, false)
}

// nolint:gocyclo
func (b *Builder) buildOpenAPI(
	serverUrl string,
	name string,
	paths map[string]PathInfo,
	filter Filter,
	isOneOff bool,
) *openapi.T {
	doc := &openapi.T{
		Components: &openapi.Components{
			Schemas: openapi.Schemas{},
		},
		Info: &openapi.Info{
			Contact:     b.Contact,
			Description: "Auto-generated OpenAPI specification for KDex Host",
			License:     b.License,
			Title:       fmt.Sprintf("KDex Host - %s", name),
			Version:     "1.0.0",
		},
		OpenAPI: "3.0.0",
		Paths:   &openapi.Paths{},
		Servers: openapi.Servers{
			&openapi.Server{
				URL: serverUrl,
			},
		},
	}

	tags := openapi.Tags{}

	securitySchemesUsed := map[string][]string{}

	basePaths := slices.Collect(maps.Keys(paths))

	slices.Sort(basePaths)

	for _, basePath := range basePaths {
		pathInfo := paths[basePath]

		if !slices.Contains(b.TypesToInclude, pathInfo.Type) {
			continue
		}

		// Sorted, so doc.Tags (built in encounter order) is the same on every
		// build: the one-off document is generator input and is hashed.
		for _, curPatternPath := range slices.Sorted(maps.Keys(pathInfo.API.Paths)) {
			curItem := pathInfo.API.Paths[curPatternPath]
			openapiPath := toOpenAPIPath(curPatternPath)
			if openapiPath == "" {
				continue
			}

			// Two source keys can normalise to one OpenAPI path ("/x" and
			// "/x/"). Keys are visited sorted, so the first one set -- the
			// lexically smaller -- wins and the other's operations are
			// dropped. BuildOneOff refuses such a function before it gets
			// here; the catalog keeps the host's other routes instead.
			if doc.Paths.Value(openapiPath) != nil {
				continue
			}

			if !matchFilter(openapiPath, pathInfo, filter) {
				continue
			}

			parameters := openapi.Parameters{}

			for _, p := range curItem.Parameters {
				parameters = append(parameters, &openapi.ParameterRef{
					Value: &p,
				})
			}

			pathItem := &openapi.PathItem{
				Description: curItem.Description,
				Extensions: map[string]any{
					"x-kdex-type": pathInfo.Type,
				},
				Parameters: parameters,
				Summary:    curItem.Summary,
			}

			metaTags := slices.Concat(pathInfo.Metadata.Tags)
			if pathInfo.AutoGenerated {
				metaTags = append(metaTags, kdexv1alpha1.Tag{
					Name: "auto-generated",
				})
			}

			pathItem.Extensions["x-kdex-metadata"] = pathInfo.Metadata

			// Fill path item operations
			collectAndSetOpMetadata := func(op *openapi.Operation) {
				if op == nil {
					return
				}
				if op.Summary == "" {
					op.Summary = curItem.Summary
				}
				if op.Description == "" {
					op.Description = curItem.Description
				}
				for _, tag := range metaTags {
					if !slices.Contains(op.Tags, tag.Name) {
						op.Tags = append(op.Tags, tag.Name)
					}
				}
				for _, t := range op.Tags {
					if tags.Get(t) == nil {
						tags = append(tags, &openapi.Tag{
							Name: t,
						})
					}
				}
				if op.Security != nil {
					for _, scheme := range *op.Security {
						for schemeName, scopes := range scheme {
							// Register the scheme even when the requirement has
							// no scopes ({bearer: []}): the requirement still
							// names it, so the document must define it.
							if _, ok := securitySchemesUsed[schemeName]; !ok {
								securitySchemesUsed[schemeName] = []string{}
							}
							for _, scope := range scopes {
								if !slices.Contains(securitySchemesUsed[schemeName], scope) {
									securitySchemesUsed[schemeName] = append(securitySchemesUsed[schemeName], scope)
								}
							}
						}
					}
				}
			}

			if curItem.Get != nil {
				collectAndSetOpMetadata(curItem.Get)
				pathItem.Get = curItem.Get
			}
			if curItem.Put != nil {
				collectAndSetOpMetadata(curItem.Put)
				pathItem.Put = curItem.Put
			}
			if curItem.Post != nil {
				collectAndSetOpMetadata(curItem.Post)
				pathItem.Post = curItem.Post
			}
			if curItem.Delete != nil {
				collectAndSetOpMetadata(curItem.Delete)
				pathItem.Delete = curItem.Delete
			}
			if curItem.Options != nil {
				collectAndSetOpMetadata(curItem.Options)
				pathItem.Options = curItem.Options
			}
			if curItem.Head != nil {
				collectAndSetOpMetadata(curItem.Head)
				pathItem.Head = curItem.Head
			}
			if curItem.Patch != nil {
				collectAndSetOpMetadata(curItem.Patch)
				pathItem.Patch = curItem.Patch
			}
			if curItem.Trace != nil {
				collectAndSetOpMetadata(curItem.Trace)
				pathItem.Trace = curItem.Trace
			}
			if curItem.Connect != nil {
				collectAndSetOpMetadata(curItem.Connect)
				pathItem.Connect = curItem.Connect
			}

			doc.Paths.Set(openapiPath, pathItem)
		}

		for _, key := range slices.Sorted(maps.Keys(pathInfo.API.Schemas)) {
			schema := pathInfo.API.Schemas[key]
			if _, found := doc.Components.Schemas[key]; found {
				key = conflictKey(key, basePath)
			}

			doc.Components.Schemas[key] = schema
		}

		for _, tag := range pathInfo.Metadata.Tags {
			if t := tags.Get(tag.Name); t == nil {
				newTag := &openapi.Tag{
					Name: tag.Name,
				}
				if tag.URL != "" {
					newTag.ExternalDocs = &openapi.ExternalDocs{
						URL: tag.URL,
					}
					if tag.Description != "" {
						newTag.ExternalDocs.Description = tag.Description
					}
				} else if tag.Description != "" {
					newTag.Description = tag.Description
				}
				tags = append(tags, newTag)
			}
		}
	}

	doc.Tags = tags
	if b.Security != nil {
		doc.Security = *b.Security
	}

	if doc.Components.Responses == nil {
		doc.Components.Responses = openapi.ResponseBodies{
			"BadRequest": &openapi.ResponseRef{
				Value: &openapi.Response{
					Description: new("Bad Request"),
				},
			},
			"Forbidden": &openapi.ResponseRef{
				Value: &openapi.Response{
					Description: new("Forbidden"),
				},
			},
			"Found": &openapi.ResponseRef{
				Value: &openapi.Response{
					Description: new("Found"),
				},
			},
			"InternalServerError": &openapi.ResponseRef{
				Value: &openapi.Response{
					Description: new("Internal Server Error"),
				},
			},
			"NotFound": &openapi.ResponseRef{
				Value: &openapi.Response{
					Description: new("Not Found"),
				},
			},
			"SeeOther": &openapi.ResponseRef{
				Value: &openapi.Response{
					Description: new("See Other"),
				},
			},
		}
	}

	if b.SecuritySchemes != nil && len(*b.SecuritySchemes) > 0 {
		securitySchemes := openapi.SecuritySchemes{}
		security := openapi.SecurityRequirements{}

		// Sorted, so doc.Security (a list) is the same on every build: the
		// catalog bytes feed host-manager's ETag.
		for _, name := range slices.Sorted(maps.Keys(*b.SecuritySchemes)) {
			scheme := (*b.SecuritySchemes)[name]
			if scheme.Ref != "" {
				continue
			}

			if isOneOff {
				if _, ok := securitySchemesUsed[name]; ok {
					securitySchemes[name] = scheme
				}
			} else {
				securitySchemes[name] = scheme
				security = append(security, openapi.SecurityRequirement{
					name: {},
				})
			}
		}

		if !isOneOff {
			security = append(security, openapi.SecurityRequirement{})
		}

		doc.Components.SecuritySchemes = securitySchemes
		doc.Security = security

		if len(doc.Components.SecuritySchemes) > 0 {
			doc.Components.Responses["Unauthorized"] = &openapi.ResponseRef{
				Value: &openapi.Response{
					Description: new("Unauthorized"),
				},
			}
		}
	}

	return doc
}

// Filter narrows the catalog BuildOpenAPI renders. Each non-empty field is a
// constraint a path must meet; an empty Filter keeps every path.
type Filter struct {
	// Paths keeps only these OpenAPI paths (after normalisation).
	Paths []string
	// Tags keeps only paths whose PathInfo.Metadata carries every one of
	// these tag names.
	Tags []string
	// Type keeps only paths of these types.
	Type []PathType
}

// FromKDexAPI decodes a CR's spec.api into the builder's model. Operations,
// parameters and schemas are decoded from their raw JSON through the
// kdexv1alpha1 getters, which discard decode errors; BuildOneOff validates
// the raw JSON first, BuildOpenAPI callers get whatever decoded.
func FromKDexAPI(k *kdexv1alpha1.API) *OpenAPI {
	openAPI := &OpenAPI{
		BasePath: k.BasePath,
		Paths:    map[string]PathItem{},
		Schemas:  k.GetSchemas(),
	}

	for curPath, curItem := range k.Paths {
		openAPI.Paths[curPath] = PathItem{
			Connect:     curItem.GetConnect(),
			Delete:      curItem.GetDelete(),
			Description: curItem.Description,
			Get:         curItem.GetGet(),
			Head:        curItem.GetHead(),
			Options:     curItem.GetOptions(),
			Parameters:  curItem.GetParameters(),
			Patch:       curItem.GetPatch(),
			Post:        curItem.GetPost(),
			Put:         curItem.GetPut(),
			Summary:     curItem.Summary,
			Trace:       curItem.GetTrace(),
		}
	}

	return openAPI
}

// OpenAPI is the decoded form of a CR's spec.api: the paths under one base
// path and the component schemas they reference.
type OpenAPI struct {
	// BasePath is spec.api.basePath.
	BasePath string
	// Paths maps each spec.api.paths key (a Go ServeMux pattern) to its
	// decoded path item.
	Paths map[string]PathItem
	// Schemas are the component schemas, by name.
	Schemas map[string]*openapi.SchemaRef
}

// ToKDexAPI encodes o back into a CR's spec.api, the inverse of FromKDexAPI
// for well-formed input.
func (o *OpenAPI) ToKDexAPI() *kdexv1alpha1.API {
	k := &kdexv1alpha1.API{
		BasePath: o.BasePath,
		Paths:    map[string]kdexv1alpha1.PathItem{},
	}

	for curPath, curItem := range o.Paths {
		item := kdexv1alpha1.PathItem{
			Description: curItem.Description,
			Summary:     curItem.Summary,
		}

		item.SetConnect(curItem.Connect)
		item.SetDelete(curItem.Delete)
		item.SetGet(curItem.Get)
		item.SetHead(curItem.Head)
		item.SetOptions(curItem.Options)
		item.SetParameters(curItem.Parameters)
		item.SetPatch(curItem.Patch)
		item.SetPost(curItem.Post)
		item.SetPut(curItem.Put)
		item.SetTrace(curItem.Trace)

		k.Paths[curPath] = item
	}

	k.SetSchemas(o.Schemas)

	return k
}

// PathInfo is one base path's contribution to a document: its decoded API and
// how the builder labels it.
type PathInfo struct {
	// API holds the paths and schemas under the base path.
	API OpenAPI
	// AutoGenerated adds the "auto-generated" tag to every operation.
	AutoGenerated bool
	// Metadata is emitted as each path's x-kdex-metadata extension; its tags
	// are added to every operation and to the document's tags.
	Metadata kdexv1alpha1.Metadata
	// Type is the route type, emitted as x-kdex-type.
	Type PathType
}

// PathItem is the decoded form of one spec.api.paths entry: the operation of
// each HTTP method, plus the parameters, summary and description shared by
// them. A nil operation means the method is not declared.
type PathItem struct {
	Connect     *openapi.Operation
	Delete      *openapi.Operation
	Description string
	Get         *openapi.Operation
	Head        *openapi.Operation
	Options     *openapi.Operation
	Parameters  []openapi.Parameter
	Patch       *openapi.Operation
	Post        *openapi.Operation
	Put         *openapi.Operation
	Summary     string
	Trace       *openapi.Operation
}

// SetOperation sets the operation for an upper-case HTTP method ("GET",
// "POST", ...). An unknown method is ignored.
func (o *PathItem) SetOperation(method string, op *openapi.Operation) {
	switch method {
	case "CONNECT":
		o.Connect = op
	case "DELETE":
		o.Delete = op
	case "GET":
		o.Get = op
	case "HEAD":
		o.Head = op
	case "OPTIONS":
		o.Options = op
	case "PATCH":
		o.Patch = op
	case "POST":
		o.Post = op
	case "PUT":
		o.Put = op
	case "TRACE":
		o.Trace = op
	}
}

// PathType is the kind of route a PathInfo describes (BackendPathType,
// FunctionPathType, PagePathType or SystemPathType).
type PathType string

func matchFilter(routePath string, info PathInfo, filter Filter) bool {
	if len(filter.Paths) > 0 && !slices.Contains(filter.Paths, routePath) {
		return false
	}

	tagNames := make([]string, 0, len(info.Metadata.Tags))
	for _, t := range info.Metadata.Tags {
		tagNames = append(tagNames, t.Name)
	}

	if len(filter.Tags) > 0 {
		for _, tag := range filter.Tags {
			if !slices.Contains(tagNames, tag) {
				return false
			}
		}
	}

	if len(filter.Type) > 0 && !slices.Contains(filter.Type, info.Type) {
		return false
	}

	return true
}

// conflictKey names a schema whose name an earlier base path already took. The
// suffix is a hash of the base path that defined it, so the key is the same on
// every build and does not shift when other base paths come and go.
func conflictKey(key, basePath string) string {
	sum := sha256.Sum256([]byte(basePath))
	return key + ":conflict:" + hex.EncodeToString(sum[:])[:8]
}

func toOpenAPIPath(routePath string) string {
	routePath = strings.ReplaceAll(wildcardRegex.ReplaceAllString(routePath, "}"), "{$}", "")
	if routePath == "/" {
		return routePath
	}
	return strings.TrimSuffix(routePath, "/")
}
