package desc

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPath(t *testing.T) {
	cases := map[string]string{
		"/x/y/vault.yaml":     "/x/y/vault.desc.yaml",
		"/a/secrets.enc.json": "/a/secrets.enc.desc.yaml",
		"vault.yaml":          "vault.desc.yaml",
	}
	for in, want := range cases {
		if got := Path(in); got != want {
			t.Errorf("Path(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLoadMissingIsEmpty(t *testing.T) {
	if m := Load(filepath.Join(t.TempDir(), "nope.yaml")); len(m) != 0 {
		t.Fatalf("missing sidecar should load empty, got %v", m)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	file := filepath.Join(t.TempDir(), "vault.yaml")
	if err := Save(file, map[string]string{"github-pat": "GitHub token", "blank": "  "}); err != nil {
		t.Fatal(err)
	}
	out := Load(file)
	if out["github-pat"] != "GitHub token" {
		t.Fatalf("round-trip lost value: %q", out["github-pat"])
	}
	if _, ok := out["blank"]; ok {
		t.Fatal("blank description should have been dropped on save")
	}
	info, err := os.Stat(Path(file))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("sidecar perms = %v, want 0600", info.Mode().Perm())
	}
}

func TestSaveEmptyRemovesSidecar(t *testing.T) {
	file := filepath.Join(t.TempDir(), "vault.yaml")
	if err := Save(file, map[string]string{"k": "v"}); err != nil {
		t.Fatal(err)
	}
	if err := Save(file, map[string]string{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(Path(file)); !os.IsNotExist(err) {
		t.Fatal("emptying descriptions should remove the sidecar file")
	}
}
