package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestThemeUpdatesPaletteWithoutChangingBootOrLogin(t *testing.T) {
	root := t.TempDir()
	fixtures := map[string]string{
		"etc/rice/theme.conf":       "background=#112233\nforeground=#eeddcc\naccent=#abcdef\n",
		"etc/ly/config.ini":         "auto_login_user = testuser\nauto_login_session = rice\ntty = 2\n",
		"boot/EFI/rice/limine.conf": "timeout: 0\neditor_enabled: no\n\n/Artix\n    cmdline: root=UUID=test-uuid rw\n",
	}
	for name, contents := range fixtures {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := applyTheme(root); err != nil {
		t.Fatal(err)
	}
	checks := map[string][]string{
		"usr/share/rice/theme/rio.toml":         {`background = "#112233"`, `cursor = "#abcdef"`},
		"usr/share/rice/theme/starship.toml":    {`bg = "#112233"`, `accent = "#abcdef"`},
		"usr/share/rice/theme/fish_colors.fish": {"fish_color_normal eeddcc", "fish_color_keyword abcdef"},
		"etc/ly/config.ini":                     {"bg = 0x00112233", "auto_login_user = testuser", "auto_login_session = rice", "tty = 2"},
		"boot/EFI/rice/limine.conf":             {"term_background: FF112233", "timeout: 0", "editor_enabled: no", "/Artix\n    cmdline: root=UUID=test-uuid rw\n"},
	}
	for name, want := range checks {
		contents, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		for _, key := range want {
			if !strings.Contains(string(contents), key) {
				t.Errorf("%s is missing %q", name, key)
			}
		}
	}
}

func TestInstalledLimineAutoboot(t *testing.T) {
	o := installOptions{Background: "#16121f", Foreground: "#ede7f6", Accent: "#a78bfa"}
	for enabled, want := range map[bool]string{true: "0", false: "no"} {
		o.AutomaticallyBoot = enabled
		config := installedLimineConfig("test-uuid", o)
		if !strings.HasPrefix(config, "timeout: "+want+"\ndefault_entry: 1\n") || !strings.Contains(config, "root=UUID=test-uuid rw\n") {
			t.Errorf("incorrect config for autoboot=%t:\n%s", enabled, config)
		}
	}
}
