# RGO Agents

## Project Structure

The project is organized as a polyglot monorepo with a few top-level directories
that cover the major sections of the application. The codebase contains
TypeScript, JavaScript, Golang, and SQL code.

- `./.github/` - Contains all GitHub Actions workflow definitions.
- `./frontend/` - Contains all frontend (TypeScript) code.
- `./k6/` - Contains performance test scripts using plain JavaScript and k6.
- `./postgres/` - Contains initialization scripts written in SQL for Postgres.
- `./server/` - Contains all backend (Golang) code.
- `./testdata/` - Contains data files (JSON and YAML) that can be used for
  testing.

### Top-level Files

There are a few files at the top-level which are relevant for the build system.

- `Dockerfile` - Container file for the backend server.
- `web.Dockerfile` - Container file for the frontend app.
- `deno.jsonc` - Deno (TypeScript) configuration file.
- `docker-compose.yml` - Docker compose configuration file.
- `go.mod` - Golang configuration file.
- `mise.toml` - Configuration for the task runner (mise).
- `vite.config.ts` - Configuration for vite (build tool for the frontend).

## Language Tooling

You can see the current versions of the language runtimes in the
`.tool-versions` file at the top level.

If you do not recognize a tool version, use a Google Search to identify it.

### TypeScript

We use the Deno runtime for TypeScript. The project has been curated
specifically for use with Deno. NEVER use `npm`, `pnpm`, `yarn` or any other
package manager for TypeScript or frontend code.

`deno` is binary available in the system. It has an equivalent to `npm run`
which is `deno task`. To see all scripts available, run `deno task`. To execute
a script, run `deno task <script-name>`.

### Golang

We use the standard `go` language binary for Golang.

## Build & Test

### Frontend

`deno` has a built-in task runner so we leverage it to manage frontend scripts.
Remember the following:

- To run checks for formatting, linting, and type checks, run
  `deno task lint-all`.
- To run the dev server, run `deno task dev`.
- To build the frontend, run `deno task build`.
- To preview the built frontend, run `deno task preview`.

### Backend

Since `go` does not have a built-in task runner, we leverage `mise` to manage
backend scripts. Remember the following:

- To run checks for formatting and linting, run `mise run lint-all`.
- To run unit tests, run `mise run test-unit`.
- To run integration tests, run `mise run test-integration`.
- To build the backend server, run `mise run build-backend`.
- To build the backend container, run `mise run build-backend-container`.

For any of these commands, you can pass the `--help` flag to see usage
information.

## Contributing Guidelines

The project is using `git` for version control.

NEVER make changes directly to the `main` branch.

- To check your current branch, run `git branch --show-current`.
- To checkout a new branch, run `git switch -C <branch-name>`.
- To commit a change to your branch, run `git commit -m "<commit-message>"`.
  - All commit messages should start with a short summary line for the changes.
  - Larger commits should include a more detailed description after the summary.
