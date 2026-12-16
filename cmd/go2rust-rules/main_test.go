package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"

	"go2rust/rules"
)

func TestReflectErrorTypeInit(t *testing.T) {
	src, err := filepath.Abs("testdata/reflect_error_type_init")
	if err != nil {
		t.Fatal(err)
	}
	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: src}, "internal/abi")
	if err != nil {
		t.Fatal(err)
	}
	if len(pkgs) != 1 || packages.PrintErrors(pkgs) != 0 {
		t.Fatal("could not load internal/abi")
	}
	wantFeature := pkgs[0].Types.Scope().Lookup("TFlagDirectIface") != nil

	tmp := t.TempDir()
	out := filepath.Join(tmp, "reflect_error_type_init")
	cache := filepath.Join(tmp, "cache")
	if err := run(src, out, "", cache); err != nil {
		t.Fatal(err)
	}
	manifest, err := os.ReadFile(filepath.Join(cache, goVersion(), rules.CrateName("internal/abi"), "Cargo.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Contains(string(manifest), `features = ["abi-direct-iface-tflag"]`); got != wantFeature {
		t.Fatalf("internal/abi manifest has runtime TFlag feature = %v, want %v:\n%s", got, wantFeature, manifest)
	}

	t.Run("executable", func(t *testing.T) {
		if os.Getenv("GO2RUST_TEST_EXECUTABLES") != "1" {
			t.Skip("set GO2RUST_TEST_EXECUTABLES=1 to build and run the translated fixture")
		}
		target := filepath.Join(tmp, "target")
		cmd := exec.Command("cargo", "build", "--quiet", "--target-dir", target)
		cmd.Dir = out
		if log, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("cargo build: %v\n%s", err, log)
		}
		got, err := exec.Command(filepath.Join(target, "debug", "reflect_error_type_init")).CombinedOutput()
		if err != nil || string(got) != "reached main\n" {
			t.Fatalf("translated program output %q, status %v, want %q", got, err, "reached main\n")
		}
	})
}

// TestOutputIsDeterministic translates one package several times. The
// loader parses a package's files concurrently, so token.Pos differs
// between runs; nothing in the output may depend on it.
func TestOutputIsDeterministic(t *testing.T) {
	src, _ := filepath.Abs("testdata/determinism")
	var first map[string]string
	for i := 0; i < 4; i++ {
		tmp := t.TempDir()
		out := filepath.Join(tmp, "out")
		if err := run(src, out, "", filepath.Join(tmp, "cache")); err != nil {
			t.Fatal(err)
		}
		files := map[string]string{}
		entries, err := os.ReadDir(out)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			b, err := os.ReadFile(filepath.Join(out, e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			files[e.Name()] = string(b)
		}
		if first == nil {
			first = files
			continue
		}
		for name, text := range files {
			if first[name] != text {
				t.Fatalf("translation %d wrote a different %s:\n%s\nthe first wrote:\n%s", i+1, name, text, first[name])
			}
		}
	}
}

func TestRustfmtFormatsEachFileOnce(t *testing.T) {
	tmp := t.TempDir()
	log := filepath.Join(tmp, "formatted")
	shim := "#!/bin/sh\nshift 2\nif [ $# -eq 0 ]; then echo stdin >> \"$RUSTFMT_LOG\"; exec cat; fi\nprintf '%s\\n' \"$@\" >> \"$RUSTFMT_LOG\"\n"
	if err := os.WriteFile(filepath.Join(tmp, "rustfmt"), []byte(shim), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("RUSTFMT_LOG", log)
	t.Setenv("PATH", tmp+string(os.PathListSeparator)+os.Getenv("PATH"))
	src, _ := filepath.Abs("testdata/determinism")
	out := filepath.Join(tmp, "out")
	if err := run(src, out, "", filepath.Join(tmp, "cache")); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	times := map[string]int{}
	for _, path := range strings.Fields(string(b)) {
		times[path]++
	}
	if times["stdin"] == 0 {
		t.Error("no crate root was formatted from stdin")
	}
	delete(times, "stdin")
	for path, n := range times {
		if base := filepath.Base(path); base == "lib.rs" || base == "main.rs" {
			t.Errorf("rustfmt was given the crate root %s by path, so it formats the root's modules again", path)
		}
		if n != 1 {
			t.Errorf("rustfmt formatted %s %d times", path, n)
		}
	}
}
