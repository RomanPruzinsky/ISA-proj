/** This test file was generated with the help of an AI tool (Claude) */

package main

import (
	"archive/zip"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// ROOT: Repository root seen from `src`
const ROOT = ".."

// AI_MARK: First line of every test file made with AI
const AI_MARK = "/** This test file was generated with the help of an AI tool (Claude) */"

// DEV_SHELLS: `devShell` names from guidelines table
var DEV_SHELLS = []string{"c", "csharp", "clisp", "go", "java", "python", "rust", "zig"}

// runMake: Runs `make` with `args` in repository root as evaluator would, returns stdout
func runMake(t *testing.T, args ...string) string {
	t.Helper()
	cmd := exec.Command("make", args...)
	cmd.Dir = ROOT
	for _, variable := range os.Environ() {
		if !strings.HasPrefix(variable, "MAKE") && !strings.HasPrefix(variable, "MFLAGS") {
			cmd.Env = append(cmd.Env, variable)
		}
	}
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("make %v: %v", args, err)
	}
	return string(output)
}

// sourceFiles: Returns paths of files under `src` with `suffix`
func sourceFiles(t *testing.T, suffix string) []string {
	t.Helper()
	var paths []string
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && strings.HasSuffix(path, suffix) {
			paths = append(paths, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return paths
}

// TestMakeNixDevShellName: `make NixDevShellName` prints exactly one `devShell` name
func TestMakeNixDevShellName(t *testing.T) {
	name := strings.TrimSpace(runMake(t, "NixDevShellName"))

	if !slices.Contains(DEV_SHELLS, name) {
		t.Errorf("printed %q, want one devShell name", name)
	}
}

// TestZipArchive: `make zip` archive extracts cleanly, has mandatory files and no artifacts
func TestZipArchive(t *testing.T) {
	runMake(t, "zip")
	path := filepath.Join(ROOT, "xpruzir00.zip")
	t.Cleanup(func() { os.Remove(path) })

	if output, err := exec.Command("unzip", "-tq", path).CombinedOutput(); err != nil {
		t.Errorf("unzip test failed: %s", output)
	}

	archive, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	var names []string
	for _, file := range archive.File {
		names = append(names, file.Name)
		if strings.HasPrefix(file.Name, ".git") || strings.HasSuffix(file.Name, ".zip") || file.Name == "isa-dnsproxy" {
			t.Errorf("archive contains %s", file.Name)
		}
	}
	for _, mandatory := range []string{"Makefile", "README.md", "LICENSE", "CHANGELOG.md", "go.mod", "go.sum", "src/main.go"} {
		if !slices.Contains(names, mandatory) {
			t.Errorf("archive misses %s", mandatory)
		}
	}
}

// TestMakeBuildsExecutable: `make` creates executable `isa-dnsproxy` in repository root
func TestMakeBuildsExecutable(t *testing.T) {
	runMake(t)

	info, err := os.Stat(filepath.Join(ROOT, "isa-dnsproxy"))
	if err != nil {
		t.Fatal(err)
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0o111 == 0 {
		t.Errorf("isa-dnsproxy mode %v, want executable file", info.Mode())
	}
}

// TestSourcesUtf8: Source code and documentation are valid UTF-8
func TestSourcesUtf8(t *testing.T) {
	paths := sourceFiles(t, ".go")
	for _, doc := range []string{"README.md", "CHANGELOG.md", "LICENSE", "Makefile"} {
		paths = append(paths, filepath.Join(ROOT, doc))
	}

	for _, path := range paths {
		content, err := os.ReadFile(path)
		if err != nil || !utf8.Valid(content) {
			t.Errorf("%s is not valid UTF-8: %v", path, err)
		}
	}
}

// TestAiTestsMarked: Every test file is marked as made with AI
func TestAiTestsMarked(t *testing.T) {
	for _, path := range sourceFiles(t, "_test.go") {
		content, err := os.ReadFile(path)
		if err != nil || !strings.HasPrefix(string(content), AI_MARK) {
			t.Errorf("%s is not marked", path)
		}
	}
}
