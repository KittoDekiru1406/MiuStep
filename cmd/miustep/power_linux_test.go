package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBatteryScope(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "BAT0")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	write := func(field, value string) {
		if err := os.WriteFile(filepath.Join(dir, field), []byte(value+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("type", "Battery")
	write("status", "Discharging")
	write("scope", "Device")
	if discharging(root) {
		t.Fatal("a peripheral should not select balanced mode")
	}
	write("scope", "System")
	if !discharging(root) {
		t.Fatal("missed a battery")
	}
	write("status", "Charging")
	if discharging(root) {
		t.Fatal("charging")
	}
}
