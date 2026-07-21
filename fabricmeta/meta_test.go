package fabricmeta

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVersionsFromFile(t *testing.T) {
	dir := t.TempDir()
	data := `{"minecraft":"1.21.11","loader":"0.19.2"}`
	if err := os.WriteFile(filepath.Join(dir, VersionsFileName), []byte(data), 0644); err != nil {
		t.Fatal(err)
	}
	mc, loader, ok := VersionsFromFile(dir)
	if !ok || mc != "1.21.11" || loader != "0.19.2" {
		t.Fatalf("got %q %q ok=%v", mc, loader, ok)
	}
}

func TestResolveGameVersionEnvOverride(t *testing.T) {
	v, source, err := ResolveGameVersion(t.TempDir(), "1.20.1")
	if err != nil || v != "1.20.1" || source != "environment variable MINECRAFT_VERSION" {
		t.Fatalf("got %q %q err=%v", v, source, err)
	}
}

func TestResolveGameVersionFromFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, VersionsFileName), []byte(`{"minecraft":"26.1.2"}`), 0644); err != nil {
		t.Fatal(err)
	}
	v, _, err := ResolveGameVersion(dir, "")
	if err != nil || v != "26.1.2" {
		t.Fatalf("got %q err=%v", v, err)
	}
}
