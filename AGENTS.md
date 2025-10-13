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
being tested with the `_test` suffix.

We leverage [Huma](https://huma.rocks/) for the API framework. Refer to their website
for documentation. Do not use any other frameworks for HTTP APIs.
All API routes should be defined in [`pkg/api`](./pkg/api/) under folders for
the appropriate domain. Create a new folder if one does not exist.
View the existing code for the appropriate style and structure.

Names in code should be meaningful and descriptive. Never use the
words "Manager" or "Helper" when naming something. All public types,
methods, functions, and fields should have documentation that describes
*what* something does and *why*, but should not reveal implementation
details.
