package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

var errInstallCanceled = errors.New("installation canceled")

func installWizard() error {
	if os.Geteuid() == 0 {
		return fmt.Errorf("launch the installer as the live desktop user, not root")
	}
	err := runInstallerPages()
	if errors.Is(err, errInstallCanceled) {
		return nil
	}
	if err != nil {
		_, _ = installerDialog("--image=dialog-error", "--text="+escapeMarkup(err.Error()), "--button=Close:0")
	}
	return err
}

func runInstallerPages() error {
	devices, err := listStorage()
	if err != nil {
		return err
	}
	args := []string{"--list", "--width=800", "--height=400", "--text=Select a disk for Artix. No changes are made until you confirm the review.", "--column=Device", "--column=Size", "--column=Model", "--column=Serial number", "--print-column=1", "--separator=|"}
	firstRow := len(args)
	for _, d := range devices {
		if d != nil && d.Type == "disk" && d.Size >= minRootBytes && diskSummary(d).Reason == "" {
			args = append(args, d.Path, fmt.Sprintf("%.1f GiB", float64(d.Size)/gib), d.Model, d.Serial)
		}
	}
	if len(args) == firstRow {
		return fmt.Errorf("no eligible disk found; unmount the target disk and try again")
	}
	disk, err := installerDialog(args...)
	if err != nil {
		return err
	}
	disk = strings.TrimSuffix(disk, "|")
	mode, err := installerDialog("--list", "--width=520", "--height=250", "--text=Choose how to partition the disk.", "--column=Mode", "--column=Effect", "--print-column=1", "--separator=|", "Erase disk", "Delete every partition on the selected disk", "Use existing partitions", "Preserve the EFI partition and format only the selected root partition")
	if err != nil {
		return err
	}
	esp, root := "", ""
	erase := strings.TrimSuffix(mode, "|") == "Erase disk"
	if !erase {
		for _, d := range devices {
			if d == nil || d.Path != disk {
				continue
			}
			if d.Table != "gpt" {
				return fmt.Errorf("manual mode requires an existing GPT partition table")
			}
			parts := d.Children
			esp, err = chooseInstallPartition("Select the FAT32 EFI partition to preserve.", parts, func(p *blockDevice) bool {
				return p.PartType == espType && p.Filesystem == "vfat" && p.FSVersion == "FAT32" && p.Size >= minimumESPBytes
			})
			if err != nil {
				return err
			}
			root, err = chooseInstallPartition("Select the partition to ERASE and format as XFS.", parts, func(p *blockDevice) bool { return p.Path != esp && p.PartType != espType && p.Size >= minRootBytes })
			if err != nil {
				return err
			}
		}
	}
	plan, err := planStorage(devices, disk, erase, esp, root)
	if err != nil {
		return err
	}
	graphicsField, graphicsChoices := "--field=Graphics driver:RO", mesaLabel
	if nvidiaAvailable(liveInstallRoot) {
		graphicsField, graphicsChoices = "--field=Graphics driver:CB", mesaLabel+"!"+nvidiaLabel
	}
	out, err := installerDialog("--form", "--width=560", "--text=System and user account", "--field=Username", "", "--field=Password:H", "", "--field=Confirm password:H", "", "--field=Computer name", "artix", "--field=Time zone", "UTC", "--field=Console keymap", "us", graphicsField, graphicsChoices)
	if err != nil {
		return err
	}
	fields := strings.Split(strings.TrimSuffix(out, "|"), "|")
	if len(fields) != 7 || fields[1] != fields[2] {
		return fmt.Errorf("password entries differ or contain the unsupported character |")
	}
	o := installOptions{Username: fields[0], Password: fields[1], Hostname: fields[3], Timezone: fields[4], Keyboard: fields[5], NVIDIA: fields[6] == nvidiaLabel}
	out, err = installerDialog("--form", "--width=530", "--text=Appearance and startup", "--field=Background", "#16121F", "--field=Foreground", "#EDE7F6", "--field=Accent", "#A78BFA", "--field=Automatically boot Artix:CHK", "TRUE", "--field=Automatically log in (no password at startup):CHK", "FALSE")
	if err != nil {
		return err
	}
	fields = strings.Split(strings.TrimSuffix(out, "|"), "|")
	if len(fields) != 5 {
		return fmt.Errorf("invalid appearance or startup settings")
	}
	o.Background, o.Foreground, o.Accent = fields[0], fields[1], fields[2]
	o.AutomaticallyBoot, o.AutomaticallyLogin = fields[3] == "TRUE", fields[4] == "TRUE"
	if err := validateInstallOptions(o); err != nil {
		return err
	}
	var review strings.Builder
	fmt.Fprintf(&review, "Disk: %s — %s — %.1f GiB (%s)\n", plan.Disk.Path, plan.Disk.Model, float64(plan.Disk.Size)/gib, plan.Disk.Serial)
	if erase {
		review.WriteString("WARNING: Every partition on this disk will be erased.\n")
	}
	for _, op := range plan.Operations {
		fmt.Fprintf(&review, "\n%s: %s %s %s %s", op.Action, op.Device, op.Partition, op.Filesystem, op.Mountpoint)
	}
	fmt.Fprintf(&review, "\n\nAccount: %s on %s\nTime zone: %s — Keyboard: %s\nGraphics: %s\nTheme: %s / %s / %s\nAutomatically boot Artix: %t\nAutomatically log in: %t", o.Username, o.Hostname, o.Timezone, o.Keyboard, graphicsLabel(o.NVIDIA), o.Background, o.Foreground, o.Accent, o.AutomaticallyBoot, o.AutomaticallyLogin)
	if _, err := installerDialog("--image=dialog-warning", "--width=640", "--text="+escapeMarkup(review.String()), "--button=Cancel:1", "--button=Install Artix:0"); err != nil {
		return err
	}
	return executeInstaller(installRequest{Plan: plan, Options: o})
}

func chooseInstallPartition(prompt string, parts []*blockDevice, keep func(*blockDevice) bool) (string, error) {
	args := []string{"--list", "--width=560", "--height=280", "--text=" + prompt, "--column=Partition", "--column=Size", "--column=Filesystem", "--print-column=1", "--separator=|"}
	for _, p := range parts {
		if p != nil && p.Type == "part" && !p.ReadOnly && len(p.Children) == 0 && firstMount(p) == "" && keep(p) {
			args = append(args, p.Path, fmt.Sprintf("%.1f GiB", float64(p.Size)/gib), p.Filesystem)
		}
	}
	if len(args) == 9 {
		return "", fmt.Errorf("no eligible partition: %s", prompt)
	}
	out, err := installerDialog(args...)
	return strings.TrimSuffix(out, "|"), err
}

func installerDialog(args ...string) (string, error) {
	cmd := installerCommand(args...)
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && (exit.ExitCode() == 1 || exit.ExitCode() == 252) {
			return "", errInstallCanceled
		}
		return "", fmt.Errorf("installer dialog failed: %w", err)
	}
	return strings.TrimRight(string(out), "\r\n"), nil
}

func installerCommand(args ...string) *exec.Cmd {
	cmd := exec.Command("yad", append([]string{"--title=Install Artix", "--window-icon=system-software-install", "--center", "--css=/usr/share/rice/installer/material.css"}, args...)...)
	cmd.Env = append(os.Environ(), "GTK_THEME=Adwaita:dark")
	return cmd
}

func escapeMarkup(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

func executeInstaller(req installRequest) error {
	data, err := json.Marshal(req)
	if err != nil {
		return err
	}
	cmd := exec.Command("/usr/bin/doas", "-n", "/usr/bin/rice", "install", "apply")
	cmd.Stdin = bytes.NewReader(data)
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = cmd.Stdout
	var log bytes.Buffer
	progress := installerCommand("--title=Installing Artix", "--width=820", "--height=500", "--text-info", "--tail", "--no-buttons", "--no-escape", "--fixed")
	// Keep a pipe to the text window but continue logging if the user closes it.
	viewer, viewerErr := progress.StdinPipe()
	if viewerErr != nil {
		return viewerErr
	}
	if err := progress.Start(); err != nil {
		_ = viewer.Close()
		return err
	}
	if err := cmd.Start(); err != nil {
		_ = viewer.Close()
		_ = progress.Process.Kill()
		_ = progress.Wait()
		return err
	}
	buf := make([]byte, 4096)
	for {
		n, e := pipe.Read(buf)
		if n != 0 {
			log.Write(buf[:n])
			_, _ = viewer.Write(buf[:n])
		}
		if e != nil {
			break
		}
	}
	err = cmd.Wait()
	_ = viewer.Close()
	_ = progress.Process.Kill()
	_ = progress.Wait()
	if err != nil {
		return fmt.Errorf("installation failed: %w\n\n%s", err, log.String())
	}
	_, err = installerDialog("--image=dialog-information", "--text=Installation complete. Restart and remove the live USB.", "--button=Close:0")
	return err
}
