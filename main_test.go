package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/gemaraproj/go-gemara"
	"github.com/privateerproj/privateer-sdk/config"
)

func TestFullVersion(t *testing.T) {
	tests := []struct {
		name    string
		version string
		postfix string
		want    string
	}{
		{name: "with postfix", version: "1.2.3", postfix: "dev", want: "1.2.3-dev"},
		{name: "without postfix", version: "1.2.3", postfix: "", want: "1.2.3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fullVersion(tt.version, tt.postfix); got != tt.want {
				t.Errorf("fullVersion(%q, %q) = %q, want %q", tt.version, tt.postfix, got, tt.want)
			}
		})
	}
}

func TestNewOrchestratorWithEmbeddedCatalog(t *testing.T) {
	orchestrator, err := newOrchestrator(dataDir, files)
	if err != nil {
		t.Fatalf("newOrchestrator() error = %v", err)
	}
	if orchestrator.PluginName != PluginName {
		t.Errorf("PluginName = %q, want %q", orchestrator.PluginName, PluginName)
	}
}

func TestNewOrchestratorErrors(t *testing.T) {
	tests := []struct {
		name    string
		dir     string
		fsys    fstest.MapFS
		wantErr string
	}{
		{name: "missing catalog directory", dir: "does/not/exist", fsys: fstest.MapFS{}, wantErr: "loading catalog"},
		{name: "empty catalog directory name", dir: "", fsys: fstest.MapFS{}, wantErr: "loading catalog"},
		{
			name: "catalog without the suite's id",
			dir:  "catalogs",
			fsys: fstest.MapFS{
				"catalogs/other.yaml": {Data: []byte("title: other\nmetadata:\n  id: Some.Other.Catalog\n")},
			},
			wantErr: "adding evaluation suite",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newOrchestrator(tt.dir, tt.fsys)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("newOrchestrator() error = %v, want one containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestBuildTarget(t *testing.T) {
	if got := buildTarget(&config.Config{}); got != (gemara.Resource{}) {
		t.Errorf("buildTarget() = %+v, want an empty resource", got)
	}
}

// isolateConfig points the SDK's config lookup at an empty file so run never
// reads ./config.yml or ~/.privateer/config.yml from the developer's machine.
func isolateConfig(t *testing.T) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yml")
	if err := os.WriteFile(path, []byte("{}\n"), 0o600); err != nil {
		t.Fatalf("writing temp config: %v", err)
	}
	t.Setenv("PVTR_CONFIG", path)
}

func TestRunVersion(t *testing.T) {
	isolateConfig(t)
	if err := run([]string{"version"}); err != nil {
		t.Fatalf("run(version) error = %v", err)
	}
}

func TestRunUnknownCommand(t *testing.T) {
	isolateConfig(t)
	if err := run([]string{"no-such-command"}); err == nil {
		t.Fatal("run(no-such-command) error = nil, want an error")
	}
}
