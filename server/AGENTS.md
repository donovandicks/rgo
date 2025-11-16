# Agents

The current directory contains all backend related code.

## Tooling

* **Language:** [Golang v1.25](https://go.dev/doc/)
* **Database:** [Postgres v18](https://www.postgresql.org/docs/current/index.html)
* **Build:** [mise](https://mise.jdx.dev/) and [Docker](https://www.docker.com/)
* **Observability:** OpenTelemetry

## Build & Test

* Build: `mise run build`
* Check formatting: `mise run check`
* Run linter: `mise run lint`
* Execute *all* tests: `mise run test`
  * This automatically runs `mise run check` and `mise run lint`
* Execute *specific* tests: `mise run test <directory|file>`
  * This must use Go syntax, e.g. `./dir/subdir/...`, for the argument
* Execute integration tests: `mise run test-integration`

> [!IMPORTANT]
> A feature is not complete until all tests and builds are successful.

## Code Conventions

### Golang

* Use modern Golang (v1.25) with the latest conventions and syntax.
  * This includes the [`loopvar` fix](https://go.dev/blog/loopvar-preview) which has been implemented since Golang v1.23.
* We leverage [Huma](https://huma.rocks/) for the API framework. Refer to their website for documentation.
  * Do NOT use any other HTTP or web framework.
* All API routes should be defined in [`pkg/api`](./pkg/api/) under folders for the appropriate domain.
  * Create a new folder if one does not exist.
* Names in code should be meaningful and descriptive. Never use the words "Manager" or "Helper" when naming something.
* All public types, methods, functions, and fields should have documentation that describes *what* something does and *why*, but should not reveal implementation details.
* Inline comments should add context that is not obvious from the code itself.

### Testing

* Write tests in files with the `_test` suffix.
  * The package name should also end with the `_test` suffix.
* Use table-driven testing as often as possible.

## Contributing

* ALWAYS create a new branch when making changes.
  * Use the command `git switch -c <branch name>`
* NEVER commit directly to `main`.
* Using the naming convention `<category>/<short-kebab-description>`.
  * Valid categories are `feat`, `bug`, `chore`, and `perf`.
* Commit changes in logical, related groups to track progress.
  * Use the command `git commit -m "<message>"`
  * Commits should be reasonably sized for review and rollback.
  * Include a short summary line with a more detailed paragraph (3-5 sentences)
  * Explain why the commit was necessary
* ALWAYS end commits with the signature `Commit produced by Amp Code`
* ALWAYS include new or updated tests or additional test cases for changes.
