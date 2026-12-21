/*
Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/yaml"
)

// tokenExchangeSchema is the subset of spec.tokenExchange's generated schema
// the apiserver enforces on spec.tokenExchange.from.
type tokenExchangeSchema struct {
	Type          string   `json:"type"`
	Required      []string `json:"required"`
	MinProperties *int     `json:"minProperties"`
	Description   string   `json:"description"`
	Properties    struct {
		From struct {
			Type        string `json:"type"`
			Description string `json:"description"`
			MaxItems    int    `json:"maxItems"`
			MinItems    *int   `json:"minItems"`
			ListType    string `json:"x-kubernetes-list-type"`
			Items       struct {
				Type      string `json:"type"`
				MaxLength int    `json:"maxLength"`
				Pattern   string `json:"pattern"`
			} `json:"items"`
		} `json:"from"`
	} `json:"properties"`
}

func loadTokenExchangeSchema(t *testing.T) tokenExchangeSchema {
	t.Helper()
	props := crdSpecSchema(t, "kdex.dev_kdexfunctions.yaml")["properties"].(map[string]any)
	raw, ok := props["tokenExchange"].(map[string]any)
	require.True(t, ok, "KDexFunction spec must expose tokenExchange")
	var s tokenExchangeSchema
	decodeSchema(t, raw, &s)
	return s
}

// admitFrom applies the generated schema's constraints on
// spec.tokenExchange.from the way the apiserver does: maxItems, set
// uniqueness (x-kubernetes-list-type: set), and each item's maxLength and
// pattern. kdex-crds has no envtest, so the constraints are read from the
// generated CRD (catching a marker that silently fails to take) and applied
// here; it returns the first refusal, or nil.
func admitFrom(t *testing.T, s tokenExchangeSchema, from []string) error {
	t.Helper()
	f := s.Properties.From
	if f.MaxItems > 0 && len(from) > f.MaxItems {
		return fmt.Errorf("too many items: %d > %d", len(from), f.MaxItems)
	}
	re, err := regexp.Compile(f.Items.Pattern)
	require.NoError(t, err)
	seen := map[string]bool{}
	for _, v := range from {
		if f.ListType == "set" && seen[v] {
			return fmt.Errorf("duplicate value %q", v)
		}
		seen[v] = true
		if f.Items.MaxLength > 0 && len(v) > f.Items.MaxLength {
			return fmt.Errorf("%q longer than %d", v, f.Items.MaxLength)
		}
		if !re.MatchString(v) {
			return fmt.Errorf("%q does not match %s", v, f.Items.Pattern)
		}
	}
	return nil
}

func TestKDexFunctionTokenExchangeSchema(t *testing.T) {
	s := loadTokenExchangeSchema(t)

	assert.Equal(t, "object", s.Type)
	assert.Empty(t, s.Required, "tokenExchange: {} must be accepted (set, empty: no exchange in)")
	assert.Nil(t, s.MinProperties, "tokenExchange: {} must be accepted")

	f := s.Properties.From
	assert.Equal(t, "array", f.Type)
	assert.Equal(t, 64, f.MaxItems)
	assert.Nil(t, f.MinItems, "from: [] must be accepted (no exchange in)")
	assert.Equal(t, "set", f.ListType)
	assert.Equal(t, "string", f.Items.Type)
	assert.Equal(t, 253, f.Items.MaxLength)
	// A KDexFunction name is a DNS-1123 subdomain: the same pattern as the
	// generated KDexHost companion chart (Helm release) name, so the two
	// markers cannot drift apart.
	assert.Equal(t, companionChartNameSchema(t)["pattern"], f.Items.Pattern)

	// The descriptions are user-facing (kubectl explain, CRD_REFERENCE.md):
	// together they must state each part of the contract.
	d := strings.Join(strings.Fields(s.Description), " ")
	for _, want := range []string{"Unset", "any function", "only the functions listed", "no function may", "client_credentials"} {
		assert.Containsf(t, d, want, "tokenExchange description must cover %q", want)
	}
	// A null tokenExchange is unset (any), so the description must say so and
	// name the explicit form that admits none.
	for _, want := range []string{"`tokenExchange: {}`", "null"} {
		assert.Containsf(t, d, want, "tokenExchange description must say %q", want)
	}
	fd := strings.Join(strings.Fields(f.Description), " ")
	for _, want := range []string{"same namespace", "audience", "backend Service", "also admits"} {
		assert.Containsf(t, fd, want, "tokenExchange.from description must cover %q", want)
	}
}

func TestKDexFunctionTokenExchangeFrom_Admission(t *testing.T) {
	s := loadTokenExchangeSchema(t)

	many := make([]string, 65)
	for i := range many {
		many[i] = fmt.Sprintf("fn-%d", i)
	}

	accepted := map[string][]string{
		"empty list":        {},
		"one name":          {"vector-store-names"},
		"several names":     {"provenance", "knowdb-files", "a.b-c.d"},
		"64 items":          many[:64],
		"253-char name":     {strings.Repeat("a", 63) + "." + strings.Repeat("b", 63) + "." + strings.Repeat("c", 63) + "." + strings.Repeat("d", 61)},
		"single char":       {"a"},
		"digits and dashes": {"0-9", "a1"},
	}
	for name, from := range accepted {
		assert.NoErrorf(t, admitFrom(t, s, from), "%s must be accepted", name)
	}

	refused := map[string][]string{
		"uppercase":           {"Provenance"},
		"underscore":          {"knowdb_files"},
		"leading dash":        {"-fn"},
		"trailing dash":       {"fn-"},
		"empty name":          {""},
		"slash (a basePath)":  {"/api/v1/files"},
		"whitespace":          {"fn a"},
		"namespace-qualified": {"ns/fn"},
		"254-char name":       {strings.Repeat("a", 63) + "." + strings.Repeat("b", 63) + "." + strings.Repeat("c", 63) + "." + strings.Repeat("d", 62)},
		"65 items":            many,
		"duplicates":          {"provenance", "knowdb-files", "provenance"},
	}
	for name, from := range refused {
		assert.Errorf(t, admitFrom(t, s, from), "%s must be refused", name)
	}
}

// TestKDexFunctionTokenExchange_RoundTrip pins the fail-closed shape: an
// explicitly empty allowlist ("no function may exchange in") must survive a
// serialization round-trip as set-and-empty, never collapse to unset ("any
// function may exchange in"). The parent is a pointer so `tokenExchange: {}`
// is distinguishable from absence even though `from` is omitempty.
func TestKDexFunctionTokenExchange_RoundTrip(t *testing.T) {
	roundTrip := func(t *testing.T, doc string) *KDexFunctionSpec {
		t.Helper()
		var first KDexFunctionSpec
		require.NoError(t, yaml.Unmarshal([]byte(doc), &first))
		raw, err := json.Marshal(&first)
		require.NoError(t, err)
		var second KDexFunctionSpec
		require.NoError(t, json.Unmarshal(raw, &second))
		return &second
	}

	for name, doc := range map[string]string{
		"from: []": "tokenExchange:\n  from: []\n",
		"{}":       "tokenExchange: {}\n",
	} {
		t.Run(name, func(t *testing.T) {
			got := roundTrip(t, doc)
			require.NotNil(t, got.TokenExchange, "an explicit empty allowlist must stay set (none), not become unset (any)")
			assert.Empty(t, got.TokenExchange.From)
		})
	}

	t.Run("absent", func(t *testing.T) {
		got := roundTrip(t, "serviceAccountName: x\n")
		assert.Nil(t, got.TokenExchange, "unset must stay unset (any function may exchange in)")
	})

	t.Run("listed", func(t *testing.T) {
		got := roundTrip(t, "tokenExchange:\n  from: [provenance, vector-store-names]\n")
		require.NotNil(t, got.TokenExchange)
		assert.Equal(t, []string{"provenance", "vector-store-names"}, got.TokenExchange.From)
	})

	t.Run("deep copy", func(t *testing.T) {
		in := &KDexFunctionSpec{TokenExchange: &KDexFunctionTokenExchange{From: []string{"a"}}}
		out := in.DeepCopy()
		out.TokenExchange.From[0] = "b"
		assert.Equal(t, "a", in.TokenExchange.From[0], "DeepCopy must not share the allowlist")
	})
}
