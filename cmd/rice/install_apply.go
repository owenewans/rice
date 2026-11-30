package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"syscall"
)

type installRequest struct {
	Plan    installPlan    `json:"plan"`
	Options installOptions `json:"options"`
}

const liveInstallRoot = "/run/artix/sfs/rootfs"

func installApply() error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("installation requires administrator authorization")
	}
	var req installRequest
	decoder := json.NewDecoder(io.LimitReader(os.Stdin, 65536))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		return fmt.Errorf("invalid reviewed installation request")
	}
	if err := validateInstallOptions(req.Options); err != nil {
		return err
	}
	lock, err := os.OpenFile("/run/rice-install.lock", os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return fmt.Errorf("an installation is already running")
	}

	const source = liveInstallRoot
	if err := exec.Command("/usr/bin/mountpoint", "-q", source).Run(); err != nil {
		return fmt.Errorf("boot the Rice live ISO before installing")
	}
	if _, err := os.Stat("/sys/firmware/efi/efivars"); err != nil {
		return fmt.Errorf("boot the live ISO in UEFI mode before installing")
	}
	for _, name := range []string{"boot/vmlinuz-linux", "usr/share/rice/boot/BOOTX64.EFI", "etc/ly/config.ini"} {
		if info, err := os.Stat(filepath.Join(source, name)); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return fmt.Errorf("live image is missing %s", name)
		}
	}
	if req.Options.NVIDIA && !nvidiaAvailable(source) {
		return fmt.Errorf("the offline NVIDIA driver does not support this system or kernel")
	}
	if info, err := os.Stat(filepath.Join(source, "usr/share/zoneinfo", req.Options.Timezone)); err != nil || info.IsDir() {
		return fmt.Errorf("unknown time zone")
	}
	set, err := listStorage()
	if err != nil {
		return err
	}
	reviewed := req.Plan
	espPath, rootPath := "", ""
	if reviewed.Mode == "manual" && len(reviewed.Operations) == 2 {
		espPath, rootPath = reviewed.Operations[0].Device, reviewed.Operations[1].Device
	}
	current, err := planStorage(set, reviewed.Disk.Path, reviewed.Mode == "erase", espPath, rootPath)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(reviewed, current) {
		return fmt.Errorf("target disk changed since review; review the storage plan again")
	}
	if current.Disk.DeviceID == "" {
		return fmt.Errorf("could not identify the target block device")
	}

	target, err := os.MkdirTemp("/run", "rice-target-")
	if err != nil {
		return err
	}
	defer os.Remove(target)
	espPoint, err := os.MkdirTemp("/run", "rice-esp-")
	if err != nil {
		return err
	}
	defer os.Remove(espPoint)
	var espNumber int
	if reviewed.Mode == "manual" {
		// Do not silently overwrite another install's kernel or EFI entry.
		if err := inspectESP(espPath, espPoint); err != nil {
			return err
		}
		for _, disk := range set {
			if disk != nil && disk.Path == reviewed.Disk.Path {
				for _, p := range disk.Children {
					if p != nil && p.Path == espPath {
						espNumber = p.Number
					}
				}
			}
		}
		if espNumber < 1 {
			return fmt.Errorf("could not identify the EFI partition number")
		}
	}
	fmt.Println("Preparing partitions…")
	if reviewed.Mode == "erase" {
		if err := installCommand("", "parted", "-s", "-a", "optimal", reviewed.Disk.Path, "mklabel", "gpt", "mkpart", "rice-esp", "fat32", "1MiB", "1025MiB", "set", "1", "esp", "on", "mkpart", "rice-root", "xfs", "1025MiB", "100%"); err != nil {
			return err
		}
		if err := installCommand("", "udevadm", "settle", "--timeout=10"); err != nil {
			return err
		}
		devices, err := listStorage()
		if err != nil {
			return err
		}
		for _, disk := range devices {
			if disk == nil || disk.Path != reviewed.Disk.Path || disk.DeviceID != reviewed.Disk.DeviceID {
				continue
			}
			for _, p := range disk.Children {
				if p == nil || p.Type != "part" || p.ReadOnly || firstMount(p) != "" || len(p.Children) != 0 {
					continue
				}
				switch {
				case p.Number == 1 && p.PartLabel == "rice-esp" && p.PartType == espType:
					espPath, espNumber = p.Path, 1
				case p.Number == 2 && p.PartLabel == "rice-root":
					rootPath = p.Path
				}
			}
		}
		if espPath == "" || rootPath == "" {
			return fmt.Errorf("new partitions did not appear as expected")
		}
		if err := installCommand("", "mkfs.fat", "-F", "32", "-n", "RICEBOOT", espPath); err != nil {
			return err
		}
	}
	if err := installCommand("", "mkfs.xfs", "-f", "-L", "rice-root", rootPath); err != nil {
		return err
	}
	if err := installCommand("", "mount", "-t", "xfs", rootPath, target); err != nil {
		return err
	}
	defer installCommand("", "umount", target)
	fmt.Println("Copying the offline system…")
	copyArgs := []string{"-aHAX", "--numeric-ids", "--one-file-system", "--exclude=/home/artix/", "--exclude=/etc/skel/.config/autostart/live-session.desktop"}
	if !req.Options.NVIDIA {
		copyArgs = append(copyArgs, "--exclude=/"+nvidiaDir+"/")
	}
	if err := installCommand("", "rsync", append(copyArgs, source+"/", target+"/")...); err != nil {
		return err
	}
	kernel := filepath.Join(target, "boot/vmlinuz-linux")
	if err := os.Rename(kernel, filepath.Join(target, "vmlinuz-linux.install")); err != nil {
		return err
	}
	boot := filepath.Join(target, "boot")
	if err := installCommand("", "mount", "-t", "vfat", "-o", "umask=0077", espPath, boot); err != nil {
		return err
	}
	defer installCommand("", "umount", boot)
	if err := installCommand("", "mv", filepath.Join(target, "vmlinuz-linux.install"), kernel); err != nil {
		return err
	}
	efiDir := filepath.Join(boot, "EFI/rice")
	if err := os.MkdirAll(efiDir, 0755); err != nil {
		return err
	}
	if err := installCommand("", "cp", filepath.Join(source, "usr/share/rice/boot/BOOTX64.EFI"), filepath.Join(efiDir, "BOOTX64.EFI")); err != nil {
		return err
	}
	rootUUID, err := fsUUID(rootPath)
	if err != nil {
		return err
	}
	bootUUID, err := fsUUID(espPath)
	if err != nil {
		return err
	}
	fstab := fmt.Sprintf("UUID=%s / xfs defaults 0 0\nUUID=%s /boot vfat umask=0077 0 2\n", rootUUID, bootUUID)
	if err := os.WriteFile(filepath.Join(target, "etc/fstab"), []byte(fstab), 0644); err != nil {
		return err
	}
	fmt.Println("Configuring the account, theme and login…")
	if err := configureInstalled(target, rootUUID, req.Options); err != nil {
		return err
	}
	if req.Options.NVIDIA {
		fmt.Println("Installing the offline NVIDIA driver…")
		if err := installNVIDIA(target); err != nil {
			return err
		}
	}
	fmt.Println("Generating the installed initramfs…")
	if err := installCommand("", "artix-chroot", target, "/usr/bin/mkinitcpio", "-P"); err != nil {
		return err
	}
	if info, err := os.Stat(filepath.Join(boot, "initramfs-linux.img")); err != nil || info.Size() == 0 {
		return fmt.Errorf("installed initramfs not found")
	}
	fmt.Println("Registering the Artix UEFI boot entry…")
	if err := installCommand("", "efibootmgr", "--create", "--disk", reviewed.Disk.Path, "--part", strconv.Itoa(espNumber), "--label", "Artix", "--loader", `\EFI\rice\BOOTX64.EFI`); err != nil {
		return err
	}
	return installCommand("", "sync", "-f", boot, target)
}

func fsUUID(path string) (string, error) {
	output, err := exec.Command("/usr/bin/blkid", "-p", "-s", "UUID", "-o", "value", path).Output()
	if err != nil {
		return "", fmt.Errorf("read filesystem UUID: %w", err)
	}
	uuid := strings.TrimSpace(string(output))
	if uuid == "" {
		return "", fmt.Errorf("filesystem UUID not found")
	}
	for _, c := range uuid {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F' || c == '-') {
			return "", fmt.Errorf("invalid filesystem UUID")
		}
	}
	return uuid, nil
}

func inspectESP(path, point string) (err error) {
	if err := installCommand("", "mount", "-t", "vfat", "-o", "ro,nosuid,nodev,noexec", path, point); err != nil {
		return err
	}
	defer func() {
		if e := installCommand("", "umount", point); err == nil {
			err = e
		}
	}()
	for _, filename := range []string{"vmlinuz-linux", "initramfs-linux.img", "initramfs-linux-fallback.img", "EFI/rice"} {
		if _, statErr := os.Lstat(filepath.Join(point, filename)); !os.IsNotExist(statErr) {
			return fmt.Errorf("existing EFI system partition contains %s; choose a different ESP", filename)
		}
	}
	return nil
}
