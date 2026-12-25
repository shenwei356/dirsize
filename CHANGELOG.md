# Changelog

## v1.3.0 (2026-12-25)

- Add repeatable `-e` to exclude files and directory trees by name, path, or glob. Name patterns match at any depth (e.g. `-e '.*'` skips hidden entries). Use `-e ./name` to exclude only that path.
- Add `-H` to list immediate hidden directories and count their contents.
- Add `-A` to count only logical file and link sizes, and `-D` to count allocated filesystem space on Linux, macOS, FreeBSD, and OpenBSD.
- Count symbolic links themselves by default. Use `-L` to follow their targets.
- Count files even when their contents cannot be read.
- Add `-V` to print the version.

## v1.2.2 (2026-09-12)

- Report and skip files that cannot be opened or inspected, while continuing the scan.
- Expand release builds to ARM64, FreeBSD, and OpenBSD, and provide archive checksums.

## v1.2.1 (2024-08-14)

- Include each directory's own size in totals and show the exact byte count alongside the readable total.
- Round displayed sizes to two decimal places.

## v1.2.0 (2024-08-14)

- Add `-k` for decimal units such as kB and MB. Binary units such as KiB and MiB are the default.
- Report the target's size for symbolic links encountered during a directory scan.
- Add Go module support.

## v1.1 (2020-12-16)

- List the largest entries first by default and highlight directory names in blue.
- Read file sizes from metadata instead of loading entire files into memory.
- Add packaging for Linux, macOS, and Windows.

## v1.0 (2014-11-12)

- Summarize directory totals and the sizes of their immediate files and subdirectories.
