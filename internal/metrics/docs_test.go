package metrics

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

// docs/pvs-api.md's example live frame is one the client keeps, carrying
// exactly the params Live reads.
func TestAPIDocFrameMatchesLiveFields(t *testing.T) {
	doc, err := os.ReadFile("../../docs/pvs-api.md")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut(string(doc), "```json\n")
	example, _, _ := strings.Cut(rest, "```")
	var frame struct {
		Notification string
		Params       map[string]float64
	}
	if err := json.Unmarshal([]byte(example), &frame); err != nil {
		t.Fatalf("docs/pvs-api.md's example frame: %v", err)
	}
	if _, ok := frame.Params["time"]; frame.Notification != "power" || !ok {
		t.Errorf("example frame is not a power notification with a time: %s", example)
	}
	delete(frame.Params, "time")
	var read []string
	for _, f := range liveFields {
		read = append(read, f.key)
	}
	if got := slices.Sorted(maps.Keys(frame.Params)); !slices.Equal(got, slices.Sorted(slices.Values(read))) {
		t.Errorf("example frame has params %v; liveFields reads %v", got, slices.Sorted(slices.Values(read)))
	}
}
