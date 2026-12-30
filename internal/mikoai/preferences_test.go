package mikoai

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModelPreferencePersistence(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	if LoadModelPreference() != "" {
		t.Fatal("unexpected initial preference")
	}
	for _, name := range []string{"gemma4:12b", "org/model:latest"} {
		if err := SaveModelPreference(name); err != nil {
			t.Fatal(err)
		}
		if got := LoadModelPreference(); got != name {
			t.Fatalf("saved %q, loaded %q", name, got)
		}
	}
	files, err := os.ReadDir(filepath.Join(dir, "mikoai"))
	if err != nil || len(files) != 1 || files[0].Name() != "preferred-model" {
		t.Fatal("unexpected files", files, err)
	}
	info, err := files[0].Info()
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("preference must be private", err)
	}
	for _, invalid := range []string{"", " model", "model\nother", strings.Repeat("x", maxModelName+1)} {
		if SaveModelPreference(invalid) == nil {
			t.Fatalf("accepted invalid preference %q", invalid)
		}
	}
	if LoadModelPreference() != "org/model:latest" {
		t.Fatal("invalid writes changed the preference")
	}
	path := filepath.Join(dir, "mikoai", "preferred-model")
	if err := os.WriteFile(path, []byte(strings.Repeat("x", maxModelName+2)), 0600); err != nil {
		t.Fatal(err)
	}
	if LoadModelPreference() != "" {
		t.Fatal("accepted oversized file")
	}
}
