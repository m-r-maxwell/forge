# Forge improvement plan

## What this project is

Forge is a small Go/Cobra command-line project generator.  Its commands create
starter Go (`blank`, `cli`, `rest`, `service`) and Python (`python`,
`python-gui`, `python-class`) projects, plus convenience commands for project
metadata, README files, Taskfiles, directory trees, models, and test stubs.
Templates are embedded from `templates/`; command definitions live in `cmd/`;
generation behavior is concentrated in `pkg/`.

The project is a useful learning-oriented foundation, but the current design
treats a generator as a sequence of process-wide side effects.  The main
engineering objective should be to make generation deterministic, safe to
retry, and independently testable.

## Current status

The embedded template migration is now committed on the refactor branch.
The CLI, service, and Python class use typed template data; Go scaffolds
have compile checks and Python scaffolds have syntax checks. The remaining
items below are the original roadmap, not a list of current bugs. External
template packs and a template discovery interface are still future work.

## Highest-priority improvements

### 1. Make generated projects reliably build and run

- Replace the placeholder CLI template with a working program that imports its
  generated `cmd` package and calls `Execute()`. Populate the Cobra command's
  `Use`, description, and module import path from generator data.
- Make the REST template internally consistent. It currently emits middleware
  that imports `golang.org/x/time/rate`, but no dependency is declared or used
  by `main`; either generate a complete, compiling server with that dependency
  or keep the template standard-library-only.
- Add an integration test for every template: generate into a temporary
  directory, then run the appropriate build/test command (`go test ./...` for
  Go, syntax checking for Python). This is the most valuable regression suite
  for a scaffolding tool.
- Avoid relying on `go get` as an implicit success condition. Report command
  output on failure and make required tooling/dependency availability clear.
  During review, a generated CLI failed because Cobra was not available, and
  the tool returned only `exit status 1`.

### 2. Stop changing the process working directory

`pkg` repeatedly calls `os.Chdir`, and never restores the original directory.
That creates hidden coupling between every step and means later actions (such
as the persistent `--readme` behavior) run in a different directory than the
caller started in. Build every output path with `filepath.Join(destination,
...)` instead. Pass a destination directory and a generator configuration to
functions, and set `cmd.Dir` for child processes when needed.

This change will make functions composable, allow tests to run in parallel,
and prevent a partial failure from leaving the CLI in an unexpected directory.

### 3. Introduce a real generation API and error model

- Have package functions return `error`; do not call `os.Exit` in helpers or
  library code. `main`/Cobra should be the only layer that maps errors to
  messages and exit codes.
- Replace `Run` with `RunE` in Cobra commands so errors retain context and
  Cobra handles failures consistently.
- Use typed options, e.g. `GenerateOptions { Destination, ModulePath,
  InitializeGit, Overwrite, DryRun }`, rather than package-level mutable flags.
- Validate names before writing anything: reject path traversal, absolute
  paths, invalid Go module/package identifiers, and invalid Python class names.
- Plan writes first, reject collisions by default, and use an explicit
  `--force` (or interactive confirmation) for overwrites. `os.Create` can
  silently truncate an existing file.

### 4. Fix generator correctness and idempotency

- Check every returned error. Several `changeDir`/`createDir` calls are
  currently ignored.
- Make `models`, `service`, and `python-class` operate at a supplied path
  without leaving the caller inside the newly created directory.
- Generate valid, idiomatic package and type names. A service name is currently
  interpolated directly into both (`package <name>` and `<name>Service`), which
  breaks for common names containing hyphens, spaces, or capitalization.
- Rework `forge test`: at repository root it derives `package .`, which is
  invalid Go. Use `go list` to determine package names, skip generated/vendor
  directories, and emit meaningful tests only where a safe convention exists.
- Make README behavior explicit and safe. `doc` and `--readme` duplicate code,
  always overwrite `README.md`, and report the command's `--git` flag rather
  than inspecting the generated repository.

## Product and user-experience improvements

### 5. Define the CLI contract

- Use consistent command names and documentation (`rest` vs. “web”, `doc` vs.
  “documentation”), argument behavior, aliases, capitalization, and examples.
  The README says blank/CLI names may be prompted for, but the implementation
  requires exactly one argument.
- Add global flags such as `--output`, `--module`, `--dry-run`, `--force`, and
  `--no-format`; ensure `--git` and `--readme` work uniformly for all project
  generators.
- Present structured progress and actionable errors (which file or subprocess
  failed, its output, and how to recover). Avoid generic messages such as
  “Starting to forge....”.
- Add shell completion installation guidance and OS-neutral installation
  instructions. The current Taskfile uses privileged moves to system paths,
  which is not a portable distribution strategy.

### 6. Treat templates as versioned products

- Use Go's `text/template` with a documented data model instead of raw strings
  where names, modules, ports, package names, or metadata vary.
- Give each template a small manifest: language, required tools, generated
  files, required dependencies, and verification command.
- Offer a discoverable `forge list` / `forge template <name>` interface and
  template-specific options rather than growing the root command indefinitely.
- Include baseline production hygiene in generated Go services: context-aware
  shutdown, request timeouts, health endpoint, structured logging, config from
  environment, and a small test. Keep “minimal” and “production service”
  templates separate so neither surprises its audience.

## Maintainability and release engineering

### 7. Establish quality gates

- Add unit tests for validation, file planning, naming, non-overwrite behavior,
  and command construction; add end-to-end template tests as described above.
- Run `go test ./...`, `go vet ./...`, `gofmt -w` verification, and optionally
  `staticcheck` in CI on every change. The repository currently has no test
  files.
- Add a release workflow using GoReleaser (or equivalent), checksummed
  cross-platform archives, version injection via build flags, and a Homebrew/
  Scoop distribution path. Do not ask users to copy binaries into protected
  system directories.
- Add a `LICENSE`, contribution notes, supported Go-version policy, changelog,
  and security/reporting guidance.

### 8. Clarify ownership and repository state

- Rename the implementation package from `muir` to `pkg` or, preferably, a
  descriptive package such as `generator`; the import path and declared name
  presently disagree.
- Standardize exported identifier naming (`CLI`, `MDL`, etc.) and package
  layout; split filesystem, subprocess, template rendering, and command
  concerns.
- Keep template migrations atomic. The current worktree contains an uncommitted
  move from `str/strings.go` to the untracked `templates/` directory, alongside
  source edits and a deletion. Commit it as one validated change before further
  refactoring so builds are reproducible from version control.
- Use a conventional `README.md` filename (the repository uses `ReadMe.MD`) and
  refresh it from the actual command help.

## Suggested delivery order

1. Commit and validate the template-directory migration; add the first
   generate-and-build integration tests.
2. Refactor generation around destination paths and returned errors, while
   preserving current commands.
3. Correct the CLI/REST templates and add validation, collision protection, and
   `--dry-run`.
4. Improve documentation, template discovery, and generated-project quality.
5. Add CI and a repeatable release/distribution pipeline.

This ordering concentrates first on trust: a user should never receive a
partially generated, non-compiling project or lose an existing file without an
explicit choice.
