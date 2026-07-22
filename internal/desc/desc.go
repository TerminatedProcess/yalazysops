// Package desc manages a plaintext sidecar file of per-key descriptions that
// sits next to a sops vault. Descriptions are non-secret metadata (what a key
// is for), so they are deliberately NOT encrypted — keeping them plaintext
// means they render without a decrypt, stay diffable in git, and never touch
// the encrypted value or the `sops --extract` path that consumers rely on.
//
// The sidecar maps a key's display path (e.g. "github-pat" or "group.sub") to
// a one-line description string.
package desc

import (
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Path returns the sidecar file for a given sops vault: same directory, base
// name with its extension replaced by ".desc.yaml".
// e.g. /x/vault.yaml -> /x/vault.desc.yaml
func Path(file string) string {
	dir := filepath.Dir(file)
	base := filepath.Base(file)
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	return filepath.Join(dir, stem+".desc.yaml")
}

// Load reads the sidecar map (key path -> description). A missing or malformed
// file yields an empty map, never an error — descriptions are optional.
func Load(file string) map[string]string {
	out := map[string]string{}
	data, err := os.ReadFile(Path(file))
	if err != nil {
		return out
	}
	_ = yaml.Unmarshal(data, &out)
	if out == nil {
		out = map[string]string{}
	}
	return out
}

// Save writes the sidecar map for file. Blank descriptions are dropped so the
// file stays tidy; if nothing remains, the sidecar is removed entirely. The
// file is written 0600 — it's non-secret, but there's no reason to widen it.
func Save(file string, descs map[string]string) error {
	clean := map[string]string{}
	for k, v := range descs {
		if strings.TrimSpace(v) != "" {
			clean[k] = strings.TrimSpace(v)
		}
	}
	if len(clean) == 0 {
		if err := os.Remove(Path(file)); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	data, err := yaml.Marshal(clean)
	if err != nil {
		return err
	}
	return os.WriteFile(Path(file), data, 0o600)
}
