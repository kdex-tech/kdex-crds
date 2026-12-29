package openapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"

	openapi "github.com/getkin/kin-openapi/openapi3"
	"k8s.io/apimachinery/pkg/runtime"
	kdexv1alpha1 "kdex.dev/crds/api/v1alpha1"
)

// validateOneOffAPI reports what the one-off document cannot represent
// faithfully. The kdexv1alpha1 getters that FromKDexAPI reads through discard
// decode errors, so without this a malformed operation or schema would reach
// generator input silently emptied, and two path keys that normalise to one
// OpenAPI path would silently lose one key's operations. Every problem is
// reported, in a stable order: path collisions, then paths (sorted) and their
// operations, then schemas (sorted).
func validateOneOffAPI(api *kdexv1alpha1.API) error {
	var errs []error

	keys := slices.Sorted(maps.Keys(api.Paths))

	firstKey := map[string]string{}
	for _, key := range keys {
		openapiPath := toOpenAPIPath(key)
		if openapiPath == "" {
			continue
		}
		if prev, ok := firstKey[openapiPath]; ok {
			errs = append(errs, fmt.Errorf(
				"spec.api.paths keys %q and %q both normalise to the OpenAPI path %q", prev, key, openapiPath))
			continue
		}
		firstKey[openapiPath] = key
	}

	for _, key := range keys {
		item := api.Paths[key]
		for _, m := range []struct {
			name string
			raw  *runtime.RawExtension
		}{
			{"get", item.Get},
			{"put", item.Put},
			{"post", item.Post},
			{"delete", item.Delete},
			{"options", item.Options},
			{"head", item.Head},
			{"patch", item.Patch},
			{"trace", item.Trace},
			{"connect", item.Connect},
		} {
			if m.raw == nil {
				continue
			}
			if err := checkRaw[openapi.Operation](m.raw.Raw, "operation"); err != nil {
				errs = append(errs, fmt.Errorf("spec.api.paths[%q].%s: %w", key, m.name, err))
			}
		}
		for i, raw := range item.Parameters {
			if err := checkRaw[openapi.Parameter](raw.Raw, "parameter"); err != nil {
				errs = append(errs, fmt.Errorf("spec.api.paths[%q].parameters[%d]: %w", key, i, err))
			}
		}
	}

	for _, name := range slices.Sorted(maps.Keys(api.Schemas)) {
		if err := checkRaw[openapi.SchemaRef](api.Schemas[name].Raw, "schema"); err != nil {
			errs = append(errs, fmt.Errorf("spec.api.schemas[%q]: %w", name, err))
		}
	}

	return errors.Join(errs...)
}

// checkRaw decodes raw as the kdexv1alpha1 getters do and reports what they
// would discard: a decode error, or JSON that is empty or decodes to the zero
// value (e.g. `null`, or `{}` for an operation). Callers pass only values that
// are present (a non-nil operation, a listed parameter, a named schema), so
// an empty raw is not "absent": the getters would render it as a zero value.
func checkRaw[T any, PT interface {
	*T
	json.Unmarshaler
}](raw []byte, what string) error {
	if len(raw) == 0 {
		return fmt.Errorf("empty %s: no raw JSON", what)
	}
	var v T
	if err := PT(&v).UnmarshalJSON(raw); err != nil {
		return fmt.Errorf("malformed %s: %w", what, err)
	}
	if reflect.ValueOf(v).IsZero() {
		return fmt.Errorf("empty %s: the JSON decodes to nothing", what)
	}
	return nil
}
