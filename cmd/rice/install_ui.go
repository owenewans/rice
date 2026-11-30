package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

var errInstallCanceled = errors.New("installation canceled")

func installWizard() error {
	if os.Geteuid() == 0 {
		return fmt.Errorf("launch the installer as the live desktop user, not root")
	}
	err := runInstallerTUI()
	if errors.Is(err, errInstallCanceled) {
		fmt.Println("\nInstallation canceled.")
		return nil
	}
	return err
}

func runInstallerTUI() error {
	devices, err := listStorage()
	if err != nil {
		return err
	}
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("\033[1;35m=== Artix Linux Installer ===\033[0m")
	fmt.Println()

	type diskOption struct {
		device *blockDevice
		path   string
		desc   string
	}
	var eligible []diskOption
	for _, d := range devices {
		if d != nil && d.Type == "disk" && d.Size >= minRootBytes && diskSummary(d).Reason == "" {
			desc := fmt.Sprintf("%-12s %8.1f GiB  %s", d.Path, float64(d.Size)/gib, d.Model)
			eligible = append(eligible, diskOption{device: d, path: d.Path, desc: desc})
		}
	}
	if len(eligible) == 0 {
		return fmt.Errorf("no eligible disk found; unmount the target disk and try again")
	}

	fmt.Println("\033[1mSelect a disk for Artix:\033[0m")
	for i, opt := range eligible {
		fmt.Printf("  \033[1;36m%d)\033[0m %s\n", i+1, opt.desc)
	}
	fmt.Println()

	selectedDisk := ""
	if len(eligible) == 1 {
		selectedDisk = eligible[0].path
		fmt.Printf("Using available disk: \033[1m%s\033[0m\n\n", selectedDisk)
	} else {
		for {
			choiceStr := promptInput(reader, "Select disk number [1]", "1")
			idx, err := strconv.Atoi(choiceStr)
			if err == nil && idx >= 1 && idx <= len(eligible) {
				selectedDisk = eligible[idx-1].path
				break
			}
			fmt.Printf("Invalid choice. Please enter a number between 1 and %d.\n", len(eligible))
		}
	}

	fmt.Println("\033[1mPartitioning mode:\033[0m")
	fmt.Println("  \033[1;36m1)\033[0m Erase entire disk (Automatic)")
	fmt.Println("  \033[1;36m2)\033[0m Use existing partitions (Manual ESP & Root)")
	fmt.Println()

	modeChoice := promptInput(reader, "Select partitioning mode [1]", "1")
	erase := modeChoice != "2"

	esp, root := "", ""
	if !erase {
		for _, d := range devices {
			if d == nil || d.Path != selectedDisk {
				continue
			}
			if d.Table != "gpt" {
				return fmt.Errorf("manual mode requires an existing GPT partition table")
			}
			parts := d.Children
			esp, err = choosePartitionTUI(reader, "Select the FAT32 EFI partition to preserve:", parts, func(p *blockDevice) bool {
				return p.PartType == espType && p.Filesystem == "vfat" && p.FSVersion == "FAT32" && p.Size >= minimumESPBytes
			})
			if err != nil {
				return err
			}
			root, err = choosePartitionTUI(reader, "Select the partition to format as root (XFS):", parts, func(p *blockDevice) bool {
				return p.Path != esp && p.PartType != espType && p.Size >= minRootBytes
			})
			if err != nil {
				return err
			}
		}
	}

	plan, err := planStorage(devices, selectedDisk, erase, esp, root)
	if err != nil {
		return err
	}

	fmt.Println("\n\033[1mUser account & system settings:\033[0m")
	username := promptInput(reader, "Username [user]", "user")
	for {
		if validInstallUsername(username) {
			break
		}
		fmt.Println("Choose a lowercase username other than root or artix.")
		username = promptInput(reader, "Username [user]", "user")
	}

	var password string
	for {
		p1, err := promptPassword(reader, "Password: ")
		if err != nil {
			return err
		}
		if len(p1) < 8 || len(p1) > 256 {
			fmt.Println("Password must be between 8 and 256 characters.")
			continue
		}
		p2, err := promptPassword(reader, "Confirm password: ")
		if err != nil {
			return err
		}
		if p1 != p2 {
			fmt.Println("Passwords do not match. Please try again.")
			continue
		}
		password = p1
		break
	}

	hostname := promptInput(reader, "Computer name [artix]", "artix")
	timezone := promptInput(reader, "Time zone [UTC]", "UTC")
	keymap := promptInput(reader, "Console keymap [us]", "us")

	nvidia := nvidiaAvailable(liveInstallRoot)

	fmt.Println("\n\033[1mStartup settings:\033[0m")
	autobootInput := promptInput(reader, "Automatically boot Artix without delay? [Y/n]", "y")
	autoboot := strings.ToLower(autobootInput) != "n"

	autologinInput := promptInput(reader, "Automatically log in without password? [y/N]", "n")
	autologin := strings.ToLower(autologinInput) == "y"

	o := installOptions{
		Username:           username,
		Password:           password,
		Hostname:           hostname,
		Timezone:           timezone,
		Keyboard:           keymap,
		NVIDIA:             nvidia,
		Background:         "#16121F",
		Foreground:         "#EDE7F6",
		Accent:             "#A78BFA",
		AutomaticallyBoot:  autoboot,
		AutomaticallyLogin: autologin,
	}

	if err := validateInstallOptions(o); err != nil {
		return err
	}

	fmt.Println("\n\033[1;33m=== Installation Summary ===\033[0m")
	fmt.Printf("Disk:        %s (%.1f GiB, %s)\n", plan.Disk.Path, float64(plan.Disk.Size)/gib, plan.Disk.Model)
	if erase {
		fmt.Println("Mode:        Erase disk (all partitions on target disk will be replaced)")
	} else {
		fmt.Printf("Mode:        Manual (ESP: %s, Root: %s)\n", esp, root)
	}
	fmt.Printf("User:        %s on %s\n", o.Username, o.Hostname)
	fmt.Printf("Locale:      Timezone %s, Keymap %s\n", o.Timezone, o.Keyboard)
	fmt.Printf("Graphics:    %s\n", graphicsLabel(o.NVIDIA))
	fmt.Printf("Autoboot:    %t\n", o.AutomaticallyBoot)
	fmt.Printf("Autologin:   %t\n", o.AutomaticallyLogin)
	fmt.Println()

	confirm := promptInput(reader, "Proceed with installation? [y/N]", "n")
	if strings.ToLower(confirm) != "y" {
		return errInstallCanceled
	}

	return executeInstallerTUI(installRequest{Plan: plan, Options: o})
}

func choosePartitionTUI(reader *bufio.Reader, prompt string, parts []*blockDevice, keep func(*blockDevice) bool) (string, error) {
	type partOpt struct {
		path string
		desc string
	}
	var eligible []partOpt
	for _, p := range parts {
		if p != nil && p.Type == "part" && !p.ReadOnly && len(p.Children) == 0 && firstMount(p) == "" && keep(p) {
			desc := fmt.Sprintf("%-14s %8.1f GiB  %s", p.Path, float64(p.Size)/gib, p.Filesystem)
			eligible = append(eligible, partOpt{path: p.Path, desc: desc})
		}
	}
	if len(eligible) == 0 {
		return "", fmt.Errorf("no eligible partition for: %s", prompt)
	}
	fmt.Println("\033[1m" + prompt + "\033[0m")
	for i, opt := range eligible {
		fmt.Printf("  \033[1;36m%d)\033[0m %s\n", i+1, opt.desc)
	}
	for {
		choice := promptInput(reader, "Select partition number [1]", "1")
		idx, err := strconv.Atoi(choice)
		if err == nil && idx >= 1 && idx <= len(eligible) {
			return eligible[idx-1].path, nil
		}
		fmt.Printf("Invalid choice. Please enter a number between 1 and %d.\n", len(eligible))
	}
}

func promptInput(reader *bufio.Reader, prompt, defaultVal string) string {
	fmt.Printf("%s: ", prompt)
	line, err := reader.ReadString('\n')
	if err != nil && len(line) == 0 {
		return defaultVal
	}
	val := strings.TrimSpace(line)
	if val == "" {
		return defaultVal
	}
	return val
}

func promptPassword(reader *bufio.Reader, prompt string) (password string, err error) {
	stty := func(arg string) *exec.Cmd {
		cmd := exec.Command("/usr/bin/stty", arg)
		cmd.Stdin = os.Stdin
		return cmd
	}
	state, err := stty("-g").Output()
	if err != nil {
		return "", fmt.Errorf("password entry requires a terminal: %w", err)
	}
	if err := stty("-echo").Run(); err != nil {
		return "", fmt.Errorf("disable password echo: %w", err)
	}
	defer func() {
		if restoreErr := stty(strings.TrimSpace(string(state))).Run(); restoreErr != nil && err == nil {
			err = fmt.Errorf("restore terminal settings: %w", restoreErr)
		}
		fmt.Println()
	}()
	fmt.Print(prompt)
	line, err := reader.ReadString('\n')
	return strings.TrimRight(line, "\r\n"), err
}

func executeInstallerTUI(req installRequest) error {
	data, err := json.Marshal(req)
	if err != nil {
		return err
	}
	fmt.Println("\n\033[1;35mStarting installation...\033[0m")
	cmd := exec.Command("/usr/bin/doas", "-n", "/usr/bin/rice", "install", "apply")
	cmd.Stdin = bytes.NewReader(data)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("installation failed: %w", err)
	}

	fmt.Println("\n\033[1;32mInstallation complete! You can now reboot and remove the live installation media.\033[0m")
	return nil
}
