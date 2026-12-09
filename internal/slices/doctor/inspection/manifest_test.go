package inspection_test

import (
	"testing"

	manifest "github.com/donvargax/itos-container/internal/engine/manifest/port"
	manifesttest "github.com/donvargax/itos-container/internal/engine/manifest/port/porttest"
	"github.com/donvargax/itos-container/internal/slices/doctor/inspection"
)

func TestManifestsAdmitAFeaturesObjectOnlyWhenDoctorAsksForIt(t *testing.T) {
	value := manifest.Value{Kind: manifest.Object, Fields: map[string]manifest.Value{
		"image":    {Kind: manifest.String, Text: "requested"},
		"features": {Kind: manifest.Object, Fields: map[string]manifest.Value{}},
	}}
	for _, admitted := range []bool{false, true} {
		result := inspection.Manifests{
			Files:  &manifesttest.Files{Data: map[string][]byte{"selected.json": []byte("raw")}},
			Parser: &manifesttest.Parser{Value: value}, References: &manifesttest.References{Images: map[string]bool{"requested": true}},
			Features: admitted,
		}.Inspect("selected.json")
		if refused := len(result.Issues) == 1 && result.Issues[0].Kind == manifest.Unsupported; refused == admitted || (admitted && len(result.Issues) != 0) {
			t.Errorf("features admitted %v: %#v", admitted, result.Issues)
		}
	}
}
