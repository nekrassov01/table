# Development

This document is the command reference for maintainers.

## Table of contents

- [Development](#development)
  - [Table of contents](#table-of-contents)
  - [Examples](#examples)
  - [Tests](#tests)
  - [Coverage](#coverage)
  - [Benchmarks](#benchmarks)
  - [Validation](#validation)
  - [Workflow dependencies](#workflow-dependencies)

## Examples

Use `target`, `mode`, and `data` to select the output package, API, and data set. All three variables are optional; selecting `data` also requires `mode`.

| Purpose                                 | Command                                                   |
| --------------------------------------- | --------------------------------------------------------- |
| Regenerate the examples catalog         | `make generate`                                           |
| Run every example                       | `make example`                                            |
| Run every text example                  | `make example target=text`                                |
| Run every text `Table` example          | `make example target=text mode=table`                     |
| Run the text ASCII `Table` example only | `make example target=text mode=table data=ascii`          |

Running `make example` without `target` is equivalent to `target=all`. With `target=all`, selecting `data` runs it only for output packages that provide that data set.

## Tests

Run tests from the repository root. Every test command enables the race detector and coverage collection and updates `coverage.out`.

- Unit tests follow the table-driven test template and exercise functions and methods directly.
- Contract tests verify the `Table` and `Stream` lifecycles and error handling.
- Golden tests verify the exact output bytes.

When behavior changes, update the relevant tests, user documentation, and package comments.

| Purpose                 | Command                                                      |
| ----------------------- | ------------------------------------------------------------ |
| Run all tests           | `make test target=all`                                       |
| Test the root package   | `make test target=table`                                     |
| Test internal packages  | `make test target=internal`                                  |
| Test `text`             | `make test target=text`                                      |
| Test `html`             | `make test target=html`                                      |
| Test `markdown`         | `make test target=markdown`                                  |
| Test `backlog`          | `make test target=backlog`                                   |
| Test `csv`              | `make test target=csv`                                       |
| Run only contract tests | `make test target=contract`                                  |
| Run only golden tests   | `make test target=golden`                                    |
| Run one test            | `make test target=markdown run='^TestGolden_TableAutolink$'` |

Running `make test` without `target` is equivalent to `target=all`. The `run` argument accepts the regular expression passed to `go test -run`.

## Coverage

Generate an HTML report from the `coverage.out` file produced by `make test`:

```sh
make cover
```

The report is written to `coverage.html`.

## Benchmarks

The benchmarks live in a separate Go module. The root `Makefile` changes into the `benchmarks` directory before running them.

| Purpose                           | Command                        |
| --------------------------------- | ------------------------------ |
| Run all benchmarks                | `make bench target=all`        |
| Benchmark `text`                  | `make bench target=text`       |
| Benchmark `html`                  | `make bench target=html`       |
| Benchmark `markdown`              | `make bench target=markdown`   |
| Benchmark `backlog`               | `make bench target=backlog`    |
| Benchmark `csv`                   | `make bench target=csv`        |
| Compare external packages         | `make bench target=comparison` |
| Measure without pooled workspaces | `make bench target=cold`       |

Running `make bench` without `target` is equivalent to `target=all`. Regular benchmarks use `benchtime=10000x` and `count=5`, and write CPU and memory profiles to the `benchmarks` directory. Both values can be overridden:

```sh
make bench target=html benchtime=20000x count=10
```

Each `Cold` benchmark runs garbage collection twice per iteration to discard the `sync.Pool` workspace, and uses `benchtime=100x` and `count=1`.

The media-specific `ValueInputMixed` and `ValueInputSmallInts` benchmarks include caller-side row construction and rendering for 1000 rows of eight cells. The two cases separate inputs that normally box from integers already served by the runtime's shared values. `Table` constructs the table before timing and creates flat cell storage per render; Stream reuses a single row buffer. These cases live in `benchmarks/pkg_*_test.go` and are included in the existing per-format benchmark targets. Run without profiling for timing comparisons:

```sh
cd benchmarks
go test -run '^$' -bench '^Benchmark(Text|HTML|Markdown|Backlog|CSV)(Table|Stream)ValueInput' -benchmem -benchtime=200ms -count=10
```

The media-specific `TransformerValue` benchmarks measure 1000 rows with string and integer callbacks that return existing strings. `Table` constructs the table and prepares Values before timing; `Stream` constructs each row in a reusable buffer during the timed iteration. This separates callback input boxing from allocations needed to build formatted output strings.

CI runs every regular and `Cold` benchmark once with `benchtime=1x` as a smoke check. These runs detect benchmark execution failures; use the comparison process in [`BASELINE.md`](BASELINE.md) to evaluate performance changes.

## Validation

Static analysis and vulnerability checks can be run separately or as part of the complete validation sequence.

| Purpose                                                                    | Command      |
| -------------------------------------------------------------------------- | ------------ |
| Run static analysis                                                        | `make lint`  |
| Check for known vulnerabilities                                            | `make vuln`  |
| Run tests, coverage, benchmarks, static analysis, and vulnerability checks | `make check` |

`make lint` and `make vuln` install their required tools when they are not already available.

CI also vets the Go command packages under `.agents/skills`, which are not included in the `./...` package pattern.

## Workflow dependencies

GitHub Actions dependencies are pinned in `.github/workflows/actions.lock`. Workflow files use full version tags.
The lockfile covers direct and transitive actions. It does not pin tools downloaded by actions or shell commands.

After authenticating with `gh auth login`, run the install command from the
[Verify lockfile workflow](../.github/workflows/verify-lockfile.yml) to use the same `gh-actions-lock` version as CI.

After adding a workflow or changing an action reference, regenerate and verify the lockfile:

```sh
gh actions-lock
gh actions-lock --verify
```

Review and commit the workflow changes together with the generated lockfile. Do not edit the lockfile by hand.
Use `gh actions-lock --verify-local` for an offline coverage check; it does not verify upstream commits.

The Verify lockfile workflow runs the full verification when workflow files change.
Dependabot updates the lockfile together with action references through the existing `github-actions` configuration.

The Dependency review workflow checks dependency changes in every pull request and fails when they introduce known vulnerabilities.
It uses the default settings of `actions/dependency-review-action` without additional license restrictions.

See GitHub's [workflow lockfile guide](https://docs.github.com/en/actions/how-tos/secure-your-work/lock-workflow-dependencies) for details.
