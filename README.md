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
  -a    sort by Alphabet.
  -e path
        exclude path and its descendants, relative to the working directory (repeatable)
  -k    use base 1000 instead of 1024
  -r    reverse order while sorting.
  -s    sort by Size. (default true)

  Site: https://github.com/shenwei356/dirsize
Author: Wei Shen (shenwei356@gmail.com)
```

Place options before directory paths. With no arguments, `dirsize` summarizes
the current directory. Repeat `-e` to exclude multiple paths and their descendants.

## Example

Run from this project's root directory:

```bash
dirsize
```

```text
./: 25.61 MiB (26,854,332)
 13.15 MiB      .git
 10.42 MiB      binaries
  2.03 MiB      dirsize
  7.53 KiB      dirsize.go
  2.63 KiB      bytes.go
  1.70 KiB      dirsize_test.go
  1.58 KiB      README.md
  1.07 KiB      LICENSE
  1.00 KiB      packaging.sh
     847 B      go.sum
     483 B      .gitattributes
     283 B      .gitignore
     281 B      go.mod
      40 B      .codex
      40 B      .aws
      40 B      .agents
```

## License

[MIT](LICENSE)
