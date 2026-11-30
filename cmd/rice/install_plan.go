package main

import (
	"flag"
	"fmt"
	"strings"
)

const (
	gib             = 1024 * 1024 * 1024
	minRootBytes    = 12 * gib
	espType         = "c12a7328-f81f-11d2-ba4b-00a0c93ec93b"
	minimumESPBytes = 512 * 1024 * 1024
)

type storageOperation struct {
	Device     string `json:"device"`
	Partition  string `json:"partition,omitempty"`
	Mountpoint string `json:"mountpoint,omitempty"`
	Filesystem string `json:"filesystem,omitempty"`
	Action     string `json:"action"`
	PartUUID   string `json:"partUuid,omitempty"`
}

type installPlan struct {
	Mode       string             `json:"mode"`
	Disk       installDisk        `json:"disk"`
	Operations []storageOperation `json:"operations"`
}

func showPlan(args []string) error {
	flags := flag.NewFlagSet("rice install plan", flag.ContinueOnError)
	disk := flags.String("disk", "", "Target disk path")
	erase := flags.Bool("erase-disk", false, "Review replacing the entire partition table")
	esp := flags.String("esp", "", "Existing EFI system partition to preserve")
	root := flags.String("root-partition", "", "Existing partition to format as XFS")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *disk == "" || flags.NArg() != 0 || (*erase && (*esp != "" || *root != "")) || (!*erase && (*esp == "" || *root == "")) {
		return fmt.Errorf("specify --disk DEVICE and either --erase-disk or --esp PARTITION --root-partition PARTITION")
	}
	devices, err := listStorage()
	if err != nil {
		return err
	}
	plan, err := planStorage(devices, *disk, *erase, *esp, *root)
	if err != nil {
		return err
	}
	return writeJSON(plan)
}

func planStorage(devices []*blockDevice, path string, erase bool, espPath, rootPath string) (installPlan, error) {
	var disk *blockDevice
	for _, device := range devices {
		if device != nil && device.Type == "disk" && device.Path == path {
			disk = device
			break
		}
	}
	if disk == nil {
		return installPlan{}, fmt.Errorf("target disk %q was not found", path)
	}
	plan := installPlan{Disk: diskSummary(disk)}
	if plan.Disk.Reason != "" {
		return installPlan{}, fmt.Errorf("%s: %s", disk.Path, plan.Disk.Reason)
	}
	if erase {
		if disk.Size < minRootBytes+2*gib {
			return installPlan{}, fmt.Errorf("target disk must have at least %d GiB", (minRootBytes+2*gib)/gib)
		}
		plan.Mode = "erase"
		plan.Operations = []storageOperation{
			{Device: disk.Path, Action: "replace-partition-table-with-gpt"},
			{Device: disk.Path, Partition: "1 GiB EFI system partition", Mountpoint: "/boot", Filesystem: "fat32", Action: "create-and-format"},
			{Device: disk.Path, Partition: "remaining space", Mountpoint: "/", Filesystem: "xfs", Action: "create-and-format"},
		}
		return plan, nil
	}
	if disk.Table != "gpt" || espPath == rootPath {
		return installPlan{}, fmt.Errorf("manual mode requires two distinct partitions on a GPT disk")
	}
	var esp, root *blockDevice
	for _, part := range disk.Children {
		if part == nil || part.Type != "part" {
			continue
		}
		switch part.Path {
		case espPath:
			esp = part
		case rootPath:
			root = part
		}
	}
	if esp == nil || root == nil || esp.ReadOnly || root.ReadOnly || len(esp.Children) != 0 || len(root.Children) != 0 {
		return installPlan{}, fmt.Errorf("select two writable, unused partitions on the target disk")
	}
	if !strings.EqualFold(esp.PartType, espType) || esp.Filesystem != "vfat" || esp.FSVersion != "FAT32" || esp.Size < minimumESPBytes {
		return installPlan{}, fmt.Errorf("the EFI system partition must be FAT32 and at least 512 MiB")
	}
	if strings.EqualFold(root.PartType, espType) || root.Size < minRootBytes {
		return installPlan{}, fmt.Errorf("the root partition must not be an ESP and must be at least %d GiB", minRootBytes/gib)
	}
	plan.Mode = "manual"
	plan.Operations = []storageOperation{
		{Device: esp.Path, Mountpoint: "/boot", Filesystem: "fat32", Action: "preserve", PartUUID: esp.PartUUID},
		{Device: root.Path, Mountpoint: "/", Filesystem: "xfs", Action: "format", PartUUID: root.PartUUID},
	}
	return plan, nil
}
