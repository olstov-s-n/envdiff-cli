# envdiff-cli

Compare two captured environment files and report the keys that were added,
removed or changed. Parsing is line oriented and streaming, so multi-megabyte
exports cost nothing extra, and the binary needs nothing outside the Go
standard library.

## Quick start

```
git clone https://github.com/olstov-s-n/envdiff-cli
cd envdiff-cli
go build -o envdiff .
./envdiff --left prod.env --right staging.env
```

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--left` | required | Baseline env file. |
| `--right` | required | Env file compared against the baseline. |
| `--format` | `text` | `text` for humans, `json` for scripts. |
| `--only` | all | Comma separated subset of `added`, `removed`, `changed`. |
| `--quiet` | `false` | Skip the trailing summary line. |

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | No differences in the selected statuses. |
| `1` | At least one difference was found. |
| `2` | Bad flags, unreadable input or a parse error. |

## Example

`prod.env`:

```
API_URL=https://api.internal
LEGACY_MODE=on
```

`staging.env`:

```
API_URL=https://staging.internal
FEATURE_FLAGS=beta
```

```
$ ./envdiff --left prod.env --right staging.env
~ API_URL: "https://api.internal" -> "https://staging.internal"
+ FEATURE_FLAGS=beta
- LEGACY_MODE=on
3 changes: 1 added, 1 removed, 1 changed
```

With `--format json` the same report comes back grouped by status, with keys
sorted alphabetically and values kept as strings.

## Parsing rules

Blank lines and `#` comments are skipped, a leading `export` is dropped, single
and double quotes are stripped from values, and the last assignment for a key
wins. A line without `=` or a key that does not match `[A-Za-z_][A-Za-z0-9_]*`
stops the run with exit code `2`.

## Tests

```
go test ./...
```
