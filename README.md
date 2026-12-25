# dirsize

`dirsize` reports the total size of a directory and lists its immediate files
and subdirectories with their sizes. Each subdirectory's size includes its
contents recursively.

## Installation

Download a prebuilt binary from [GitHub Releases](https://github.com/shenwei356/dirsize/releases).

To install from source with Go 1.26.0 or later:

```bash
git clone https://github.com/shenwei356/dirsize.git
cd dirsize
go install .
```

## Usage

```text
dirsize (v1.3.0)
  Summarize size of directories and files in directories.

Usage: dirsize [OPTION...] [DIR...]

Options:
  -A    count logical sizes of regular files and symbolic links only (default also counts directory sizes)
  -D    count bytes allocated in filesystem blocks (Linux, macOS, FreeBSD, OpenBSD)
  -H    list only immediate hidden directories and count their contents
  -L    follow symbolic links to files and directories (default: count only the link itself)
  -V    print the version and exit
  -a    sort by Alphabet.
  -e pattern
        exclude a name or path pattern (repeatable, names match at any depth, e.g. -e '.*' skips hidden entries)
  -k    use base 1000 instead of 1024
  -r    reverse order while sorting.
  -s    sort by Size. (default true)

Hard-linked files are counted once per path.

  Site: https://github.com/shenwei356/dirsize
Author: Wei Shen (shenwei356@gmail.com)
```

Place options before directory paths. With no paths, `dirsize` scans the
current directory.

### Choose how sizes are measured

By default, `dirsize` sums the sizes reported for entries, including each
directory's own size (`st_size`). With `-A`, it still scans directories
recursively and counts only the logical sizes of regular files and symbolic links.

```bash
dirsize -A "$HOME"  # Logical sizes of regular files and symbolic links
dirsize -D "$HOME"  # Allocated space reported by the filesystem
```

Choose one size mode at a time. `-D` is available on Linux, macOS,
FreeBSD, and OpenBSD. Each hard-linked path is counted separately in both modes.
To compare exact byte totals with GNU `du`, use `du -sbl` for
`-A` or `du -sl -B1` for `-D`.

### List only hidden directories

```bash
dirsize -H "$HOME"
```

By default, the listing includes both hidden and visible entries. Use `-H` to
list only hidden subdirectories at the first level. Their sizes include all
contents recursively. When combined with `-e`, exclusions also apply inside
those directories.

### Exclude files and directories

Repeat `-e` to apply multiple exclusions. A name or glob without a path
separator matches entry names at any depth. Relative path patterns are resolved
from the working directory. Absolute patterns match absolute paths.

```bash
dirsize -e kcore                         # Skip entries named kcore at any depth
dirsize -e ./kcore                       # Skip kcore in the working directory only
dirsize -e '.*' -e '*.log' "$HOME"       # Skip hidden entries and .log files
```

Quote globs so the shell passes them to `dirsize`. Globs support `*`, `?`,
and character classes such as `[0-9]`. A matching directory is skipped with
all of its contents.

### Symbolic links and hard links

By default, symbolic links contribute only the size of the link itself. Use
`-L` to count file targets and recurse into directory targets. Broken links and
directory cycles are reported and skipped with `-L`. Hard-linked files are
counted once per path, so multiple names for the same file contribute separately.

### Example output

Run from this project's root directory:

```text
$ dirsize
./: 25.89 MiB (27,150,391)
 13.27 MiB      .git
 10.54 MiB      binaries
  2.04 MiB      dirsize
 11.31 KiB      dirsize.go
 10.31 KiB      dirsize_test.go
  3.12 KiB      README.md
  2.63 KiB      bytes.go
  1.39 KiB      CHANGELOG.md
  1.07 KiB      LICENSE
  1.00 KiB      packaging.sh
     847 B      go.sum
     483 B      .gitattributes
     283 B      .gitignore
     281 B      go.mod
```

## License

[MIT](LICENSE)
