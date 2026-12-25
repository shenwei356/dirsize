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
  -L    follow symbolic links to files and directories (default: count only the link itself)
  -a    sort by Alphabet.
  -e glob
        exclude a path or shell glob and its descendants (repeatable)
  -k    use base 1000 instead of 1024
  -r    reverse order while sorting.
  -s    sort by Size. (default true)

Hard-linked files are counted once per path.

  Site: https://github.com/shenwei356/dirsize
Author: Wei Shen (shenwei356@gmail.com)
```

Place options before directory paths. With no arguments, `dirsize` summarizes
the current directory. Repeat `-e` to exclude multiple paths or patterns.

Use `-e project/build` for an exact path and `-e '*.log'` to match names at any
depth within the requested scan. Quote globs so the shell passes them to
`dirsize`. Globs support `*`, `?`,
and character classes such as `[0-9]`. A glob with a path separator matches a
path, with relative paths interpreted from the working directory. For example,
`-e 'project/*/cache'` excludes `cache` one level below `project`. A matching
directory is skipped with all its contents.

By default, symbolic links contribute only the size of the link itself. Use
`-L` to count file targets and recurse into directory targets. Broken links and
directory cycles are reported and skipped with `-L`. Hard-linked files are
counted once per path, so multiple names for the same file contribute separately.

## Example

Run from this project's root directory:

```bash
dirsize
```

```text
./: 25.64 MiB (26,889,177)
 13.16 MiB      .git
 10.42 MiB      binaries
  2.03 MiB      dirsize
 10.21 KiB      dirsize.go
  8.59 KiB      dirsize_test.go
  2.63 KiB      bytes.go
  2.48 KiB      README.md
  1.07 KiB      LICENSE
  1.00 KiB      packaging.sh
     898 B      CHANGELOG.md
     847 B      go.sum
     483 B      .gitattributes
     283 B      .gitignore
     281 B      go.mod
      40 B      .agents
      40 B      .codex
      40 B      .aws
```

## License

[MIT](LICENSE)
