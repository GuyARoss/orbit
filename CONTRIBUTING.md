# Contributing to orbit

## Finding a task

Before contributing to this project, please ensure that an open issue first exists outlining that issue you plan to resolve.

## Running the project

To run the project, please first download the required tools.

- nodeJS >= v11
- golang 1.14

## Building the project

After golang is installed on your machine, you can build with `go run build`

## Running tests

### Requirements

- lighthouse CLI `npm i -g lighthouse`
- pytest `pip install pytest`

You can run the entire test suite with `make test` or the go tests with `make gotest` or integration tests with `make integrationtest`

## Setting the release version

Run `python3 scripts/set-version.py 0.29.0` from the repository root. Add
`--dry-run` to preview the change. A leading `v` is optional.

The script updates the CLI, docs header, and first release entry in both
`CHANGELOG.md` and `web/pages/changes.jsx`. It keeps the release dates and
notes intact. For a new release, add those entries first to preserve the
previous release.

The script rebuilds and verifies the [documentation](web/readme.md) and runs
`npm ci` in `web/` if dependencies are missing. Review the generated files
in `docs/` along with the source changes before tagging the release.

## Committing code

This project uses the golang project standard for commit messages, you find it [here](https://go.dev/doc/contribute#commit_messages).
