package exporter

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/cafedomingo/pvs_exporter/v2/internal/pvs"
	"github.com/cafedomingo/pvs_exporter/v2/internal/pvstest"
)

// The README, docs/pvs-api.md and the Dockerfile state these facts in prose; these tests keep
// the prose in step with the code.

func readDoc(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile("../../" + path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// section returns the text under heading, up to the next heading of its level.
func section(t *testing.T, doc, heading string) string {
	t.Helper()
	_, rest, ok := strings.Cut(doc, "\n"+heading+"\n")
	if !ok {
		t.Fatalf("no %q heading", heading)
	}
	level, _, _ := strings.Cut(heading, " ")
	body, _, _ := strings.Cut(rest, "\n"+level+" ")
	return body
}

// spoken writes d as the docs do: "30 seconds", "minute", "5 minutes", "an hour".
func spoken(d time.Duration) string {
	for _, u := range []struct {
		d         time.Duration
		one, many string
	}{{time.Hour, "an hour", "hours"}, {time.Minute, "minute", "minutes"}, {time.Second, "second", "seconds"}} {
		if d%u.d == 0 {
			if d == u.d {
				return u.one
			}
			return fmt.Sprintf("%d %s", d/u.d, u.many)
		}
	}
	return d.String()
}

func TestDocsStateTheIntervalsAndLimits(t *testing.T) {
	_, port, _ := strings.Cut(defaultListen, ":")
	var kinds []string
	for _, r := range pvs.NewClient("", "", 0).Requests() {
		kinds = append(kinds, "`"+r.Kind+"`")
	}
	docs := map[string][]string{
		"README.md": {
			"the gateway every " + spoken(coreEvery),
			"devices every " + spoken(deviceEvery),
			"settings every " + spoken(extrasEvery),
			"scrape_interval: " + coreEvery.String(),
			"every " + spoken(pushEvery) + ", and holds up to " + spoken(unsentMax),
			"Default `" + defaultListen + "`",
			`ports: ["` + port + ":" + port + `"]`,
			`targets: ["pvs-exporter:` + port + `"]`,
			"by `request` (" + strings.Join(kinds, ", ") + ")",
		},
		"Dockerfile": {"EXPOSE " + port},
		"docs/pvs-api.md": {
			"[`CoreVars`](../internal/metrics/gateway.go) together every " + spoken(coreEvery),
			"[`ExtraVars`](../internal/metrics/gateway.go) every " + spoken(extrasEvery),
			"reads devices every " + spoken(deviceEvery),
		},
	}
	for path, facts := range docs {
		doc := readDoc(t, path)
		for _, f := range facts {
			if !strings.Contains(doc, f) {
				t.Errorf("%s does not say %q", path, f)
			}
		}
	}
}

func TestReadmeListsTheEnvironmentRead(t *testing.T) {
	var read []string
	_, err := ConfigFromEnv(func(k string) string {
		read = append(read, k)
		if k == "PVS_HOST" {
			return "pvs"
		}
		return ""
	})
	if err != nil {
		t.Fatal(err)
	}
	table := section(t, readDoc(t, "README.md"), "## Configuration")
	var listed []string
	for _, row := range regexp.MustCompile(`(?m)^\| (.+?) \|`).FindAllStringSubmatch(table, -1) {
		for _, m := range regexp.MustCompile("`([A-Z_]+)`").FindAllStringSubmatch(row[1], -1) {
			listed = append(listed, m[1])
		}
	}
	slices.Sort(read)
	slices.Sort(listed)
	if !slices.Equal(read, listed) {
		t.Errorf("README's Configuration table lists %v; ConfigFromEnv reads %v", listed, read)
	}
}

// Every metric served, with a device of each kind, is named in the README's
// Metrics section by name or by a prefix* or *suffix pattern, and every name
// and pattern there matches a metric served.
func TestReadmeNamesTheMetricsServed(t *testing.T) {
	data, err := os.ReadFile("../metrics/testdata/devices.json")
	if err != nil {
		t.Fatal(err)
	}
	var devices map[string]string
	if err := json.Unmarshal(data, &devices); err != nil {
		t.Fatal(err)
	}
	served := map[string]bool{}
	_, pushURL := newReceiver(t)
	for _, cfg := range []Config{{}, {PushURL: pushURL}} {
		fake := pvstest.New(t, gateway)
		fake.Set(devices)
		cfg.PVSHost = fake.Host()
		cfg.LiveURL = pvstest.Live(t, 0, liveFrame)
		body := scrape(t, run(t, cfg), "pvs_up 1\n", "pvs_live_connected 1\n", "pvs_inverter_power_watts", "pvs_transfer_switch_info")
		for _, m := range regexp.MustCompile(`(?m)^(pvs_\w+)`).FindAllStringSubmatch(body, -1) {
			served[m[1]] = true
		}
	}
	var names, prefixes, suffixes []string
	metricsDoc := section(t, readDoc(t, "README.md"), "## Metrics")
	for _, m := range regexp.MustCompile("`(\\*?)(pvs_)?(\\w*)(\\*?)`").FindAllStringSubmatch(metricsDoc, -1) {
		switch name := m[2] + m[3]; {
		case m[1] == "*":
			suffixes = append(suffixes, name)
		case m[4] == "*":
			prefixes = append(prefixes, name)
		case m[2] != "" && m[3] != "":
			names = append(names, name)
		}
	}
	for _, n := range names {
		if !served[n] {
			t.Errorf("README names %s, which is not served", n)
		}
	}
	all := slices.Collect(maps.Keys(served))
	for _, p := range prefixes {
		if !slices.ContainsFunc(all, func(n string) bool { return strings.HasPrefix(n, p) }) {
			t.Errorf("README names %s*, which matches no metric served", p)
		}
	}
	for _, s := range suffixes {
		if !slices.ContainsFunc(all, func(n string) bool { return strings.HasSuffix(n, s) }) {
			t.Errorf("README names *%s, which matches no metric served", s)
		}
	}
	for n := range served {
		named := slices.Contains(names, n) ||
			slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(n, p) }) ||
			slices.ContainsFunc(suffixes, func(s string) bool { return strings.HasSuffix(n, s) })
		if !named {
			t.Errorf("%s is served but the README's Metrics section does not name it", n)
		}
	}
}
