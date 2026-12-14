package evaluation_plans

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/privateerproj/privateer-sdk/pluginkit"
)

const catalogFile = "../data/catalogs/catalog_CCC_SecMgmt_Controls_v2026_11.yaml"

// TestSuiteCoversCatalog checks that the suite registers steps for exactly the
// assessment requirements and imported controls the catalog defines. A missing
// entry means a requirement silently goes unevaluated; an extra one means a
// step is keyed to an id the catalog no longer has.
func TestSuiteCoversCatalog(t *testing.T) {
	raw, err := os.ReadFile(filepath.FromSlash(catalogFile))
	if err != nil {
		t.Fatalf("reading catalog: %v", err)
	}
	catalog, err := pluginkit.ParseCatalog(raw)
	if err != nil {
		t.Fatalf("parsing catalog: %v", err)
	}

	want := map[string]bool{}
	for _, control := range catalog.Controls {
		for _, ar := range control.AssessmentRequirements {
			want[ar.Id] = true
		}
	}
	for _, imp := range catalog.Imports {
		for _, entry := range imp.Entries {
			want[entry.ReferenceId] = true
		}
	}
	if len(want) == 0 {
		t.Fatal("catalog yielded no ids; the parse or the file layout changed")
	}

	for _, id := range sortedKeys(want) {
		if _, ok := Suite_CCC_SecMgmt_Controls[id]; !ok {
			t.Errorf("catalog id %s has no entry in Suite_CCC_SecMgmt_Controls", id)
		}
	}
	for _, id := range sortedKeys(Suite_CCC_SecMgmt_Controls) {
		if !want[id] {
			t.Errorf("suite entry %s is not in the catalog", id)
		}
	}
}

func TestSuiteEntriesHaveSteps(t *testing.T) {
	for _, id := range sortedKeys(Suite_CCC_SecMgmt_Controls) {
		if len(Suite_CCC_SecMgmt_Controls[id]) == 0 {
			t.Errorf("suite entry %s has no steps", id)
		}
	}
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
