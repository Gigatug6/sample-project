package tutorials

import (
	"testing"
	"testing/fstest"
)

func TestLoad(t *testing.T) {
	fsys := fstest.MapFS{
		"tutorials/demo/tutorial.yml": {Data: []byte("title: Demo\nsummary: A demo\ncategory: Test\nposition: 2\n")},
		"tutorials/demo/02-second.md": {Data: []byte("---\ntitle: Second\n---\n\nBody two\n")},
		"tutorials/demo/01-first.md":  {Data: []byte("---\ntitle: First\n---\n\n# Hello\n")},
	}
	got, err := Load(fsys, "tutorials")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Slug != "demo" || got[0].Title != "Demo" || got[0].Position != 2 {
		t.Fatalf("unexpected tutorial: %+v", got)
	}
	steps := got[0].Steps
	if len(steps) != 2 || steps[0].Title != "First" || steps[0].Position != 1 || steps[1].Title != "Second" {
		t.Fatalf("steps not ordered by file name: %+v", steps)
	}
	if steps[0].BodyMD != "# Hello" {
		t.Fatalf("unexpected body: %q", steps[0].BodyMD)
	}
}

func TestLoadErrors(t *testing.T) {
	cases := map[string]fstest.MapFS{
		"no meta":           {"tutorials/x/01.md": {Data: []byte("---\ntitle: A\n---\nb")}},
		"no front":          {"tutorials/x/tutorial.yml": {Data: []byte("title: X")}, "tutorials/x/01.md": {Data: []byte("body")}},
		"no step title":     {"tutorials/x/tutorial.yml": {Data: []byte("title: X")}, "tutorials/x/01.md": {Data: []byte("---\nfoo: bar\n---\nb")}},
		"no steps":          {"tutorials/x/tutorial.yml": {Data: []byte("title: X")}},
		"no tutorial title": {"tutorials/x/tutorial.yml": {Data: []byte("summary: s")}, "tutorials/x/01.md": {Data: []byte("---\ntitle: A\n---\nb")}},
	}
	for name, fsys := range cases {
		if _, err := Load(fsys, "tutorials"); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}
