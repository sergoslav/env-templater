# Changelog

## v0.3.0

- Preview rendered output with `--dry-run` and reject unresolved placeholders with `--strict`. Combine both to validate a template without changing files.
- Check the installed version with `--version`. All original flags now have long aliases.
- Match complete environment prefixes and prefer the longest match. Apply substitutions in a single pass.
- Preserve existing output on rendering errors and prevent accidental overwrites of input files.

### Upgrade notes

- Output files are replaced with private files (0600 on Unix). Output symlinks are rejected. Check permissions if another user reads the generated file.
- Environment names must be unique and nonempty. Nested replacements are no longer expanded.
- Building from source requires Go 1.26 or newer. The YAML dependency is now `go.yaml.in/yaml/v3` v3.0.6.
