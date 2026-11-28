package audit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRecordWritesStructuredEvent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.jsonl")
	logger, err := Open(path)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	if err := logger.Record(Event{
		Timestamp: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		Tool: "host_info",
		Status: "ok",
		DurationMS: 12,
	}); err != nil {
		t.Fatalf("Record() error = %v", err)
	}
	if err := logger.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	line := string(data)
	for _, want := range []string{`"tool":"host_info"`, `"status":"ok"`, `"duration_ms":12`} {
		if !strings.Contains(line, want) {
			t.Fatalf("audit line %q does not contain %q", line, want)
		}
	}
}
