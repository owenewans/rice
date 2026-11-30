package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
)

type blockDevice struct {
	Path        string         `json:"path"`
	Type        string         `json:"type"`
	Size        uint64         `json:"size"`
	Model       string         `json:"model"`
	Serial      string         `json:"serial"`
	ReadOnly    bool           `json:"ro"`
	Mountpoints []string       `json:"mountpoints"`
	Children    []*blockDevice `json:"children"`
}

type installDisk struct {
	Path   string `json:"path"`
	Size   uint64 `json:"sizeBytes"`
	Model  string `json:"model"`
	Serial string `json:"serial"`
	Reason string `json:"ineligibleReason,omitempty"`
}

func showStorage() error {
	cmd := exec.Command("lsblk", "--json", "--bytes", "--tree", "--output", "PATH,TYPE,SIZE,MODEL,SERIAL,RO,MOUNTPOINTS")
	cmd.Stderr = os.Stderr
	raw, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("list installation disks: %w", err)
	}
	var data struct {
		Devices []*blockDevice `json:"blockdevices"`
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		return fmt.Errorf("decode block devices: %w", err)
	}
	disks := make([]installDisk, 0, len(data.Devices))
	for _, d := range data.Devices {
		if d == nil || d.Type != "disk" || d.Path == "" {
			continue
		}
		disk := installDisk{Path: d.Path, Size: d.Size, Model: d.Model, Serial: d.Serial}
		switch {
		case d.ReadOnly:
			disk.Reason = "Disk is read-only"
		case d.Size == 0:
			disk.Reason = "Disk capacity could not be determined"
		default:
			if mount := firstMount(d); mount != "" {
				disk.Reason = "Disk or one of its volumes is in use at " + mount
			}
		}
		disks = append(disks, disk)
	}
	out := json.NewEncoder(os.Stdout)
	out.SetIndent("", "  ")
	return out.Encode(disks)
}

func firstMount(d *blockDevice) string {
	for _, mount := range d.Mountpoints {
		if mount != "" {
			return mount
		}
	}
	for _, child := range d.Children {
		if child != nil {
			if mount := firstMount(child); mount != "" {
				return mount
			}
		}
	}
	return ""
}
