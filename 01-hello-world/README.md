# 01 — Hello World

The starting point: a minimal program with a testable function.

## Run

```bash
go run .
go test ./...
```

## What this covers

- **Packages**: `package main` makes a runnable program.
- **Functions**: `greet` takes a string and returns a string; `main` prints it.
- **Table-driven tests**: cases are described as data and run with `t.Run`.
- **testify**: `require` stops a test on failure, `assert` reports and continues.
- **Modules**: this folder has its own `go.mod`, so its dependencies are its own.
