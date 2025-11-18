# Agents

The current directory contains all frontend related code.

## Frontend Tooling

- **Language:** [TypeScript](https://www.typescriptlang.org/).
  - Using the [Deno v2.5](https://deno.com/) runtime.
- **Build:** [vite](https://vite.dev/).

## Package Management

- `deno` is our package manager.
- To add dependencies, run `deno add <dependency>`.
  - To add dependencies from npm, run `deno add --npm <dependency>`
- Do NOT use `npm` to install packages.

## Build Instructions

- To build the frontend, run `deno task build`.
- To run the dev server, run `deno task dev`.
- To execute all lints, run `deno task lint-all`.
- To see other available tasks, run `deno task`.

## UI Components

- We use the [Shadcn](https://ui.shadcn.com/) for our component library.
- To add new components from Shadcn, run `deno task shadd <component-name>`.
  - This task wraps the shadcn CLI
  - Use the shadcn MCP server for additional tools.
- Custom components should leverage primitives from shadcn as much as possible.
  - Avoid writing entire components from scratch.
  - Place custom components in `./app/components/`.

## Routing

- We use react-router for frontend routing.
  - We are using **DATA MODE**.
