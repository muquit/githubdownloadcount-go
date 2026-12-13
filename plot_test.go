package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeHistory(t *testing.T, snaps ...Snapshot) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "x.json.history.jsonl")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for _, s := range snaps {
		b, _ := json.Marshal(s)
		f.Write(append(b, '\n'))
	}
	return p
}

func TestLoadIntervals(t *testing.T) {
	t0 := time.Date(2026, 11, 1, 8, 0, 0, 0, time.UTC)
	p := writeHistory(t,
		Snapshot{Version: 1, Taken: t0.Add(-48 * time.Hour), Counts: map[string]int{"a": 1}}, // old format, ignored
		Snapshot{Version: 2, Taken: t0, Counts: map[string]int{"v1/a": 10, "v1/b": 5}},
		Snapshot{Version: 2, Taken: t0.Add(time.Hour), Counts: map[string]int{"v1/a": 11, "v1/b": 5}}, // <3h, merged away
		Snapshot{Version: 2, Taken: t0.Add(24 * time.Hour), Counts: map[string]int{"v1/a": 14, "v1/b": 9, "v2/a": 2}},
	)
	iv := loadIntervals(p)
	if len(iv) != 1 {
		t.Fatalf("want 1 interval, got %d", len(iv))
	}
	if iv[0].Delta != 10 || iv[0].Hours != 24 || iv[0].Rate != 10 {
		t.Errorf("unexpected interval %+v", iv[0])
	}
	if len(iv[0].Top) != 3 || !strings.HasPrefix(iv[0].Top[0], "+4 v1/a") {
		t.Errorf("unexpected top %v", iv[0].Top)
	}
}

func TestLoadIntervalsMissingFile(t *testing.T) {
	if iv := loadIntervals(filepath.Join(t.TempDir(), "none")); len(iv) != 0 {
		t.Errorf("want none, got %v", iv)
	}
}

func TestBuildPlotHTML(t *testing.T) {
	now := time.Date(2026, 11, 9, 0, 0, 0, 0, time.UTC)
	rels := []Release{{TagName: "v1</script>", PublishedAt: now.Add(-48 * time.Hour),
		Assets: []Asset{{Name: "a.zip", DownloadCount: 7}}}}
	h, err := buildPlotHTML("u", "p", rels, nil, now, false)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(h, "__DATA__") || !strings.Contains(h, `"repo":"u/p"`) {
		t.Error("data not embedded")
	}
	if strings.Contains(h, `v1</script>`) {
		t.Error("data can close the script element")
	}
	if !strings.Contains(h, `"intervals":[]`) {
		t.Error("intervals should be an empty array, not null")
	}
}

func TestFormatRate(t *testing.T) {
	for in, want := range map[float64]string{34.892: "34.89", 0.052: "0.05", 0.3: "0.30", 1234.5: "1,234.50",
		13767.6: "13,767.60", 999.999: "1,000.00", 0: "0.00"} {
		if got := formatRate(in); got != want {
			t.Errorf("formatRate(%v) = %q, want %q", in, got, want)
		}
	}
}
