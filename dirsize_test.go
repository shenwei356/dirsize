package main

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
)

func TestFolderSizeExclusions(t *testing.T) {
	workdir := t.TempDir()
	t.Chdir(workdir)
	root := filepath.Join(workdir, "project")
	for _, name := range []string{"cache/data", "cache-backup/data", "nested/skip,data", "nested/keep", "nested/report", "report"} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("data"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	var paths exclusions
	for _, path := range []string{"./project/cache/", filepath.Join(root, "nested", "skip,data"), "./project/report"} {
		if err := paths.add(path); err != nil {
			t.Fatal(err)
		}
	}
	cached := filepath.Join(root, "cache", "data")
	report := filepath.Join(root, "report")
	if !paths.covers(cached, cached) || !paths.covers(report, report) {
		t.Fatal("excluded paths and descendants should also be skipped as explicit inputs")
	}
	backup := filepath.Join(root, "cache-backup")
	if paths.covers(backup, backup) || paths.covers(root, root) {
		t.Fatal("exclusions should match whole path components")
	}

	size, items, err := (sizeScanner{excluded: paths}).folderSize("project", true, root)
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
	for i, want := range []Item{{"cache-backup", 4, true}, {"nested", 8, true}} {
		info, err := os.Stat(filepath.Join(root, want.Key))
		if err != nil {
			t.Fatal(err)
		}
		want.Value += info.Size()
		if items[i] != want {
			t.Errorf("got item %+v, want %+v", items[i], want)
		}
		wantTotal += want.Value
	}
	if size != wantTotal {
		t.Errorf("got total %d, want %d", size, wantTotal)
	}
}

func TestFolderSizeGlobExclusions(t *testing.T) {
	workdir := filepath.Join(t.TempDir(), "trace.log")
	if err := os.Mkdir(workdir, 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(workdir)
	root := filepath.Join(workdir, "project")
	for _, name := range []string{
		".hidden.log", "nested/run.log", "nested/cache1/data", "nested/cache12/data",
		"nested/absolute.tmp", "nested/keep.tmp", "nested/report1.bak", "report2.bak",
		"kcore", "nested/kcore/data", "nested/kcore-backup",
	} {
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("data"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	var rules exclusions
	for _, pattern := range []string{"kcore", "*.log", "cache?", "./project/*/report[0-9].bak", filepath.Join(root, "*", "abs*.tmp")} {
		if err := rules.add(pattern); err != nil {
			t.Fatal(err)
		}
	}
	if err := rules.add("bad["); err == nil {
		t.Fatal("accepted a malformed glob")
	}
	if rules.covers(".", workdir) || rules.covers("project", root) || rules.covers(root, root) {
		t.Fatal("a basename glob should not match outside the requested scan")
	}
	cacheDir := filepath.Join(root, "nested", "cache1")
	cacheFile := filepath.Join(cacheDir, "data")
	if !rules.covers(cacheDir, cacheDir) || rules.covers(cacheFile, cacheFile) {
		t.Fatal("a basename glob should match the explicit input itself")
	}

	scanner := sizeScanner{excluded: rules}
	size, items, err := scanner.folderSize("project", true, root)
	if err != nil {
		t.Fatal(err)
	}
	wantNested := Item{"nested", lstatSize(t, filepath.Join(root, "nested")) + lstatSize(t, filepath.Join(root, "nested", "cache12")) + 12, true}
	wantReport := Item{"report2.bak", 4, false}
	wantTotal := lstatSize(t, root) + wantNested.Value + wantReport.Value
	if size != wantTotal || len(items) != 2 || items[0] != wantNested || items[1] != wantReport {
		t.Fatalf("got size %d and items %v, want size %d and items %v", size, items, wantTotal, []Item{wantNested, wantReport})
	}
	if err := rules.add("project/nested/cache?"); err != nil {
		t.Fatal(err)
	}
	cacheBackup := filepath.Join(root, "nested", "cache12", "data")
	if !rules.covers(cacheFile, cacheFile) || rules.covers(cacheBackup, cacheBackup) {
		t.Fatal("explicit inputs should honor path globs covering their ancestors")
	}
}

func TestHiddenGlobKeepsDotDirectoryInputs(t *testing.T) {
	var rules exclusions
	if err := rules.add(".*"); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	for _, input := range []string{".", "./", "..", "../", "nested/.."} {
		if rules.covers(input, root) {
			t.Errorf("hidden glob should allow directory alias %q", input)
		}
	}
	if !rules.covers(".hidden", filepath.Join(root, ".hidden")) {
		t.Error("hidden glob should exclude explicitly named hidden entries")
	}
	if err := rules.add(root); err != nil {
		t.Fatal(err)
	}
	if !rules.covers("./", root) {
		t.Error("explicit path exclusion should still apply to directory aliases")
	}
}

func TestFolderSizeHiddenDirectories(t *testing.T) {
	root := t.TempDir()
	const payload = "data"
	for _, name := range []string{
		".local/share/keep", ".local/share/skip", ".local/.config",
		".hidden-file", "ordinary/.nested/file",
	} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(payload), 0644); err != nil {
			t.Fatal(err)
		}
	}

	scanner := sizeScanner{hiddenDirsOnly: true}
	if err := scanner.excluded.add("skip"); err != nil {
		t.Fatal(err)
	}
	hidden := filepath.Join(root, ".local")
	want := Item{".local", lstatSize(t, hidden) + lstatSize(t, filepath.Join(hidden, "share")) + 2*int64(len(payload)), true}
	wantTotal := lstatSize(t, root) + want.Value
	size, items, err := scanner.folderSize(root, true, root)
	if err != nil || size != wantTotal || len(items) != 1 || items[0] != want {
		t.Fatalf("hidden scan: got size %d, items %v, error %v; want size %d and %v", size, items, err, wantTotal, want)
	}
}

func TestFolderSizeRejectsTrailingSeparatorOnFiles(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}
	input := file + string(filepath.Separator)
	for _, followLinks := range []bool{false, true} {
		scanner := sizeScanner{followLinks: followLinks}
		if _, _, err := scanner.folderSize(input, true, ""); err == nil {
			t.Errorf("file path %q with a trailing separator was accepted with followLinks=%t", input, followLinks)
		}
	}
}

func TestFolderSizeSymbolicLinks(t *testing.T) {
	workdir := t.TempDir()
	root := filepath.Join(workdir, "project")
	targetDir := filepath.Join(workdir, "target")
	for _, dir := range []string{root, targetDir} {
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	const payload = "file contents"
	targetFile := filepath.Join(targetDir, "file")
	if err := os.WriteFile(targetFile, []byte(payload), 0644); err != nil {
		t.Fatal(err)
	}
	links := []struct{ name, target string }{
		{"broken", filepath.Join(workdir, "missing")},
		{"directory", targetDir},
		{"file", targetFile},
	}
	for _, link := range links {
		path := filepath.Join(root, link.name)
		if err := os.Symlink(link.target, path); err != nil {
			if runtime.GOOS == "windows" && errors.Is(err, syscall.Errno(1314)) {
				t.Skip("creating symbolic links requires additional Windows privileges")
			}
			t.Fatal(err)
		}
	}
	if err := os.Symlink(root, filepath.Join(targetDir, "cycle")); err != nil {
		t.Fatal(err)
	}

	wantDefaultSize := lstatSize(t, root)
	for _, link := range links {
		wantDefaultSize += lstatSize(t, filepath.Join(root, link.name))
	}
	size, items, err := FolderSize(root, true)
	if err != nil || size != wantDefaultSize || len(items) != len(links) {
		t.Fatalf("default scan: got size %d, items %v, error %v; want size %d and %d items", size, items, err, wantDefaultSize, len(links))
	}
	for i, link := range links {
		want := Item{link.name, lstatSize(t, filepath.Join(root, link.name)), false}
		if items[i] != want {
			t.Errorf("default scan: got item %+v, want %+v", items[i], want)
		}
	}

	apparent := sizeScanner{measure: apparentEntrySize}
	size, items, err = apparent.folderSize(root, true, "")
	if want := wantDefaultSize - lstatSize(t, root); err != nil || size != want || len(items) != len(links) {
		t.Fatalf("apparent scan: got size %d, items %v, error %v; want size %d and %d items", size, items, err, want, len(links))
	}

	directoryLink := filepath.Join(root, "directory")
	input := directoryLink + string(filepath.Separator)
	size, items, err = FolderSize(input, true)
	wantLink := Item{input, lstatSize(t, directoryLink), false}
	if err != nil || size != wantLink.Value || len(items) != 1 || items[0] != wantLink {
		t.Fatalf("directory link as input: got size %d, items %v, error %v; want %v", size, items, err, wantLink)
	}

	scanner := sizeScanner{followLinks: true}
	fileLinkWithSeparator := filepath.Join(root, "file") + string(filepath.Separator)
	if _, _, err := scanner.folderSize(fileLinkWithSeparator, true, ""); err == nil {
		t.Fatalf("followed a link to a regular file with a trailing separator: %q", fileLinkWithSeparator)
	}
	size, items, err = scanner.folderSize(root, true, "")
	wantFile := Item{"file", int64(len(payload)), false}
	wantDir := Item{"directory", lstatSize(t, targetDir) + wantFile.Value, true}
	wantTotal := lstatSize(t, root) + wantDir.Value + wantFile.Value
	if err != nil || size != wantTotal || len(items) != 2 || items[0] != wantDir || items[1] != wantFile {
		t.Fatalf("follow scan: got size %d, items %v, error %v; want size %d and items %v", size, items, err, wantTotal, []Item{wantDir, wantFile})
	}
	apparent.followLinks = true
	size, items, err = apparent.folderSize(root, true, "")
	wantApparentDir := Item{"directory", wantFile.Value, true}
	if err != nil || size != 2*wantFile.Value || len(items) != 2 || items[0] != wantApparentDir || items[1] != wantFile {
		t.Fatalf("apparent follow scan: got size %d, items %v, error %v; want size %d and items %v", size, items, err, 2*wantFile.Value, []Item{wantApparentDir, wantFile})
	}

	if err := scanner.excluded.add(filepath.Join(directoryLink, "file")); err != nil {
		t.Fatal(err)
	}
	size, items, err = scanner.folderSize(root, true, root)
	wantTotal -= wantFile.Value
	wantDir.Value -= wantFile.Value
	if err != nil || size != wantTotal || len(items) != 2 || items[0] != wantDir || items[1] != wantFile {
		t.Fatalf("follow scan with exclusion: got size %d, items %v, error %v; want size %d and items %v", size, items, err, wantTotal, []Item{wantDir, wantFile})
	}
}

func TestFolderSizeHardLinks(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "file")
	const payload = "shared contents"
	if err := os.WriteFile(file, []byte(payload), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(file, filepath.Join(root, "hardlink")); err != nil {
		t.Fatal(err)
	}
	size, items, err := FolderSize(root, true)
	wantSize := lstatSize(t, root) + 2*int64(len(payload))
	if err != nil || size != wantSize || len(items) != 2 {
		t.Fatalf("hard links: got size %d, items %v, error %v; want size %d and two items", size, items, err, wantSize)
	}
}

// lstatSize returns the size reported for the entry itself.
func lstatSize(t *testing.T, path string) int64 {
	t.Helper()
	entry, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return entry.Size()
}
