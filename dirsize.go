// Copyright 2013-2020 Wei Shen (shenwei356@gmail.com). All rights reserved.
// Use of this source code is governed by a MIT-license
// that can be found in the LICENSE file.

// Summarize size of directories and files in directories.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/dustin/go-humanize"
	"github.com/fatih/color"
)

// version is the version shown in command help and by -V.
const version = "1.3.0"

var (
	sortByAlphabet bool
	sortBySize     bool
	sortReverse    bool
	base1000       bool
	apparentSize   bool // Count logical sizes of regular files and symbolic links.
	diskUsage      bool // Count bytes allocated in filesystem blocks.
	followLinks    bool
	hiddenDirsOnly bool // Limit directory listings to immediate hidden subdirectories.
	showVersion    bool
	excluded       exclusions
)

// Register options and usage.
func init() {
	flag.BoolVar(&sortByAlphabet, "a", false, "sort by Alphabet.")
	flag.BoolVar(&sortBySize, "s", true, "sort by Size.")
	flag.BoolVar(&sortReverse, "r", false, "reverse order while sorting.")
	flag.BoolVar(&base1000, "k", false, "use base 1000 instead of 1024")
	flag.BoolVar(&apparentSize, "A", false, "count logical sizes of regular files and symbolic links only (default also counts directory sizes)")
	flag.BoolVar(&diskUsage, "D", false, "count bytes allocated in filesystem blocks (Linux, macOS, FreeBSD, OpenBSD)")
	flag.BoolVar(&showVersion, "V", false, "print the version and exit")
	flag.BoolVar(&followLinks, "L", false, "follow symbolic links to files and directories (default: count only the link itself)")
	flag.Func("e", "exclude a name or path `pattern` (repeatable, names match at any depth, e.g. -e '.*' skips hidden entries)", excluded.add)
	flag.BoolVar(&hiddenDirsOnly, "H", false, "list only immediate hidden directories and count their contents")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, `
dirsize (v%s)
  Summarize size of directories and files in directories.

Usage: dirsize [OPTION...] [DIR...]

`, version)
		fmt.Fprintln(os.Stderr, "Options:")
		flag.PrintDefaults()
		fmt.Fprintln(os.Stderr, "\nHard-linked files are counted once per path.")
		fmt.Fprintf(os.Stderr, `
  Site: https://github.com/shenwei356/dirsize
Author: Wei Shen (shenwei356@gmail.com)

`)
	}
}

func main() {
	flag.Parse()
	if showVersion {
		fmt.Println("dirsize", version)
		return
	}
	if apparentSize && diskUsage {
		fmt.Fprintln(os.Stderr, "dirsize: -A and -D are mutually exclusive")
		os.Exit(2)
	}
	var measure func(os.FileInfo) int64
	if apparentSize {
		measure = apparentEntrySize
	}
	if diskUsage {
		var err error
		measure, err = diskUsageMeasure()
		if err != nil {
			fmt.Fprintln(os.Stderr, "dirsize:", err)
			os.Exit(2)
		}
	}
	dirs := flag.Args()
	if len(dirs) == 0 {
		dirs = append(dirs, "./")
	}

	f := IBytes
	if base1000 {
		f = Bytes
	}

	scanner := sizeScanner{excluded: excluded, followLinks: followLinks, hiddenDirsOnly: hiddenDirsOnly, measure: measure}
	for _, arg := range dirs {
		if strings.HasPrefix(arg, "-") {
			continue
		}
		var absoluteDir string
		if !excluded.empty() {
			var err error
			absoluteDir, err = filepath.Abs(arg)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				continue
			}
			if excluded.covers(arg, absoluteDir) {
				continue
			}
		}
		size, info, err := scanner.folderSize(arg, true, absoluteDir)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}
		// reverse order while sorting
		if !sortReverse {
			if sortByAlphabet { // sort by Alphabet
				sort.Sort(ReverseByKey{info})
			} else { // sort by Size
				sort.Sort(ReverseByValue{info})
			}
		} else {
			if sortByAlphabet {
				sort.Sort(ByKey(info))
			} else {
				sort.Sort(ByValue{info})
			}
		}

		fmt.Printf("\n%s: %s (%s)\n", blue(arg), f(uint64(size)), humanize.Comma(size))
		for _, item := range info {
			if item.IsDir {
				fmt.Printf("%10s\t%s\n", f(uint64(item.Value)), blue(item.Key))
			} else {
				fmt.Printf("%10s\t%s\n", f(uint64(item.Value)), item.Key)
			}
		}
	}
}

var blue = color.New(color.FgBlue).SprintFunc()

// exclusions keeps exact paths separate from globs to make exact lookups cheap.
type exclusions struct {
	byParent      map[string]map[string]struct{}
	names         []string
	absoluteGlobs []string
	relativeGlobs []string
	workingDir    string // Base for relative path globs.
}

func (rules exclusions) empty() bool {
	return len(rules.byParent) == 0 && len(rules.names) == 0 && !rules.hasPathGlobs()
}

func (rules exclusions) hasPathGlobs() bool {
	return len(rules.absoluteGlobs) > 0 || len(rules.relativeGlobs) > 0
}

// add registers a name or path pattern from the command line.
func (rules *exclusions) add(value string) error {
	if value == "" {
		return errors.New("empty exclusion path")
	}
	pattern := filepath.ToSlash(value)
	volume := filepath.VolumeName(value)
	// Dot and dot-dot still identify paths even without a separator.
	namePattern := volume == "" && !strings.Contains(pattern, "/") && value != "." && value != ".."
	if namePattern || strings.ContainsAny(pattern, `*?[\`) {
		if _, err := path.Match(pattern, ""); err != nil {
			return fmt.Errorf("invalid exclusion glob %q: %w", value, err)
		}
		if namePattern {
			rules.names = append(rules.names, pattern)
		} else if volume != "" || strings.HasPrefix(pattern, "/") {
			absolutePath, err := filepath.Abs(value)
			if err != nil {
				return err
			}
			rules.absoluteGlobs = append(rules.absoluteGlobs, filepath.ToSlash(absolutePath))
		} else {
			if rules.workingDir == "" {
				cwd, err := os.Getwd()
				if err != nil {
					return err
				}
				rules.workingDir = cwd
			}
			rules.relativeGlobs = append(rules.relativeGlobs, filepath.ToSlash(filepath.Clean(value)))
		}
		return nil
	}

	absolutePath, err := filepath.Abs(value)
	if err != nil {
		return err
	}
	parent := filepath.Dir(absolutePath)
	if rules.byParent == nil {
		rules.byParent = make(map[string]map[string]struct{})
	}
	if rules.byParent[parent] == nil {
		rules.byParent[parent] = make(map[string]struct{})
	}
	rules.byParent[parent][filepath.Base(absolutePath)] = struct{}{}
	return nil
}

// covers checks the input name and any path exclusions covering the input.
func (rules exclusions) covers(input, absolutePath string) bool {
	// Dot and dot-dot are directory aliases, so only path exclusions apply to them.
	name := filepath.Base(input)
	if name != "." && name != ".." && matchesGlob(rules.names, name) {
		return true
	}
	for {
		parent := filepath.Dir(absolutePath)
		if _, ok := rules.byParent[parent][filepath.Base(absolutePath)]; ok || rules.matchesPath(absolutePath) {
			return true
		}
		if parent == absolutePath {
			return false
		}
		absolutePath = parent
	}
}

// matchesPath compares an absolute entry path against the path globs.
func (rules exclusions) matchesPath(absolutePath string) bool {
	if len(rules.absoluteGlobs) > 0 && matchesGlob(rules.absoluteGlobs, filepath.ToSlash(absolutePath)) {
		return true
	}
	if len(rules.relativeGlobs) > 0 {
		relativePath, err := filepath.Rel(rules.workingDir, absolutePath)
		return err == nil && matchesGlob(rules.relativeGlobs, filepath.ToSlash(relativePath))
	}
	return false
}

// matchesGlob reports whether one of the validated patterns matches the value.
func matchesGlob(patterns []string, value string) bool {
	for _, pattern := range patterns {
		match, _ := path.Match(pattern, value)
		if match {
			return true
		}
	}
	return false
}

// sizeScanner controls entry selection, measurement, and symbolic-link traversal.
type sizeScanner struct {
	excluded       exclusions
	followLinks    bool
	hiddenDirsOnly bool                    // Filter immediate entries while collecting the listing.
	measure        func(os.FileInfo) int64 // Optional alternative to the entry's reported size.
}

// apparentEntrySize counts logical file and link sizes, as in GNU du --apparent-size.
func apparentEntrySize(file os.FileInfo) int64 {
	mode := file.Mode()
	if mode.IsRegular() || mode&os.ModeSymlink != 0 {
		return file.Size()
	}
	return 0
}

// FolderSize returns the total and optionally the immediate entries of a path.
func FolderSize(dirname string, firstLevel bool) (int64, []Item, error) {
	return (sizeScanner{}).folderSize(dirname, firstLevel, "")
}

// folderSize measures an input that has already been checked against exclusions.
func (scanner sizeScanner) folderSize(name string, firstLevel bool, absolutePath string) (int64, []Item, error) {
	path := name
	if !scanner.followLinks {
		// Inspect the link itself even when the input has trailing separators.
		for minLength := len(filepath.VolumeName(path)) + 1; len(path) > minLength && os.IsPathSeparator(path[len(path)-1]); {
			path = path[:len(path)-1]
		}
	}
	file, err := os.Lstat(path)
	if err == nil && path != name && !file.IsDir() && file.Mode()&os.ModeSymlink == 0 {
		// Keep the OS error for a trailing separator on an ordinary file.
		file, err = os.Lstat(name)
	}
	if err != nil {
		return 0, nil, err
	}

	var items []Item
	var listing *[]Item
	if firstLevel {
		items = make([]Item, 0, 128)
		listing = &items
	}
	size, isDir, err := scanner.scan(path, absolutePath, file, listing, nil)
	if err != nil {
		return 0, nil, err
	}
	if firstLevel && !isDir {
		items = append(items, Item{name, size, false})
	}
	return size, items, nil
}

// scan measures an entry and fills listing only for the requested directory.
func (scanner sizeScanner) scan(path, absolutePath string, file os.FileInfo, listing *[]Item, ancestors []os.FileInfo) (int64, bool, error) {
	if scanner.followLinks && file.Mode()&os.ModeSymlink != 0 {
		target, err := os.Stat(path)
		if err != nil {
			return 0, false, err
		}
		file = target
	}
	size := file.Size()
	if scanner.measure != nil {
		size = scanner.measure(file)
	}
	if !file.IsDir() {
		return size, false, nil
	}

	if scanner.followLinks {
		for _, ancestor := range ancestors {
			if os.SameFile(ancestor, file) {
				return 0, true, fmt.Errorf("directory cycle skipped: %s", path)
			}
		}
		// Track just the active branch so other paths can visit the same target.
		ancestors = append(ancestors, file)
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return 0, true, err
	}

	// Preserve the input spelling for I/O, including any symlink followed by "..".
	prefix := path
	if !os.IsPathSeparator(path[len(path)-1]) && !(len(path) == 2 && filepath.VolumeName(path) == path) {
		prefix += string(os.PathSeparator)
	}
	excludedNames := scanner.excluded.byParent[absolutePath]
	hasPathGlobs := scanner.excluded.hasPathGlobs()
	hiddenDirsOnly := scanner.hiddenDirsOnly && listing != nil
	for _, entry := range entries {
		name := entry.Name()
		if hiddenDirsOnly && (!strings.HasPrefix(name, ".") ||
			!(entry.IsDir() || scanner.followLinks && entry.Type()&os.ModeSymlink != 0)) {
			continue
		}
		if _, ok := excludedNames[name]; ok || matchesGlob(scanner.excluded.names, name) {
			continue
		}
		var absoluteChild string
		if hasPathGlobs {
			absoluteChild = filepath.Join(absolutePath, name)
			if scanner.excluded.matchesPath(absoluteChild) {
				continue
			}
		}

		childPath := prefix + name
		child, err := entry.Info()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}
		if !hasPathGlobs && absolutePath != "" && (child.IsDir() || scanner.followLinks && child.Mode()&os.ModeSymlink != 0) {
			absoluteChild = filepath.Join(absolutePath, name)
		}
		childSize, childIsDir, err := scanner.scan(childPath, absoluteChild, child, nil, ancestors)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}
		// A hidden symbolic link may resolve to a regular file.
		if hiddenDirsOnly && !childIsDir {
			continue
		}
		size += childSize
		if listing != nil {
			*listing = append(*listing, Item{name, childSize, childIsDir})
		}
	}

	return size, true, nil
}

// Item records a file and its size
type Item struct {
	Key   string
	Value int64
	IsDir bool
}

// ByKey sorts by key
type ByKey []Item

func (l ByKey) Len() int           { return len(l) }
func (l ByKey) Less(i, j int) bool { return strings.Compare(l[i].Key, l[j].Key) < 0 }
func (l ByKey) Swap(i, j int)      { l[i], l[j] = l[j], l[i] }

// ByValue sorts by value
type ByValue struct {
	ByKey
}

// Less checks the order of two element
func (l ByValue) Less(i, j int) bool { return l.ByKey[i].Value < l.ByKey[j].Value }

// ReverseByKey reverses the order
type ReverseByKey struct {
	ByKey
}

// Less checks the order of two element
func (l ReverseByKey) Less(i, j int) bool { return strings.Compare(l.ByKey[i].Key, l.ByKey[j].Key) > 0 }

// ReverseByValue reverses the order
type ReverseByValue struct {
	ByKey
}

// Less checks the order of two element
func (l ReverseByValue) Less(i, j int) bool { return l.ByKey[i].Value > l.ByKey[j].Value }
