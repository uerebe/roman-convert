# roman-convert

Small CLI and HTTP endpoint that converts between integers and Roman numerals. It accepts 1..3999, rejects non-canonical spellings like `IIII`, and keeps the whole thing dependency-free so it builds with the Go toolchain alone.

## Behavior

- Integers must be in 1..3999; anything else returns a range error.
- Parsing is case-insensitive but canonical: `mmxxiv` is fine, `IIII` is not.
- `--to roman` is the default target, `--to int` goes the other way.
- `--serve :8080` exposes `GET /convert` and `GET /healthz`.
- Errors go to stderr with a non-zero exit code; successful output is a single line.

## Usage

```
go run . 1987 --to roman
MCMLXXXVII

go run . MCMLXXXVII --to int
1987
```

HTTP mode:

```
go run . --serve :8080
curl 'http://localhost:8080/convert?value=1987&to=roman'
{"input":"1987","target":"roman","output":"MCMLXXXVII"}
```

## Layout

- `roman.go` holds the conversion table and validation.
- `main.go` parses arguments and wires the exit codes.
- `http.go` contains the handler, the server, and the small client helper.
- `roman_test.go` covers ranges, canonical checks, argument parsing, and exit codes.

## Caveats

The converter stops at 3999 because standard Roman numerals have no zero and no subtractive forms above that. There is no persistent state and no authentication on the HTTP endpoint, so bind it to localhost.

## Tests

```
go test ./...
```
