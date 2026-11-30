package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

type installOptions struct {
	Username, Password, Hostname, Timezone, Keyboard string
	Background, Foreground, Accent                   string
	AutomaticallyBoot, AutomaticallyLogin            bool
	NVIDIA                                           bool
}

var (
	accountPattern = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,30}$`)
	hostPattern    = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`)
	zonePattern    = regexp.MustCompile(`^[a-zA-Z0-9_+-]+(/[a-zA-Z0-9_+-]+)*$`)
	colorPattern   = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
)

func validInstallUsername(name string) bool {
	return accountPattern.MatchString(name) && name != "root" && name != "artix"
}

func validateInstallOptions(o installOptions) error {
	if !validInstallUsername(o.Username) {
		return fmt.Errorf("choose a valid username other than root or artix")
	}
	if len(o.Password) < 8 || len(o.Password) > 256 || strings.ContainsAny(o.Password, "\r\n\x00") {
		return fmt.Errorf("password must contain 8 to 256 bytes and no line breaks")
	}
	if !hostPattern.MatchString(o.Hostname) || !zonePattern.MatchString(o.Timezone) || !zonePattern.MatchString(o.Keyboard) || strings.Contains(o.Keyboard, "/") {
		return fmt.Errorf("invalid hostname, timezone or keyboard map")
	}
	for _, c := range []string{o.Background, o.Foreground, o.Accent} {
		if !colorPattern.MatchString(c) {
			return fmt.Errorf("theme colors must use #RRGGBB")
		}
	}
	return nil
}

func installCommand(input, name string, args ...string) error {
	cmd := exec.Command("/usr/bin/"+name, args...)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=/root", "LC_ALL=C"}
	if input != "" {
		cmd.Stdin = strings.NewReader(input)
	}
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s failed: %w", name, err)
	}
	return nil
}

func configureInstalled(target, rootUUID string, o installOptions) error {
	write := func(name, value string) error {
		return os.WriteFile(filepath.Join(target, name), []byte(value), 0644)
	}
	inside := func(input, program string, args ...string) error {
		return installCommand(input, "chroot", append([]string{target, "/usr/bin/" + program}, args...)...)
	}
	if err := inside("", "userdel", "-rf", "artix"); err != nil {
		return err
	}
	if err := inside("", "useradd", "-m", "-G", "wheel,seat", "-s", "/usr/bin/fish", o.Username); err != nil {
		return err
	}
	if err := inside(o.Username+":"+o.Password+"\n", "chpasswd"); err != nil {
		return err
	}
	if err := inside("", "passwd", "-l", "root"); err != nil {
		return err
	}
	for _, name := range []string{
		"etc/profile.d/rice-live.sh", "etc/runit/sv/agetty-tty1/conf", "usr/share/applications/rice-install.desktop",
		"etc/runit/runsvdir/default/agetty-tty2", "etc/runit/runsvdir/default/pacman-init", "etc/sudoers.d/g_wheel",
		"etc/rc/sysinit/98-live",
	} {
		if err := os.Remove(filepath.Join(target, name)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	if err := os.Symlink("../../sv/ly", filepath.Join(target, "etc/runit/runsvdir/default/ly")); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(target, "etc/localtime")); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := os.Symlink("../usr/share/zoneinfo/"+o.Timezone, filepath.Join(target, "etc/localtime")); err != nil {
		return err
	}
	for name, value := range map[string]string{
		"etc/hostname": o.Hostname + "\n", "etc/locale.conf": "LANG=en_US.UTF-8\n", "etc/vconsole.conf": "KEYMAP=" + o.Keyboard + "\n",
		"etc/locale.gen": "en_US.UTF-8 UTF-8\n", "etc/doas.conf": "permit nopass :wheel\n",
		"etc/rice/theme.conf": fmt.Sprintf("background=%s\nforeground=%s\naccent=%s\n", o.Background, o.Foreground, o.Accent),
	} {
		if err := write(name, value); err != nil {
			return err
		}
	}
	if err := inside("", "pacman", "-R", "--noconfirm", "sudo"); err != nil {
		return err
	}
	sudo := filepath.Join(target, "usr/local/bin/sudo")
	if err := os.MkdirAll(filepath.Dir(sudo), 0755); err != nil {
		return err
	}
	if err := os.Symlink("/usr/bin/doas", sudo); err != nil {
		return err
	}
	if err := installCommand("", "artix-chroot", target, "/usr/bin/pacman-key", "--init"); err != nil {
		return err
	}
	if err := installCommand("", "artix-chroot", target, "/usr/bin/pacman-key", "--populate", "artix"); err != nil {
		return err
	}
	if err := inside("", "locale-gen"); err != nil {
		return err
	}
	if err := applyTheme(target); err != nil {
		return err
	}
	lyPath := filepath.Join(target, "etc/ly/config.ini")
	ly, err := os.ReadFile(lyPath)
	if err != nil {
		return err
	}
	lyUser, lySession := "null", "null"
	if o.AutomaticallyLogin {
		lyUser, lySession = o.Username, "rice"
	}
	settings := map[string]string{
		"auto_login_user": lyUser, "auto_login_session": lySession, "tty": "2", "start_cmd": "/usr/bin/rice-ly-start",
		"full_color": "true", "box_title": "Artix", "hide_version_string": "true", "clock": "%H:%M", "text_in_center": "true",
	}
	if err := write("etc/ly/config.ini", updateSettings(string(ly), settings)); err != nil {
		return err
	}
	timeout := "no"
	if o.AutomaticallyBoot {
		timeout = "3"
	}
	return write("boot/EFI/rice/limine.conf", fmt.Sprintf(`timeout: %s
interface_branding: Artix Linux
interface_branding_color: %s
interface_help_color: %s
term_background: FF%s
term_foreground: %s
interface_help_hidden: yes
editor_enabled: no
term_margin: 32
term_margin_gradient: 4
terse: yes

/Artix
    protocol: linux
    path: boot():/vmlinuz-linux
    module_path: boot():/initramfs-linux.img
    cmdline: root=UUID=%s rw
`, timeout, o.Accent[1:], o.Accent[1:], o.Background[1:], o.Foreground[1:], rootUUID))
}

func updateSettings(original string, settings map[string]string) string {
	return updateConfig(original, "=", settings)
}

func updateConfig(original, separator string, settings map[string]string) string {
	lines := strings.Split(strings.TrimRight(original, "\n"), "\n")
	seen := make(map[string]bool, len(settings))
	for i, line := range lines {
		key, _, found := strings.Cut(line, separator)
		key = strings.TrimSpace(key)
		if value, ok := settings[key]; found && ok {
			lines[i] = formatSetting(key, separator, value)
			seen[key] = true
		}
	}
	for key, value := range settings {
		if !seen[key] {
			lines = append(lines, formatSetting(key, separator, value))
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

func formatSetting(key, separator, value string) string {
	if separator == "=" {
		return key + " = " + value
	}
	return key + separator + " " + value
}
