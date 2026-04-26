# Hysteron build recipe

This scaffold has been implemented as a Go CLI. The active code is split between:

- `main.go` for the thin executable entry point
- `internal/cli` for command parsing and JSON output
- `internal/hysteron` for decision hysteresis scoring, recommendations, CSV/JSON decoding, and pattern reports

Verification command:

```sh
export PATH="$HOME/go/bin:$PATH" && go test ./... && go build -o hysteron .
```
