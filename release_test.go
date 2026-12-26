// Package release_test checks that the README and the workflows agree with
// go.mod and with each other about what a release ships.
package release_test

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Go puts the major version in the module path, and the image's major tag
// follows it.
func TestReadmeUsesTheModuleMajorVersion(t *testing.T) {
	m := regexp.MustCompile(`(?m)^module (\S+)/v(\d+)$`).FindStringSubmatch(read(t, "go.mod"))
	if m == nil {
		t.Fatal("go.mod's module path has no /vN")
	}
	module, major := m[1], m[2]
	readme := read(t, "README.md")
	for _, want := range []string{
		"pvs_exporter:" + major + "\n",
		"`:" + major + "` follows every " + major + ".x release",
		"go install " + module + "/v" + major + "/cmd/pvs_exporter@latest",
	} {
		if !strings.Contains(readme, want) {
			t.Errorf("README does not say %q", want)
		}
	}
}

// list finds pattern's first group in path and splits it on sep.
func list(t *testing.T, path, pattern, sep string) []string {
	t.Helper()
	m := regexp.MustCompile(pattern).FindStringSubmatch(read(t, path))
	if m == nil {
		t.Fatalf("%s has no %s", path, pattern)
	}
	return slices.Sorted(slices.Values(regexp.MustCompile(sep).Split(m[1], -1)))
}

// The image's platforms are the binaries the release builds, the README lists
// and CI builds; a missing binary fails only at release, in the image build.
func TestPlatformsAgree(t *testing.T) {
	var targets, arches, goarches []string
	for _, p := range list(t, ".github/workflows/release.yml", `platforms: (\S+)`, ",") {
		target := strings.TrimPrefix(p, "linux/")
		targets = append(targets, target)
		arches = append(arches, strings.ReplaceAll(target, "/", ""))
		goarch, _, _ := strings.Cut(target, "/")
		goarches = append(goarches, goarch)
	}
	for _, c := range []struct {
		path, pattern, sep string
		want               []string
	}{
		{".github/workflows/release.yml", `for target in (.+?);`, " ", targets},
		{".github/workflows/ci.yml", `for arch in (.+?);`, " ", goarches},
		{"README.md", `runs on linux (.+?)\.`, ", | and ", arches},
	} {
		if got := list(t, c.path, c.pattern, c.sep); !slices.Equal(got, slices.Sorted(slices.Values(c.want))) {
			t.Errorf("%s lists %v; the image's platforms are %v", c.path, got, c.want)
		}
	}
}
