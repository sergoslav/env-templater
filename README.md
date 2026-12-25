# env-templater

Generate a `.env` file from one shared template and a YAML configuration.
Keep common settings in one place, substitute values such as database hosts,
and include lines only where they apply.

## Try it locally

From the repository root with Go 1.20 or newer, run

```sh
go run . -c example/env-templater.yaml -s example/.env.template -e debug -d .env.preview
cat .env.preview
```

Compare the [template](example/.env.template) and [configuration](example/env-templater.yaml)
with the generated files for [debug](example/.env.debug) and [dev](example/.env.dev).

## Install

```sh
go install github.com/sergoslav/env-templater@latest
```

To install the current checkout, use `go install .`. Make sure the Go binary
directory is on your `PATH`.

## Create your own template

Save the following as `.env-templater.yaml`.

```yaml
environment:
  - name: dev
    replacers:
      host: localhost
  - name: prod
    replacers:
      host: db.internal
```

Create `.env.template` alongside it.

```dotenv
APP_NAME=shop
DB_HOST={{host}}
dev-LOG_LEVEL=debug
prod-LOG_LEVEL=warn
```

Run `env-templater -e prod` to create or replace `.env` with

```dotenv
APP_NAME=shop
DB_HOST=db.internal
LOG_LEVEL=warn
```

Run `env-templater` without flags to switch back to `dev`.

## Options

| Flag | Default | Purpose |
| --- | --- | --- |
| `-c` | `.env-templater.yaml` | YAML configuration |
| `-s` | `.env.template` | Input template |
| `-e` | `dev` | Environment name, case-sensitive |
| `-d` | `.env` | Output file in an existing directory |

## Rendering rules

- Environment names must be unique and nonempty. An unknown selection fails before writing.
- Only a configured name followed by a hyphen at the start of a line counts as a prefix.
  The longest match wins. The selected prefix is stripped and lines for other
  configured environments are skipped. Unrecognized prefixes stay in the output.
- Substitution runs once on every retained line, including comments. Unknown
  placeholders stay unchanged. Values are inserted literally, without quoting,
  escaping, shell expansion or recursive substitution.
- Blank lines are preserved. Each output line ends with LF.
- The legacy `configs.removeExtraEnv` field has no effect and can be omitted.

The output replaces the entire file. On Unix the new file is private to the
current user (mode `0600`). Existing permissions are not carried over.
Output symlinks and paths pointing to either input are rejected.
Keep secrets and generated files out of version control.

## Development

```sh
go test ./...
go vet ./...
goreleaser check
```

Release configuration uses GoReleaser v2.

## License

[MIT](LICENSE)
