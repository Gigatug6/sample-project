package tutorials

import (
	"testing"

	"tutorialsite/content"
)

// TestEmbeddedContent makes sure the real tutorials shipped in the binary are
// valid: front matter, variable definitions and {{placeholders}} all parse.
func TestEmbeddedContent(t *testing.T) {
	items, err := Load(content.FS, "tutorials")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) == 0 {
		t.Fatal("no tutorials embedded")
	}
	for _, it := range items {
		if len(it.Steps) == 0 {
			t.Errorf("%s has no steps", it.Slug)
		}
	}
}
