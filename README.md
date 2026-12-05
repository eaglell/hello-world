# hello-world

A minimal Go project that prints a greeting. It exists to verify the toolchain,
the build, and the test suite end to end.

## Requirements

- Go 1.24 or newer (developed against Go 1.27.4)

## Build

```powershell
go build ./...
```

This compiles every package and produces the `hello` binary in the current
directory.

## Test

```powershell
go test ./...
```

## Run

```powershell
go run ./cmd/hello
go run ./cmd/hello Gopher
```

Output:

```
Hello, World!
```

## Layout

```
cmd/hello/         command-line entry point
internal/greeting/ greeting logic and its tests
```
