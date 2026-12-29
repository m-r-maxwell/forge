# Forge

<p align="center">
  <img src="forge.png" alt="Forge logo" width="250">
</p>

Forge is a Go command-line tool for scaffolding small Go and Python projects.
It is built with [Cobra](https://github.com/spf13/cobra) and is intended to
remove the repetitive setup work when starting an experiment or learning
project.

## Install and build

Forge requires Go 1.23 or newer to build from source.

```sh
go build -o forge .
./forge --help
```

To install it in your Go bin directory:

```sh
go install .
```

Ensure `$(go env GOPATH)/bin` is on your `PATH` before running `forge` from
another directory.

## Create a project

All project-generating commands require a project name and create that
directory inside your current working directory.

```sh
forge blank my-go-app
forge cli my-cli
forge rest my-api
forge python my-script
forge python-gui my-gui
```

Aliases: use `forge b my-go-app` or `forge new my-go-app` for `blank`, and
`forge c my-cli` for `cli`.

Use `--git` (or `-g`) with `blank`, `cli`, or `rest` to initialize Git.
`--readme` (or `-r`) adds a README in the new project directory without
replacing an existing file. Utility commands do not write a README via this flag.

```sh
forge cli my-cli --git --readme
```

### Generated project types

| Command | What it creates |
| --- | --- |
| `forge blank <name>` | Minimal Go module with `main.go`. |
| `forge cli <name>` | Runnable Cobra CLI. The generated `main.go` calls `cmd.Execute()`. |
| `forge rest <name>` | Minimal `net/http` service with `models`, `middleware`, and `helpers` directories. |
| `forge grpc <name> [--module <path>]` | Unary Go gRPC starter, schema, generation guide, and a real RPC test. Requires a new destination directory. |
| `forge service <name>` | A standalone Go service source file. Hyphens in the directory name become underscores in Go identifiers. |
| `forge python <name>` | Python `app.py` and a virtual environment. |
| `forge python-gui <name>` | Tkinter `app.py` and a virtual environment. |
| `forge python-class <dir> <ClassName>` | A Python class file in the supplied directory. |

To preview a CLI scaffold or choose a Go module path independently of the
output directory:

```sh
forge cli my-cli --module github.com/example/my-cli --git --readme --dry-run
forge cli my-cli --module github.com/example/my-cli --git --readme
```

For example, `forge grpc greeter --module example.com/greeter` scaffolds
without installing anything. Open `greeter/GRPC.md` for the pinned stub
generation steps. Generated apps require Go 1.26 or newer; Forge stays on Go 1.23.


The preview lists the planned outputs and reports existing files as collisions
with a nonzero exit status. It does not create anything or run Go or Git. Actual
generation uses the same collision checks before writing. These flags are
currently specific to `forge cli`. Without `--module`, the positional argument
still serves as both the destination and module path.

The `cli` template depends on `github.com/spf13/cobra` and records the pinned
dependency in the generated module. The first generation may need network
access if that module is not already in your local Go module cache.

## Project utilities

| Command | Description |
| --- | --- |
| `forge models` | Create `models/models.go` in the current directory. |
| `forge doc [--name <name>]` | Write a basic `README.md` for the current directory. |
| `forge info` | Print the current project's path, name, Forge version, and Git status. |
| `forge task` | Create a default `Taskfile.yaml` when one does not already exist. |
| `forge task --list` | List tasks using the installed Task runner. |
| `forge structure [path]` | Print a directory tree, skipping hidden directories, Python virtual environments, and `__pycache__`. |
| `forge test` | Create one placeholder test for each Go package directory without tests. |

`forge doc` refuses to replace an existing `README.md`. `forge test` skips
existing test files, hidden directories, vendor, testdata, and nested modules.

## Shell completion

Cobra provides completion scripts through the built-in command:

```sh
forge completion zsh
forge completion bash
forge completion fish
forge completion powershell
```

Follow your shell's normal completion-installation instructions to place the
output in the appropriate completion directory.

## Development

Run the checks before opening a pull request or making a release:

```sh
go test ./...
go vet ./...
gofmt -w .
```

The test suite checks generated Go code and, when `python3` is installed,
syntax-checks the Python scaffolds.

### Editing built-in templates

Scaffold files live in [`templates/`](templates/) and are bundled into the Forge
binary with `go:embed`. Rebuild Forge after editing one. Files with variable
content use Go templates: `ModulePath` and `CommandName` for the Cobra CLI,
`Identifier` for the Go service, and `ClassName` for the Python class. Other
scaffolds are copied as-is. Go output is formatted after generation. The
Docker and gRPC assets are not exposed as commands.

## Scope and roadmap

Forge began as a way to learn Go CLI tooling and remains intentionally small.
The prioritized technical roadmap is in [improvements.md](improvements.md).

## Desktop (Wails v3)

`forge desktop my-app --module example.com/my-app` creates a native desktop starter using Wails v3.2.0, Go 1.26+, and plain embedded HTML/CSS/JS. No Node/npm dependencies. See generated DESKTOP.md for prerequisites, build and test commands. Generation refuses existing directories; it does not install or download tools. Files and optional Git initialization are completed in a temporary sibling directory first. Returned generation failures clean up staging and leave the destination untouched, so a retry can succeed. A destination created during generation is a collision; Forge preserves it. Forge reserves the final directory exclusively and moves the completed staged entries into it; a returned move failure rolls back already moved entries. Filesystem cleanup failures are reported explicitly. This is not a crash-atomic filesystem transaction; abrupt termination during the final short move can require manual cleanup.
