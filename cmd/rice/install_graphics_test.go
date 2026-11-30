package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNVIDIACompatibility(t *testing.T) {
	for _, tc := range []struct {
		name, class, vendor, device, subsystem string
		want                                   bool
	}{
		{"matching NVIDIA", "030000", "10de", "1e04", "129e", true},
		{"matching subsystem", "030200", "10de", "1e30", "129e", true},
		{"unsupported subsystem", "030000", "10de", "1e30", "129f", false},
		{"older NVIDIA", "030000", "10de", "1b80", "129e", false},
		{"non-display NVIDIA", "040300", "10de", "1e04", "129e", false},
		{"other vendor", "030000", "1002", "1e04", "129e", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			gpu := filepath.Join(root, "0000:01:00.0")
			if err := os.Mkdir(gpu, 0755); err != nil {
				t.Fatal(err)
			}
			for name, value := range map[string]string{"vendor": tc.vendor, "class": tc.class, "device": tc.device, "subsystem_vendor": "1028", "subsystem_device": tc.subsystem} {
				if err := os.WriteFile(filepath.Join(gpu, name), []byte("0x"+value+"\n"), 0644); err != nil {
					t.Fatal(err)
				}
			}
			if got := nvidiaSupported(root, "1e04\n1e30 1028 129e\n"); got != tc.want {
				t.Fatalf("NVIDIA offer = %t, want %t", got, tc.want)
			}
		})
	}
}
