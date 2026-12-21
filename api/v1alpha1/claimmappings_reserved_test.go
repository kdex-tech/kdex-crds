package v1alpha1

import (
	"regexp"
	"strings"
	"testing"

	"github.com/google/cel-go/cel"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// describedReservedClaims captures the reserved-claim list a claimMappings
// description spells out: "(sub, iss, ..., client_id, or any path beneath them".
var describedReservedClaims = regexp.MustCompile(`\((sub, [^()]*?),? or any path beneath them`)

var celStringList = regexp.MustCompile(`\[('[^']*'(?:,'[^']*')*)\]`)

// reservedRule returns the reserved-target rule on a claimMappings items
// schema, failing if there is no such rule.
func reservedRule(t *testing.T, items map[string]any) string {
	t.Helper()
	rules, _ := items["x-kubernetes-validations"].([]any)
	for _, r := range rules {
		rule := r.(map[string]any)
		if !strings.Contains(rule["message"].(string), "reserved token claim") {
			continue
		}
		return rule["rule"].(string)
	}
	t.Fatal("no reserved-target rule on claimMappings items")
	return ""
}

func claimMappingsItems(t *testing.T, props map[string]any) map[string]any {
	t.Helper()
	cm, ok := props["claimMappings"].(map[string]any)
	require.True(t, ok, "schema has claimMappings")
	return cm["items"].(map[string]any)
}

// claimMappingsParents returns, per CRD, the generated schema properties that
// hold a claimMappings field: KDexHost spec.auth, KDexFunction spec and
// KDexHostExtension spec.
func claimMappingsParents(t *testing.T) map[string]map[string]any {
	t.Helper()
	return map[string]map[string]any{
		"KDexHost spec.auth":     crdSpecSchema(t, "kdex.dev_kdexhosts.yaml")["properties"].(map[string]any)["auth"].(map[string]any)["properties"].(map[string]any),
		"KDexFunction spec":      crdSpecSchema(t, "kdex.dev_kdexfunctions.yaml")["properties"].(map[string]any),
		"KDexHostExtension spec": crdSpecSchema(t, "kdex.dev_kdexhostextensions.yaml")["properties"].(map[string]any),
	}
}

// reservedRuleAdmits compiles each CRD's generated reserved-target CEL rule
// and returns, per CRD, a func reporting whether the rule admits a
// claimMappings item with the given targetPropPath.
func reservedRuleAdmits(t *testing.T) map[string]func(target string) bool {
	t.Helper()
	env, err := cel.NewEnv(cel.Variable("self", cel.MapType(cel.StringType, cel.StringType)))
	require.NoError(t, err)

	admits := map[string]func(string) bool{}
	for name, props := range claimMappingsParents(t) {
		ast, iss := env.Compile(reservedRule(t, claimMappingsItems(t, props)))
		require.NoError(t, iss.Err(), name)
		prg, err := env.Program(ast)
		require.NoError(t, err, name)
		admits[name] = func(target string) bool {
			out, _, err := prg.Eval(map[string]any{"self": map[string]string{"targetPropPath": target}})
			require.NoError(t, err, name)
			return out.Value().(bool)
		}
	}
	return admits
}

// Every claimMappings field refuses the same reserved targets: the host's own,
// a KDexFunction's (whose rules shape that function's FAT) and an extension's.
// The rules are string literals in three markers, so each is pinned to one
// rule text, and that text's claim list to ReservedClaimTargets, the list
// host-manager builds its own reserved set from.
func TestClaimMappings_RefuseReservedTargets(t *testing.T) {
	rules := map[string]string{}
	for name, props := range claimMappingsParents(t) {
		rules[name] = reservedRule(t, claimMappingsItems(t, props))

		// The description kubectl explain shows lists the reserved claims by
		// hand; the list must be exactly the ones the rule refuses.
		description := strings.Join(strings.Fields(props["claimMappings"].(map[string]any)["description"].(string)), " ")
		listed := describedReservedClaims.FindStringSubmatch(description)
		require.NotNil(t, listed, "%s: the claimMappings description lists the reserved claims", name)
		assert.ElementsMatch(t, ReservedClaimTargets(), strings.Split(listed[1], ", "),
			"%s: the claimMappings description's reserved claims", name)
	}

	want := rules["KDexHost spec.auth"]
	for name, rule := range rules {
		assert.Equal(t, want, rule, "%s: the reserved-target rule differs from KDexHost's", name)
	}

	m := celStringList.FindStringSubmatch(want)
	require.NotNil(t, m, "the reserved-target rule names its claims as a CEL list")
	assert.ElementsMatch(t, ReservedClaimTargets(), strings.Split(strings.ReplaceAll(m[1], "'", ""), ","))
	assert.Contains(t, want, "self.targetPropPath == c || self.targetPropPath.startsWith(c + '.')",
		"the rule refuses a path beneath a reserved claim, not only the claim itself")
}

// Each CRD's compiled reserved-target rule refuses every reserved claim and
// any path beneath it, and admits a different claim sharing its prefix.
func TestClaimMappings_ReservedRuleRefusesEachClaim(t *testing.T) {
	for name, admits := range reservedRuleAdmits(t) {
		for _, c := range ReservedClaimTargets() {
			assert.False(t, admits(c), "%s: %s", name, c)
			assert.False(t, admits(c+".x"), "%s: %s.x", name, c)
			assert.True(t, admits(c+"_x"), "%s: %s_x is a different claim", name, c)
		}
		// client_ids shares client_id's prefix without the separator.
		assert.True(t, admits("client_ids"), "%s: client_ids is a different claim", name)
	}
}

// Claims reserved for host-manager's sake must stay on the list:
// kdx_attenuated and kdx_grants_withheld are host marker claims host-manager
// drops at mint (kdex-tech/host-manager#332), so a rule targeting either would
// be silently ignored (kdex-tech/kdex-crds#37); client_id is the RFC 9068
// client the mint issued a FAT to (kdex-tech/host-manager#295).
func TestClaimMappings_HostManagerClaimsAreReserved(t *testing.T) {
	for _, c := range []string{"kdx_attenuated", "kdx_grants_withheld", "client_id"} {
		assert.Contains(t, ReservedClaimTargets(), c)
	}
}

// companionChartNameSchema returns the generated schema of a KDexHost
// companion chart's name: the repo's DNS-1123 subdomain (Helm release name)
// pattern, which other name fields are pinned to.
func companionChartNameSchema(t *testing.T) map[string]any {
	t.Helper()
	helm := crdSpecSchema(t, "kdex.dev_kdexhosts.yaml")["properties"].(map[string]any)["helm"].(map[string]any)["properties"].(map[string]any)
	return helm["companionCharts"].(map[string]any)["items"].(map[string]any)["properties"].(map[string]any)["name"].(map[string]any)
}

// A companion's name is a Helm release name, and the operator's record of the
// companions it installed is a comma-separated list of them: a name that is not
// a DNS subdomain (a comma, say) would let one entry stand for two releases.
func TestCompanionChartName_IsAHelmReleaseName(t *testing.T) {
	name := companionChartNameSchema(t)

	assert.EqualValues(t, 53, name["maxLength"])
	pattern := regexp.MustCompile(name["pattern"].(string))
	for _, ok := range []string{"audit-sync", "valkey", "a.b-c.d1"} {
		assert.True(t, pattern.MatchString(ok), ok)
	}
	for _, bad := range []string{"audit,sync", "Audit-Sync", "-valkey", "valkey-", "a..b", "a b"} {
		assert.False(t, pattern.MatchString(bad), bad)
	}
}
