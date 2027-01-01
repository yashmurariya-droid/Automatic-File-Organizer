// Package history provides manifest management for the SortVault file organizer.
package history

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveManifest(t *testing.T) {
	configDir := t.TempDir()
	runID := "test-run-123"
	source := "/tmp/test-source"
	entries := []Entry{
		{Source: "/tmp/test-src1", Destination: "/tmp/test-dest1"},
		{Source: "/tmp/test-src2", Destination: "/tmp/test-dest2"},
	}
	createdDirs := map[string]bool{
		"/tmp/test-source/Documents": true,
		"/tmp/test-source/Images":    true,
	}

	manifestPath, err := SaveManifest(configDir, runID, source, entries, createdDirs)
	if err != nil {
		t.Fatalf("SaveManifest returned error: %v", err)
	}

	expectedPath := filepath.Join(configDir, "sortvault", "history", runID+".json")
	if manifestPath != expectedPath {
		t.Fatalf("Expected path %s, got %s", expectedPath, manifestPath)
	}

	// Verify file exists and is valid JSON
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}

	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("JSON unmarshal failed: %v", err)
	}

	if m.RunID != runID {
		t.Fatalf("Expected RunID %s, got %s", runID, m.RunID)
	}
	if m.Source != source {
		t.Fatalf("Expected Source %s, got %s", source, m.Source)
	}
	if len(m.Entries) != 2 {
		t.Fatalf("Expected 2 entries, got %d", len(m.Entries))
	}
	if len(m.CreatedDirs) != 2 {
		t.Fatalf("Expected 2 created dirs, got %d", len(m.CreatedDirs))
	}
}

func TestLoadManifest(t *testing.T) {
	configDir := t.TempDir()
	runID := "test-load-456"
	source := "/tmp/test-source-load"
	entries := []Entry{
		{Source: "/tmp/orig1", Destination: "/tmp/dest1"},
	}
	createdDirs := map[string]bool{
		"/tmp/test-source/Documents": true,
	}

	// First save a manifest
	_, err := SaveManifest(configDir, runID, source, entries, createdDirs)
	if err != nil {
		t.Fatalf("SaveManifest failed: %v", err)
	}

	manifestPath := filepath.Join(configDir, "sortvault", "history", runID+".json")

	// Then load it back
	m, err := LoadManifest(manifestPath)
	if err != nil {
		t.Fatalf("LoadManifest returned error: %v", err)
	}

	if m.RunID != runID {
		t.Fatalf("Expected RunID %s, got %s", runID, m.RunID)
	}
	if m.Source != source {
		t.Fatalf("Expected Source %s, got %s", source, m.Source)
	}
	if len(m.Entries) != 1 {
		t.Fatalf("Expected 1 entry, got %d", len(m.Entries))
	}
	if m.Entries[0].Source != "/tmp/orig1" {
		t.Fatalf("Expected Entry Source /tmp/orig1, got %s", m.Entries[0].Source)
	}
	if m.Entries[0].Destination != "/tmp/dest1" {
		t.Fatalf("Expected Entry Destination /tmp/dest1, got %s", m.Entries[0].Destination)
	}
	if len(m.CreatedDirs) != 1 {
		t.Fatalf("Expected 1 created dir, got %d", len(m.CreatedDirs))
	}
}

func TestListManifests(t *testing.T) {
	historyDir := t.TempDir()

	// Create some manifest files with different runIDs
	runIDs := []string{"run-alpha", "run-beta", "run-gamma"}
	for _, rid := range runIDs {
		path := filepath.Join(historyDir, rid+".json")
		if err := os.WriteFile(path, []byte(`{}`), 0o600); err != nil {
			t.Fatalf("Failed to create test manifest: %v", err)
		}
	}

	manifests, err := ListManifests(historyDir)
	if err != nil {
		t.Fatalf("ListManifests returned error: %v", err)
	}

	if len(manifests) != 3 {
		t.Fatalf("Expected 3 manifests, got %d", len(manifests))
	}

	// Should be sorted newest-first (reverse alphabetical by runID)
	expectedOrder := []string{"run-gamma.json", "run-beta.json", "run-alpha.json"}
	if len(manifests) != len(expectedOrder) {
		t.Fatalf("Length mismatch: got %d, expected %d", len(manifests), len(expectedOrder))
	}
	for i, want := range expectedOrder {
		if manifests[i] != want {
			t.Fatalf("Index %d: expected %s, got %s", i, want, manifests[i])
		}
	}
}

func TestListManifests_empty(t *testing.T) {
	historyDir := t.TempDir()

	manifests, err := ListManifests(historyDir)
	if err != nil {
		t.Fatalf("ListManifests returned error on empty dir: %v", err)
	}

	if len(manifests) != 0 {
		t.Fatalf("Expected 0 manifests, got %d", len(manifests))
	}
}
