# Changelog

## v1.3.0 (2026-12-25)

- Add repeatable `-e` to exclude files and directory trees by path or shell glob.
- Count symbolic links themselves by default. Use `-L` to follow file and directory targets.
- Count files using filesystem metadata even when their contents cannot be opened for reading.
