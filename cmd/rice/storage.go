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
	Table       string         `json:"pttype"`
	PartType    string         `json:"parttype"`
	Filesystem  string         `json:"fstype"`
	FSVersion   string         `json:"fsver"`
	Number      int            `json:"partn"`
	PartUUID    string         `json:"partuuid"`
	PartLabel   string         `json:"partlabel"`
	TableUUID   string         `json:"ptuuid"`
	DeviceID    string         `json:"maj:min"`
	WWN         string         `json:"wwn"`
	ReadOnly    bool           `json:"ro"`
	Mountpoints []string       `json:"mountpoints"`
	Children    []*blockDevice `json:"children"`
}

type installDisk struct {
	Path      string `json:"path"`
	Size      uint64 `json:"sizeBytes"`
	Model     string `json:"model"`
	Serial    string `json:"serial"`
	DeviceID  string `json:"deviceId,omitempty"`
	WWN       string `json:"wwn,omitempty"`
	TableUUID string `json:"tableUuid,omitempty"`
	Reason    string `json:"ineligibleReason,omitempty"`
}

type partitionInventory struct {
	Path       string `json:"path"`
	Size       uint64 `json:"sizeBytes"`
	Filesystem string `json:"filesystem"`
	FSVersion  string `json:"fsVersion"`
	PartType   string `json:"partType"`
	ReadOnly   bool   `json:"readOnly"`
	InUse      bool   `json:"inUse"`
}

type diskInventory struct {
	installDisk
	PartitionTable string               `json:"partitionTable"`
	Partitions     []partitionInventory `json:"partitions,omitempty"`
}

func listStorage() ([]*blockDevice, error) {
	cmd := exec.Command("lsblk", "--json", "--bytes", "--tree", "--output", "PATH,TYPE,SIZE,MODEL,SERIAL,RO,MOUNTPOINTS,PTTYPE,PARTTYPE,FSTYPE,FSVER,PARTN,PARTUUID,PARTLABEL,PTUUID,MAJ:MIN,WWN")
	cmd.Stderr = os.Stderr
	raw, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("list installation disks: %w", err)
	}
	var data struct {
		Devices []*blockDevice `json:"blockdevices"`
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, fmt.Errorf("decode block devices: %w", err)
	}
	return data.Devices, nil
}

func showStorage() error {
	devices, err := listStorage()
	if err != nil {
		return err
	}
	disks := make([]diskInventory, 0, len(devices))
	for _, d := range devices {
		if d == nil || d.Type != "disk" || d.Path == "" {
			continue
		}
		disk := diskInventory{installDisk: diskSummary(d), PartitionTable: d.Table}
		for _, p := range d.Children {
			if p != nil && p.Type == "part" {
				disk.Partitions = append(disk.Partitions, partitionInventory{
					Path: p.Path, Size: p.Size, Filesystem: p.Filesystem, FSVersion: p.FSVersion,
					PartType: p.PartType, ReadOnly: p.ReadOnly, InUse: firstMount(p) != "" || len(p.Children) != 0,
				})
			}
		}
		disks = append(disks, disk)
	}
	return writeJSON(disks)
}

func diskSummary(d *blockDevice) installDisk {
	disk := installDisk{Path: d.Path, Size: d.Size, Model: d.Model, Serial: d.Serial, DeviceID: d.DeviceID, WWN: d.WWN, TableUUID: d.TableUUID}
	switch {
	case d.ReadOnly:
		disk.Reason = "Disk is read-only"
	case d.Size == 0:
		disk.Reason = "Disk capacity could not be determined"
	default:
		if mount := firstMount(d); mount != "" {
			disk.Reason = "Disk or one of its volumes is in use at " + mount
		}
		if disk.Reason == "" {
			for _, child := range d.Children {
				if child != nil && (child.Type != "part" || len(child.Children) != 0) {
					disk.Reason = "Disk has an active stacked volume"
					break
				}
			}
		}
	}
	return disk
}

func writeJSON(value any) error {
	out := json.NewEncoder(os.Stdout)
	out.SetIndent("", "  ")
	return out.Encode(value)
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
