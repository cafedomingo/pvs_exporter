// Package release_test checks the release and CI workflows agree on the
// platforms they build.
package release_test

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// list finds pattern's first group in path and splits it on sep.
func list(t *testing.T, path, pattern, sep string) []string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(pattern).FindSubmatch(b)
	if m == nil {
		t.Fatalf("%s has no %s", path, pattern)
	}
	return slices.Sorted(slices.Values(strings.Split(string(m[1]), sep)))
}

// The image's platforms are the binaries the release builds and CI builds; a
// missing binary fails only at release, in the image build.
func TestPlatformsAgree(t *testing.T) {
	var targets, goarches []string
	for _, p := range list(t, ".github/workflows/release.yml", `platforms: (\S+)`, ",") {
		target := strings.TrimPrefix(p, "linux/")
		targets = append(targets, target)
		goarch, _, _ := strings.Cut(target, "/")
		goarches = append(goarches, goarch)
	}
	for _, c := range []struct {
		path, pattern string
		want          []string
	}{
		{".github/workflows/release.yml", `for target in (.+?);`, targets},
		{".github/workflows/ci.yml", `for arch in (.+?);`, goarches},
	} {
		if got := list(t, c.path, c.pattern, " "); !slices.Equal(got, slices.Sorted(slices.Values(c.want))) {
			t.Errorf("%s builds %v; the image's platforms are %v", c.path, got, c.want)
		}
	}
}
