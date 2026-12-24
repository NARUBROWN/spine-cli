package cli

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func linkProjectDir(t *testing.T, target, link string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		if out, err := exec.Command("cmd.exe", "/d", "/c", "mklink", "/J", link, target).CombinedOutput(); err != nil {
			t.Fatalf("create junction: %v: %s", err, out)
		}
		return
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
}

func TestWalkProjectFollowsOnlyRootLink(t *testing.T) {
	base := t.TempDir()
	project := filepath.Join(base, "project")
	if err := os.MkdirAll(filepath.Join(project, "src"), 0755); err != nil {
		t.Fatal(err)
	}
	writeE2EFile(t, filepath.Join(project, "src", "app.go"), "package src\n")
	link := filepath.Join(base, "mount")
	linkProjectDir(t, project, link)
	outside := t.TempDir()
	writeE2EFile(t, filepath.Join(outside, "unexpected.go"), "package outside\n")
	linkProjectDir(t, outside, filepath.Join(project, "external"))
	for _, root := range []string{project, link} {
		var files []string
		err := walkProject(root, func(path string, entry fs.DirEntry, err error) error {
			if err == nil && filepath.Ext(path) == ".go" {
				files = append(files, path)
			}
			return err
		})
		if err != nil || !slices.Equal(files, []string{filepath.Join(root, "src", "app.go")}) {
			t.Fatalf("%s: %v %v", root, files, err)
		}
	}
}

func TestFormattingProjectScope(t *testing.T) {
	root := t.TempDir()
	const bad = "package sample\nfunc x( ){ }\n"
	for _, dir := range []string{".assistant-work", "_scratch", "vendor", "node_modules", "testdata", "nested", "src/.hidden"} {
		path := filepath.Join(root, dir)
		if err := os.MkdirAll(path, 0755); err != nil {
			t.Fatal(err)
		}
		writeE2EFile(t, filepath.Join(path, "sample.go"), bad)
	}
	writeE2EFile(t, filepath.Join(root, "nested", "go.mod"), "module example.com/nested\n")
	writeE2EFile(t, filepath.Join(root, "excluded.go"), "//go:build ignore\n\n"+bad)
	target := filepath.Join(root, "src", "app_test.go")
	writeE2EFile(t, target, bad)
	files, err := unformattedFiles(root)
	if err != nil || !slices.Equal(files, []string{target}) {
		t.Fatalf("files=%v err=%v", files, err)
	}
}
