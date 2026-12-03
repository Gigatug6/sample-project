package tutorials

import (
	"strings"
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

func TestVariables(t *testing.T) {
	meta := "title: Demo\nvariables:\n  - key: manager\n    label: Manager\n    type: hostname\n    default: docker1\n"
	step := func(body string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte("---\ntitle: S\n---\n" + body)}
	}

	good := fstest.MapFS{
		"tutorials/demo/tutorial.yml": {Data: []byte(meta)},
		"tutorials/demo/01.md":        step("ssh {{manager}} and {{ .Go }} template stays"),
	}
	got, err := Load(good, "tutorials")
	if err != nil {
		t.Fatal(err)
	}
	if v := got[0].Variables; len(v) != 1 || v[0].Key != "manager" || v[0].Group != "General" {
		t.Fatalf("unexpected variables: %+v", v)
	}

	bad := map[string]fstest.MapFS{
		"undeclared placeholder": {"tutorials/demo/tutorial.yml": {Data: []byte(meta)}, "tutorials/demo/01.md": step("use {{typo}}")},
		"invalid default":        {"tutorials/demo/tutorial.yml": {Data: []byte(strings.Replace(meta, "docker1", "Bad Name!", 1))}, "tutorials/demo/01.md": step("x")},
		"unknown type":           {"tutorials/demo/tutorial.yml": {Data: []byte(strings.Replace(meta, "hostname", "banana", 1))}, "tutorials/demo/01.md": step("x")},
		"duplicate key":          {"tutorials/demo/tutorial.yml": {Data: []byte(meta + "  - key: manager\n    label: Again\n    type: hostname\n    default: x\n")}, "tutorials/demo/01.md": step("x")},
	}
	for name, fsys := range bad {
		if _, err := Load(fsys, "tutorials"); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestTypePatterns(t *testing.T) {
	cases := []struct {
		typ, val string
		ok       bool
	}{
		{"hostname", "docker-1", true}, {"hostname", "Docker1", false}, {"hostname", "a b", false}, {"hostname", "a;rm", false},
		{"ip", "192.168.100.3", true}, {"ip", "256.1.1.1", false}, {"ip", "1.2.3", false},
		{"cidr", "192.168.100.0/24", true}, {"cidr", "192.168.100.0/33", false},
		{"port", "8080", true}, {"port", "0", false}, {"port", "65536", false},
		{"username", "giga", true}, {"username", "Root", false}, {"username", "a b", false},
		{"text", "ok-value_1", true}, {"text", "$(id)", false}, {"text", "a b", false},
	}
	for _, c := range cases {
		if got := typePatterns[c.typ].MatchString(c.val); got != c.ok {
			t.Errorf("%s %q: got %v, want %v", c.typ, c.val, got, c.ok)
		}
	}
}
