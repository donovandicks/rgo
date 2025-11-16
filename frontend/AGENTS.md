# Agents

The current directory contains all frontend related code.

## Frontend Tooling

- **Language:** [TypeScript](https://www.typescriptlang.org/).
  - Using the [Deno v2.5](https://deno.com/) runtime.
- **Build:** [vite](https://vite.dev/).

## Build Instructions

- To build the frontend, run `deno task build`.
- To run the dev server, run `deno task dev`.
- To execute all lints, run `deno task lint-all`.
- To see other available tasks, run `deno task`.

## Shadcn

- We use the [Shadcn](https://ui.shadcn.com/) for our component library.
- To add new components from Shadcn, run `deno task shadd <component-name>`.
- Use the shadcn MCP server for additional tools.

## Routing

- We use react-router for frontend routing.
  - We are using **framework mode**.
