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
	"path/filepath"
	"sort"
	"strings"

	"github.com/dustin/go-humanize"
	"github.com/fatih/color"
)

var (
	sortByAlphabet bool
	sortBySize     bool
	sortReverse    bool
	base1000       bool
	excluded       = make(excludedPaths)
)

// Register options and usage.
func init() {
	flag.BoolVar(&sortByAlphabet, "a", false, "sort by Alphabet.")
	flag.BoolVar(&sortBySize, "s", true, "sort by Size.")
	flag.BoolVar(&sortReverse, "r", false, "reverse order while sorting.")
	flag.BoolVar(&base1000, "k", false, "use base 1000 instead of 1024")
	flag.Func("e", "exclude `path` and its descendants, relative to the working directory (repeatable)", excluded.add)
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, `
dirsize (v1.3.0)
  Summarize size of directories and files in directories.

Usage: dirsize [OPTION...] [DIR...]

`)
		fmt.Fprintln(os.Stderr, "Options:")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, `
  Site: https://github.com/shenwei356/dirsize
Author: Wei Shen (shenwei356@gmail.com)

`)
	}
}

func main() {
	flag.Parse()
	dirs := flag.Args()
	if len(dirs) == 0 {
		dirs = append(dirs, "./")
	}

	f := IBytes
	if base1000 {
		f = Bytes
	}

	for _, arg := range dirs {
		if strings.HasPrefix(arg, "-") {
			continue
		}
		var absoluteDir string
		if len(excluded) > 0 {
			var err error
			absoluteDir, err = filepath.Abs(arg)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				continue
			}
			if excluded.covers(absoluteDir) {
				continue
			}
		}
		// Check file existence
		_, err := os.Stat(arg)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}
		size, info, err := excluded.folderSize(arg, true, absoluteDir)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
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

// excludedPaths groups excluded basenames by their cleaned absolute parent paths.
type excludedPaths map[string]map[string]struct{}

// add registers one path from the command line.
func (paths excludedPaths) add(path string) error {
	if path == "" {
		return errors.New("empty exclusion path")
	}
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	parent := filepath.Dir(absolutePath)
	if paths[parent] == nil {
		paths[parent] = make(map[string]struct{})
	}
	paths[parent][filepath.Base(absolutePath)] = struct{}{}
	return nil
}

// covers reports whether an explicit input or one of its ancestors is excluded.
func (paths excludedPaths) covers(absolutePath string) bool {
	for {
		parent := filepath.Dir(absolutePath)
		if _, ok := paths[parent][filepath.Base(absolutePath)]; ok {
			return true
		}
		if parent == absolutePath {
			return false
		}
		absolutePath = parent
	}
}

// FolderSize gets total size of files in a directory,
// and stores the sizes of first level
// directories and files in a key-value list.
func FolderSize(dirname string, firstLevel bool) (int64, []Item, error) {
	return excludedPaths(nil).folderSize(dirname, firstLevel, "")
}

// folderSize walks a root that has already been checked against the exclusions.
func (paths excludedPaths) folderSize(dirname string, firstLevel bool, absoluteDir string) (int64, []Item, error) {
	var size int64 = 0
	var info []Item
	if firstLevel {
		info = make([]Item, 0, 128)
	}

	// Check the read permission
	f, err := os.Open(dirname)
	if err != nil {
		// open-permission-denied file or directory
		return 0, nil, err
	}
	defer f.Close()

	// read info
	fi, err := f.Stat()
	if err != nil {
		return 0, nil, err
	}

	// size
	size1 := fi.Size()

	// it's a file
	if !fi.IsDir() {
		if firstLevel {
			info = append(info, Item{dirname, size1, false})
		}
		return size1, info, nil
	}

	// it's a directory
	files, err := os.ReadDir(dirname)
	if err != nil {
		return 0, nil, errors.New("read directory error: " + dirname)
	}

	// Look up exclusions for this directory once, then compare entry names.
	excludedNames := paths[absoluteDir]
	for _, file := range files {
		name := file.Name()
		if name == "." || name == ".." {
			continue
		}
		if _, ok := excludedNames[name]; ok {
			continue
		}
		fileFullPath := filepath.Join(dirname, name)

		// file or dir judgement could reduce the compute complexity
		// file is not worthing call FolderSize
		if file.IsDir() {
			var absoluteChild string
			if absoluteDir != "" {
				absoluteChild = filepath.Join(absoluteDir, name)
			}
			size1, _, err := paths.folderSize(fileFullPath, false, absoluteChild)
			if err != nil {
				// skip this directory
				fmt.Fprintf(os.Stderr, "read permission denied (dir): %s\n", fileFullPath)
				continue
			}
			size += size1
			if firstLevel {
				info = append(info, Item{name, size1, true})
			}
		} else {
			mode := file.Type().Perm()
			// ignore pipe file
			if strings.HasPrefix(mode.String(), "p") {
				fmt.Fprintf(os.Stderr, "pipe file ignored: %s\n", fileFullPath)
				continue
			}
			// Check the read permission
			// DO NOT use ioutil.ReadFile, which will exhaust the RAM!!!!
			f2, err := os.Open(fileFullPath)

			if err != nil {
				if os.IsPermission(err) {
					recover()
					// open-permission-denied file
					fmt.Fprintf(os.Stderr, "read permission denied (file): %s\n", fileFullPath)
				} else {
					// other errors, e.g., invalid argument for special files
					fmt.Fprintf(os.Stderr, "error opening file: %s: %v\n", fileFullPath, err)
				}
				continue
			}

			fi, err := f2.Stat()
			if err != nil {
				// skip this file if stat fails (e.g., invalid argument for special files)
				fmt.Fprintf(os.Stderr, "error stating file: %s: %v\n", fileFullPath, err)
				f2.Close()
				continue
			}

			size1 := fi.Size()
			size += size1
			if firstLevel {
				info = append(info, Item{name, size1, false})
			}

			// to avoid panic "open two many file"
			// defer f2.Close() did not seccess due to "nil pointer err"
			f2.Close()

		}
	}

	size += size1 // add the size of the directory
	return size, info, nil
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
