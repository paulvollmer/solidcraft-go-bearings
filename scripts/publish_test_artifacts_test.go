package main

import (
	"path/filepath"
	"testing"
)

func TestBearingKey(t *testing.T) {
	cases := map[string]string{
		"604.png":                  "604",
		"604.sc":                   "604",
		"604-without-balls.png":    "604",
		"604-without-balls.sc":     "604",
		"generic.png":              "generic",
		"generic-without-balls.sc": "generic",
	}
	for name, want := range cases {
		if got := bearingKey(name); got != want {
			t.Errorf("bearingKey(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestSortedKeys(t *testing.T) {
	groups := map[string][]string{
		"generic": nil,
		"6000":    nil,
		"604":     nil,
		"623":     nil,
	}
	got := sortedKeys(groups)
	want := []string{"604", "623", "6000", "generic"}
	if len(got) != len(want) {
		t.Fatalf("sortedKeys() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("sortedKeys() = %v, want %v", got, want)
		}
	}
}

func TestImageSection(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "ball-bearings", "604-without-balls.png")
	got := imageSection(root, path)
	want := "## 604 without balls\n\n![604 without balls](./ball-bearings/604-without-balls.png)\n"
	if got != want {
		t.Fatalf("imageSection() = %q, want %q", got, want)
	}
}

func TestBuildPartsSplitsOnImageCount(t *testing.T) {
	root := "/repo"
	groups := map[string][]string{
		"1": {root + "/ball-bearings/1-without-balls.png", root + "/ball-bearings/1.png"},
		"2": {root + "/ball-bearings/2.png", root + "/ball-bearings/2-without-balls.png"},
		"3": {root + "/ball-bearings/3.png"},
	}
	// Two images fill a part, so the third bearing starts the next one.
	parts := buildParts(groups, root, 2)
	if len(parts) != 3 {
		t.Fatalf("got %d parts, want 3: %#v", len(parts), parts)
	}
	for i, key := range []string{"1", "2", "3"} {
		if len(parts[i]) != 1 || parts[i][0] != key {
			t.Fatalf("part %d = %v, want [%s]", i, parts[i], key)
		}
	}
}

func TestArtifactName(t *testing.T) {
	if got := artifactName([]string{"604", "608"}); got != "make test 604 to 608" {
		t.Fatalf("artifactName range = %q", got)
	}
	if got := artifactName([]string{"generic"}); got != "make test generic" {
		t.Fatalf("artifactName single = %q", got)
	}
}
