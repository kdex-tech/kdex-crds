package openapi

import (
	"slices"

	openapi "github.com/getkin/kin-openapi/openapi3"
)

// OAuthAuthorizePath is the host's OAuth2 authorization endpoint advertised by
// the oauth2 security scheme. It must equal host-manager's
// auth.OAuthAuthorizePath, the path the host actually serves.
const OAuthAuthorizePath = "/-/oauth/authorize"

// TokenPath is the host's OAuth2 token endpoint, relative to the host issuer.
// Functions also POST RFC 8693 token exchanges to it (FUNCTION_CONTRACT.md §8).
const TokenPath = "/-/token"

// APITokenHeader is the name under which the host accepts a stateless API
// token both as a header (apiKeyHeader) and as a cookie (apiKeyCookie). The
// host strips it from every proxied request and bridges it to a FAT
// (FUNCTION_CONTRACT.md §5.2), so it must equal the name host-manager matches.
const APITokenHeader = "X-API-TOKEN"

// APITokenQuery is the query parameter under which the host accepts a
// stateless API token (apiKeyQuery). Like APITokenHeader, host-manager strips
// it from the forwarded query and must match this name.
const APITokenQuery = "api_token"

const schemeTypeAPIKey = "apiKey"

// AllPathTypes is every route type, in the order of KDexHost
// spec.openapi.typesToInclude's default.
var AllPathTypes = []PathType{BackendPathType, FunctionPathType, PagePathType, SystemPathType}

// NewOneOffBuilder returns the Builder of a host with auth enabled and the
// default spec.openapi.typesToInclude -- the configuration client-side codegen
// assumes when it renders a KDexFunction's one-off document without a running
// host (fngogen local / build-spec).
func NewOneOffBuilder() *Builder {
	return &Builder{
		SecuritySchemes: SecuritySchemes(),
		TypesToInclude:  slices.Clone(AllPathTypes),
	}
}

func oauthFlowScopes() map[string]string {
	return map[string]string{
		"openid":  "standard oidc scope",
		"profile": "user profile info",
	}
}

// SecuritySchemes is the registry of security schemes an auth-enabled host
// defines. A KDexFunction's spec.api refers to them by name; the one-off
// document carries the ones its operations use. A host with auth disabled
// defines none. It is the host's registry, not the set a function may use:
// oidc is defined for the catalog, but a function naming it is refused at
// admission and generation (FUNCTION_CONTRACT.md §6.2).
func SecuritySchemes() *openapi.SecuritySchemes {
	req := &openapi.SecuritySchemes{}

	(*req)["apiKeyCookie"] = &openapi.SecuritySchemeRef{
		Value: &openapi.SecurityScheme{
			Description: "Stateless API Token in '" + APITokenHeader + "' cookie",
			Type:        schemeTypeAPIKey,
			In:          "cookie",
			Name:        APITokenHeader,
		},
	}

	(*req)["apiKeyHeader"] = &openapi.SecuritySchemeRef{
		Value: &openapi.SecurityScheme{
			Description: "Stateless API Token in '" + APITokenHeader + "' header",
			Type:        schemeTypeAPIKey,
			In:          "header",
			Name:        APITokenHeader,
		},
	}

	(*req)["apiKeyQuery"] = &openapi.SecuritySchemeRef{
		Value: &openapi.SecurityScheme{
			Description: "Stateless API Token in '" + APITokenQuery + "' query parameter",
			Type:        schemeTypeAPIKey,
			In:          "query",
			Name:        APITokenQuery,
		},
	}

	(*req)["bearer"] = &openapi.SecuritySchemeRef{
		Value: &openapi.SecurityScheme{
			Description: "Bearer token on the Authorization header - the default scheme. Admits every host-issued credential: a host JWT or a PASETO API token (PAT)",
			Type:        "http",
			Scheme:      "bearer",
			// A hint only (OpenAPI 3: free-form): the credential is either
			// token type, so a client must not insist on a JWT.
			BearerFormat: "JWT or PASETO",
		},
	}

	(*req)["oauth2"] = &openapi.SecuritySchemeRef{
		Value: &openapi.SecurityScheme{
			Description: "OAuth2 authentication using Password, Authorization Code, or Client Credentials Flow",
			Flows: &openapi.OAuthFlows{
				AuthorizationCode: &openapi.OAuthFlow{
					AuthorizationURL: OAuthAuthorizePath,
					Scopes:           oauthFlowScopes(),
					TokenURL:         TokenPath,
				},
				ClientCredentials: &openapi.OAuthFlow{
					Scopes:   oauthFlowScopes(),
					TokenURL: TokenPath,
				},
				Password: &openapi.OAuthFlow{
					Scopes:   oauthFlowScopes(),
					TokenURL: TokenPath,
				},
			},
			Type: "oauth2",
		},
	}

	(*req)["oidc"] = &openapi.SecuritySchemeRef{
		Value: &openapi.SecurityScheme{
			Description:      "OpenID Connect discovery",
			OpenIdConnectUrl: "/.well-known/openid-configuration",
			Type:             "openIdConnect",
		},
	}

	return req
}
