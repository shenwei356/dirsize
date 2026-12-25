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

Place options before directory paths. With no arguments, `dirsize` summarizes
the current directory. Repeat `-e` to exclude multiple paths or patterns.

Use `-e kcore` to exclude entries named `kcore` at any depth, or `-e ./kcore`
to exclude only that path in the working directory. Patterns with a path
separator match paths relative to the working directory unless they are absolute.
Shell globs support `*`, `?`, and character classes such as `[0-9]`. Quote globs
like `-e '*.log'` so the shell passes them to `dirsize`. Matching directories
are skipped with all their contents.

Use `dirsize -e '.*'` to skip hidden files and directories at any depth
while scanning the current directory.

By default, symbolic links contribute only the size of the link itself. Use
`-L` to count file targets and recurse into directory targets. Broken links and
directory cycles are reported and skipped with `-L`. Hard-linked files are
counted once per path, so multiple names for the same file contribute separately.

## Example

Run from this project's root directory:

```text
$ dirsize
./: 25.82 MiB (27,073,320)
 13.21 MiB      .git
 10.54 MiB      binaries
  2.03 MiB      dirsize
 10.59 KiB      dirsize.go
  8.67 KiB      dirsize_test.go
  2.63 KiB      bytes.go
  2.49 KiB      README.md
  1.39 KiB      CHANGELOG.md
  1.07 KiB      LICENSE
  1.00 KiB      packaging.sh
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
