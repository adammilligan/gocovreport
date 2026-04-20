# gocovreport

A CLI tool that prints a nice Go test coverage report in the terminal (similar to `vitest --coverage`).

## Install

```bash
go install github.com/adammilligan/gocovreport/cmd/gocovreport@latest
```

## Usage

Run tests and print the report:

```bash
gocovreport run ./...
```

Read an existing `coverprofile`:

```bash
gocovreport from-profile ./cover.out
```

