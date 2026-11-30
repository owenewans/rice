package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	mesaLabel   = "Mesa (Intel / AMD / NVIDIA Nouveau + NVK)"
	nvidiaLabel = "NVIDIA (open kernel modules)"
	nvidiaDir   = "usr/share/rice/nvidia"
)

func graphicsLabel(nvidia bool) string {
	if nvidia {
		return nvidiaLabel
	}
	return mesaLabel
}

func nvidiaAvailable(source string) bool {
	dir := filepath.Join(source, nvidiaDir)
	release, err := os.ReadFile(filepath.Join(dir, "kernel-release"))
	if err != nil {
		return false
	}
	current, err := os.ReadFile("/proc/sys/kernel/osrelease")
	if err != nil || strings.TrimSpace(string(release)) != strings.TrimSpace(string(current)) {
		return false
	}
	ids, err := os.ReadFile(filepath.Join(dir, "pci-ids"))
	return err == nil && nvidiaSupported("/sys/bus/pci/devices", string(ids))
}

func nvidiaSupported(sysfs, ids string) bool {
	supported := make(map[string]bool)
	for rule := range strings.Lines(ids) {
		supported[strings.TrimSpace(rule)] = true
	}
	devices, err := os.ReadDir(sysfs)
	if err != nil {
		return false
	}
	found := false
	for _, d := range devices {
		read := func(name string) string {
			data, err := os.ReadFile(filepath.Join(sysfs, d.Name(), name))
			if err != nil {
				return ""
			}
			return strings.TrimPrefix(strings.TrimSpace(string(data)), "0x")
		}
		if read("vendor") != "10de" || !strings.HasPrefix(read("class"), "03") {
			continue
		}
		device := read("device")
		if len(device) != 4 || (!supported[device] && !supported[device+" "+read("subsystem_vendor")+" "+read("subsystem_device")]) {
			return false
		}
		found = true
	}
	return found
}

func installNVIDIA(target string) error {
	dir := filepath.Join(target, nvidiaDir)
	files, err := filepath.Glob(filepath.Join(dir, "*.pkg.tar.zst"))
	if err != nil || len(files) == 0 {
		return fmt.Errorf("offline NVIDIA packages not found")
	}
	args := []string{target, "/usr/bin/pacman", "-U", "--noconfirm"}
	for _, file := range files {
		if _, err := os.Stat(file + ".sig"); err != nil {
			return err
		}
		args = append(args, "/"+nvidiaDir+"/"+filepath.Base(file))
	}
	if err := installCommand("", "artix-chroot", args...); err != nil {
		return err
	}
	return os.RemoveAll(dir)
}
