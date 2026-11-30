package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	root := "/"
	args := os.Args[1:]
	if len(args) == 1 && args[0] == "install" {
		if err := installWizard(); err != nil {
			fmt.Fprintln(os.Stderr, "rice:", err)
			os.Exit(1)
		}
		return
	}
	if len(args) == 2 && args[0] == "install" && args[1] == "apply" {
		if err := installApply(); err != nil {
			fmt.Fprintln(os.Stderr, "rice:", err)
			os.Exit(1)
		}
		return
	}
	if len(args) == 2 && args[0] == "install" && args[1] == "storage" {
		if err := showStorage(); err != nil {
			fmt.Fprintln(os.Stderr, "rice:", err)
			os.Exit(1)
		}
		return
	}
	if len(args) >= 2 && args[0] == "install" && args[1] == "plan" {
		if err := showPlan(args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "rice:", err)
			os.Exit(1)
		}
		return
	}
	if len(args) == 4 && args[2] == "--root" && filepath.IsAbs(args[3]) {
		root = args[3]
		args = args[:2]
	}
	if len(args) != 2 || args[0] != "theme" || args[1] != "apply" {
		fmt.Fprintln(os.Stderr, "usage: rice theme apply [--root /path] | rice install storage | rice install plan [options]")
		os.Exit(2)
	}
	if err := applyTheme(root); err != nil {
		fmt.Fprintln(os.Stderr, "rice:", err)
		os.Exit(1)
	}
}

func applyTheme(root string) error {
	f, err := os.Open(filepath.Join(root, "etc/rice/theme.conf"))
	if err != nil {
		return err
	}
	defer f.Close()
	p := map[string]uint32{}
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		n, err := strconv.ParseUint(strings.TrimPrefix(v, "#"), 16, 24)
		_, duplicate := p[k]
		if !ok || duplicate || (k != "background" && k != "foreground" && k != "accent") || len(v) != 7 || v[0] != '#' || err != nil {
			return fmt.Errorf("invalid theme setting: %q", line)
		}
		p[k] = uint32(n)
	}
	if err := s.Err(); err != nil {
		return err
	}
	if len(p) != 3 {
		return fmt.Errorf("theme requires background, foreground and accent")
	}
	bg, fg, accent := p["background"], p["foreground"], p["accent"]
	surface, high, outline := mix(bg, fg, 7), mix(bg, fg, 13), mix(bg, fg, 52)
	onAccent := "#ffffff"
	if (accent>>16)*299+((accent>>8)&255)*587+(accent&255)*114 >= 128000 {
		onAccent = "#000000"
	}
	color := func(n uint32) string { return fmt.Sprintf("#%06x", n) }
	dms, err := json.MarshalIndent(map[string]string{
		"name": "Rice", "primary": color(accent), "primaryText": onAccent,
		"primaryContainer": color(mix(bg, accent, 30)), "secondary": color(mix(accent, fg, 30)),
		"surface": color(surface), "surfaceText": color(fg), "surfaceVariant": color(high),
		"surfaceVariantText": color(fg), "surfaceTint": color(accent), "background": color(bg),
		"backgroundText": color(fg), "outline": color(outline), "surfaceContainerLowest": color(bg),
		"surfaceContainerLow": color(surface), "surfaceContainer": color(mix(bg, fg, 10)),
		"surfaceContainerHigh": color(high), "surfaceContainerHighest": color(mix(bg, fg, 18)),
		"error": "#ffb4ab", "warning": "#ffcc80", "info": "#a9c7ff",
	}, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Join(root, "usr/share/rice/theme")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	for name, data := range map[string]string{
		"dms.json":         string(dms) + "\n",
		"mango.conf":       fmt.Sprintf("focus_color=0x%06xff\nborder_color=0x%06xff\nroot_color=0x%06xff\n", accent, outline, bg),
		"foot.ini":         fmt.Sprintf("[colors-dark]\nbackground=%06x\nforeground=%06x\nregular0=%06x\nregular1=ff8b8b\nregular2=a8f0a0\nregular3=ffe082\nregular4=82b1ff\nregular5=%06x\nregular6=80deea\nregular7=%06x\nbright0=%06x\nbright1=ffb4ab\nbright2=b9f6ca\nbright3=ffffa5\nbright4=b388ff\nbright5=%06x\nbright6=a7ffeb\nbright7=ffffff\nselection-background=%06x\nselection-foreground=%s\nurls=%06x\n", bg, fg, bg, accent, fg, high, accent, accent, onAccent[1:], accent),
		"starship.toml":    fmt.Sprintf(starshipTheme, color(accent), color(fg), color(surface)),
		"ly-vt-palette":    fmt.Sprintf("\x1b]P0%06x\x1b]P5%06x\x1b]P7%06x", bg, accent, fg),
		"rice-palette.css": fmt.Sprintf(":root {\n  --rice-background: %s;\n  --rice-foreground: %s;\n  --rice-accent: %s;\n  --rice-on-accent: %s;\n  --rice-surface: %s;\n  --rice-surface-high: %s;\n  --rice-outline: %s;\n}\n", color(bg), color(fg), color(accent), onAccent, color(surface), color(high), color(outline)),
		"fish_colors.fish": fmt.Sprintf("set -g fish_color_normal %06x\nset -g fish_color_command %06x --bold\nset -g fish_color_quote a8f0a0\nset -g fish_color_redirection %06x\nset -g fish_color_end %06x\nset -g fish_color_error ffb4ab\nset -g fish_color_param %06x\nset -g fish_color_comment %06x\nset -g fish_color_selection --background=%06x\nset -g fish_color_search_match --background=%06x\nset -g fish_color_operator %06x\nset -g fish_color_escape ffcc80\nset -g fish_color_autosuggestion %06x\nset -g fish_pager_color_progress %06x\nset -g fish_pager_color_prefix %06x --bold\nset -g fish_pager_color_completion %06x\nset -g fish_pager_color_description %06x\nset -g fish_pager_color_selected_background --background=%06x\n", fg, accent, fg, accent, fg, outline, surface, high, accent, outline, accent, accent, fg, outline, high),
		"installer.css":    fmt.Sprintf("@define-color rice_bg %s;\n@define-color rice_fg %s;\n@define-color rice_accent %s;\n@define-color rice_on_accent %s;\n@define-color rice_surface %s;\n@define-color rice_high %s;\n@define-color rice_outline %s;\n", color(bg), color(fg), color(accent), onAccent, color(surface), color(high), color(outline)),
	} {
		if err := replace(filepath.Join(dir, name), data); err != nil {
			return err
		}
	}
	firefoxChrome := filepath.Join(root, "usr/share/rice/firefox/chrome")
	if _, err := os.Stat(firefoxChrome); err == nil {
		_ = replace(filepath.Join(firefoxChrome, "rice-palette.css"), fmt.Sprintf(":root {\n  --rice-background: %s;\n  --rice-foreground: %s;\n  --rice-accent: %s;\n  --rice-on-accent: %s;\n  --rice-surface: %s;\n  --rice-surface-high: %s;\n  --rice-outline: %s;\n}\n", color(bg), color(fg), color(accent), onAccent, color(surface), color(high), color(outline)))
	}
	floorpChrome := filepath.Join(root, "usr/share/rice/floorp/chrome")
	if _, err := os.Stat(floorpChrome); err == nil {
		_ = replace(filepath.Join(floorpChrome, "rice-palette.css"), fmt.Sprintf(":root {\n  --rice-background: %s;\n  --rice-foreground: %s;\n  --rice-accent: %s;\n  --rice-on-accent: %s;\n  --rice-surface: %s;\n  --rice-surface-high: %s;\n  --rice-outline: %s;\n}\n", color(bg), color(fg), color(accent), onAccent, color(surface), color(high), color(outline)))
	}
	lyColors := map[string]string{
		"full_color": "true", "bg": fmt.Sprintf("0x00%06x", bg), "fg": fmt.Sprintf("0x00%06x", fg),
		"border_fg": fmt.Sprintf("0x00%06x", accent), "box_title": "Artix", "hide_version_string": "true",
		"clock": "%H:%M", "text_in_center": "true",
	}
	if err := updateThemeFile(filepath.Join(root, "etc/ly/config.ini"), func(contents string) string {
		return updateSettings(contents, lyColors)
	}); err != nil {
		return err
	}
	limineColors := map[string]string{
		"term_background": fmt.Sprintf("FF%06X", bg), "term_foreground": fmt.Sprintf("%06X", fg),
		"interface_branding_color": fmt.Sprintf("%06X", accent),
		"interface_help_color":     fmt.Sprintf("%06X", accent),
		"interface_help_hidden":    "yes",
		"editor_enabled":           "no",
		"term_margin":              "32",
		"term_margin_gradient":     "4",
	}
	if err := updateThemeFile(filepath.Join(root, "boot/EFI/rice/limine.conf"), func(contents string) string {
		global, entries, found := strings.Cut(contents, "\n/")
		global = updateConfig(global, ":", limineColors)
		if found {
			return global + "/" + entries
		}
		return global
	}); err != nil {
		return err
	}
	return nil
}

func updateThemeFile(path string, update func(string) string) error {
	original, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	return replaceMode(path, update(string(original)), info.Mode().Perm())
}

func mix(a, b, percent uint32) uint32 {
	var result uint32
	for shift := uint(0); shift < 24; shift += 8 {
		x, y := (a>>shift)&255, (b>>shift)&255
		result |= ((x*(100-percent) + y*percent + 50) / 100) << shift
	}
	return result
}

func replace(path, data string) error {
	return replaceMode(path, data, 0644)
}

func replaceMode(path, data string, mode os.FileMode) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".rice-theme-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if _, err := f.WriteString(data); err != nil {
		return err
	}
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if info.Mode().Perm() != mode {
		if err := f.Chmod(mode); err != nil {
			return err
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
