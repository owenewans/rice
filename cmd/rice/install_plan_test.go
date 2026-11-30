package main

import "testing"

func TestInstallStoragePlan(t *testing.T) {
	esp := &blockDevice{Path: "/dev/vda1", Type: "part", Size: gib, PartType: espType, Filesystem: "vfat", FSVersion: "FAT32"}
	root := &blockDevice{Path: "/dev/vda2", Type: "part", Size: 19 * gib}
	disk := &blockDevice{Path: "/dev/vda", Type: "disk", Table: "gpt", Size: 20 * gib, Children: []*blockDevice{esp, root}}
	devices := []*blockDevice{disk}
	manual, err := planStorage(devices, disk.Path, false, esp.Path, root.Path)
	if err != nil {
		t.Fatal(err)
	}
	if len(manual.Operations) != 2 || manual.Operations[0].Action != "preserve" || manual.Operations[0].Device != esp.Path || manual.Operations[1].Action != "format" || manual.Operations[1].Device != root.Path {
		t.Fatalf("manual plan must preserve the ESP and format only the root: %+v", manual)
	}
	erase, err := planStorage(devices, disk.Path, true, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(erase.Operations) != 3 || erase.Operations[0].Action != "replace-partition-table-with-gpt" || erase.Operations[1].Filesystem != "fat32" || erase.Operations[2].Filesystem != "xfs" {
		t.Fatalf("erase plan must disclose partition table replacement and both formats: %+v", erase)
	}
	if _, err := planStorage(devices, disk.Path, false, esp.Path, "/dev/vdb2"); err == nil {
		t.Fatal("manual plan accepted a partition on a different disk")
	}
	esp.Mountpoints = []string{"/run/artix/bootmnt"}
	for _, erase := range []bool{false, true} {
		if _, err := planStorage(devices, disk.Path, erase, esp.Path, root.Path); err == nil {
			t.Fatalf("plan accepted live media (erase=%v)", erase)
		}
	}
}
