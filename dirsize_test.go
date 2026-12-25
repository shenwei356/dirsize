package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFolderSizeExclusions(t *testing.T) {
	workdir := t.TempDir()
	t.Chdir(workdir)
	root := filepath.Join(workdir, "project")
	for _, name := range []string{"cache/data", "cache-backup/data", "nested/skip,data", "nested/keep", "report"} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("data"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	paths := make(excludedPaths)
	for _, path := range []string{"./project/cache/", filepath.Join(root, "nested", "skip,data"), "project/report"} {
		if err := paths.add(path); err != nil {
			t.Fatal(err)
		}
	}
	if !paths.covers(filepath.Join(root, "cache", "data")) || !paths.covers(filepath.Join(root, "report")) {
		t.Fatal("excluded paths and descendants should also be skipped as explicit inputs")
	}
	if paths.covers(filepath.Join(root, "cache-backup")) || paths.covers(root) {
		t.Fatal("exclusions should match whole path components")
	}

	size, items, err := paths.folderSize("project", true, root)
	if err != nil {
		t.Fatal(err)
	}
	rootInfo, err := os.Stat(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("got items %v, want cache-backup and nested", items)
	}
	wantTotal := rootInfo.Size()
	for i, name := range []string{"cache-backup", "nested"} {
		info, err := os.Stat(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		want := Item{name, info.Size() + int64(len("data")), true}
		if items[i] != want {
			t.Errorf("got item %+v, want %+v", items[i], want)
		}
		wantTotal += want.Value
	}
	if size != wantTotal {
		t.Errorf("got total %d, want %d", size, wantTotal)
	}
}
