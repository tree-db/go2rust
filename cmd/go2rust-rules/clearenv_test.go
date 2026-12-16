package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestClearenvExecutable(t *testing.T) {
	if os.Getenv("GO2RUST_TEST_EXECUTABLES") != "1" {
		t.Skip("set GO2RUST_TEST_EXECUTABLES=1 to run the translated fixture")
	}
	src, err := filepath.Abs("testdata/clearenv")
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	out := filepath.Join(tmp, "clearenv")
	if err := run(src, out, "", filepath.Join(tmp, "cache")); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("cargo", "build", "--quiet", "--target-dir", filepath.Join(tmp, "target"))
	cmd.Dir = out
	if log, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("cargo build: %v\n%s", err, log)
	}
	got, err := exec.Command(filepath.Join(tmp, "target", "debug", "clearenv")).CombinedOutput()
	if err != nil || string(got) != "ok\n" {
		t.Fatalf("translated Clearenv output %q, status %v", got, err)
	}
}
