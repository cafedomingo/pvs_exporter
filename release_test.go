// Package release_test checks that the README and the workflows agree with
// go.mod and with each other about what a release ships.
package release_test

import (
	"os"
	"regexp"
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

// The image's platforms are the binaries the release builds, the README lists
// and CI builds; a missing binary fails only at release, in the image build.
func TestPlatformsAgree(t *testing.T) {
	release := read(t, ".github/workflows/release.yml")
	m := regexp.MustCompile(`platforms: (\S+)`).FindStringSubmatch(release)
	if m == nil {
		t.Fatal("release.yml has no platforms")
	}
	var targets, arches, goarches []string
	for p := range strings.SplitSeq(m[1], ",") {
		target := strings.TrimPrefix(p, "linux/")
		targets = append(targets, target)
		arches = append(arches, strings.ReplaceAll(target, "/", ""))
		goarch, _, _ := strings.Cut(target, "/")
		goarches = append(goarches, goarch)
	}
	last := len(arches) - 1
	for path, want := range map[string]string{
		".github/workflows/release.yml": "for target in " + strings.Join(targets, " ") + ";",
		".github/workflows/ci.yml":      "for arch in " + strings.Join(goarches, " ") + ";",
		"README.md":                     "runs on linux " + strings.Join(arches[:last], ", ") + " and " + arches[last] + ".",
	} {
		if !strings.Contains(read(t, path), want) {
			t.Errorf("%s does not say %q", path, want)
		}
	}
}
