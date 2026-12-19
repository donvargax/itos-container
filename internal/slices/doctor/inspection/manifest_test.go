package inspection_test

import (
	"testing"

	manifest "github.com/donvargax/itos-container/internal/engine/manifest/port"
	manifesttest "github.com/donvargax/itos-container/internal/engine/manifest/port/porttest"
	"github.com/donvargax/itos-container/internal/slices/doctor/inspection"
)

func TestManifestsAdmitAFeaturesObject(t *testing.T) {
	value := manifest.Value{Kind: manifest.Object, Fields: map[string]manifest.Value{
		"image":    {Kind: manifest.String, Text: "requested"},
		"features": {Kind: manifest.Object, Fields: map[string]manifest.Value{}},
	}}
	result := inspection.Manifests{
		Files:  &manifesttest.Files{Data: map[string][]byte{"selected.json": []byte("raw")}},
		Parser: &manifesttest.Parser{Value: value}, References: &manifesttest.References{Images: map[string]bool{"requested": true}},
	}.Inspect("selected.json")
	if len(result.Issues) != 0 || result.Effective == nil {
		t.Errorf("features refused: %#v", result.Issues)
	}
}
