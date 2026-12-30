# go-otel: offline Go + OpenTelemetry bundle

Everything needed to compile Go code that uses OpenTelemetry on a closed
(offline) network.

| Path | What it is |
|------|------------|
| `toolchain/go1.27.5.windows-amd64.zip` | Official Go compiler for Windows 64-bit (zip, no installer). SHA256: `d32fac0b088b92c35df5c230fd5e8a71f3b68c5196c5c53dd349cbcb989e1847` |
| `vendor/` | Full source of `go.opentelemetry.io/otel` (API, SDK, stdout exporter) and all its dependencies |
| `go.mod`, `go.sum` | Module definition and checksums |
| `main.go` | Small example that creates a span and prints it |

## Setup on the closed network (once)

1. Unzip `toolchain/go1.27.5.windows-amd64.zip` to a folder, for example `C:\go`.
   The zip contains a `go` folder, so you get `C:\go\go\bin\go.exe`
   (or unzip to `C:\` to get `C:\go\bin\go.exe`).
2. Add the `bin` folder to `PATH` (System Properties > Environment Variables).
3. Tell Go never to go online (run once, in Git Bash or cmd):

   ```
   go env -w GOFLAGS=-mod=vendor
   go env -w GOPROXY=off
   go env -w GOTOOLCHAIN=local
   go env -w GOSUMDB=off
   ```

4. Check: `go version` should print `go1.27.5 windows/amd64`.

## Build

```
cd go-otel
go build -o go-otel.exe .
./go-otel.exe
```

## Using otel in your own code

- Easiest: put your code in this module (new packages in sub-folders).
- If you import an otel package that is **not** in `vendor/` yet (for example
  the OTLP exporter), add the import here on the internet-connected machine, run
  `go mod tidy && go mod vendor`, and copy the bundle again.
