# Agents

## Tooling

* **Language:** [Golang v1.25](https://go.dev/doc/)
* **Database:** [Postgres v18](https://www.postgresql.org/docs/current/index.html)
* **Build:** [mise](https://mise.jdx.dev/) and [Docker](https://www.docker.com/)
* **Observability:** OpenTelemetry

## Build & Test

To build the app, run the following command:

```shell
mise run build
```

To execute tests, run the following command:

```shell
mise run test
```

A feature is not complete until all tests and builds are successful.

Read the [`mise` config](./mise.toml) for all available commands.

## Conventions

We use modern Golang on the latest version 1.25. The latest Golang
conventions and standards should be followed as often as possible.
This includes the [`loopvar` fix](https://go.dev/blog/loopvar-preview) which has been implemented since Golang
v1.23.

Tests should be written in files named after the original file with
the `_test` suffix. Test packages should be named after the package
being tested with the `_test` suffix. When appropriate, tests should
be implemented with the "Test Cases" pattern where an array or map
of possible test cases is defined and iterated over in a loop.

We leverage [Huma](https://huma.rocks/) for the API framework. Refer to their website
for documentation. Do not use any other frameworks for HTTP APIs.
All API routes should be defined in [`pkg/api`](./pkg/api/) under folders for
the appropriate domain. Create a new folder if one does not exist.
View the existing code for the appropriate style and structure.

Names in code should be meaningful and descriptive. Never use the
words "Manager" or "Helper" when naming something.

All public types, methods, functions, and fields should have documentation
that describes *what* something does and *why*, but should not reveal
implementation details. Inline comments should add context that is not
obvious from the code itself. Never write inline comments that only
say exactly what the line of code is doing.

## Contributing

If you are on the main branch, you MUST create a new branch for your work
using the following command:

```shell
git switch -c <branch name>
```

The branch name should start with an identifier indicating the purpose of
the branch, like `feat/` for feature, `bugfix/` for bug fixes, etc.

Groups of logical, related changes should be saved with a commit to track
progress. Keep your commits reasonably sized so they can be easily
reviewed and rolled back if necessary.

```shell
git commit -m "<message>"
```

Every commit message should include a short summary line with a more detailed
paragraph explaining **why** the commit was necessary. Keep it between 3-5
sentences.

You MUST add a signature at the end of every commit message with the
following text:

`Commit produced by Amp Code`

All changes should be accompanied by new or updated tests. All tests should
pass for each commit.
