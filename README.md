# rgo

`rgo` (pronounced "Argo") is a rule engine written in Golang.

## What does `rgo` do?

1. Create and manage "rules"
2. Execute rules against arbitrary data

Rules are a collection of boolean statements that codify arbitrary logic.

## Why/when should I use `rgo`?

The system is intended for use in products where the user is responsible for
creating and maintaining rules for some domain. Some motivating examples where
`rgo` could be used:

1. As a condition builder in a Feature Flag platform, like
   [Statsig](https://www.statsig.com/featureflags).
2. As a condition builder for group membership systems, like Google Workspace
   Dynamic Groups or Okta Groups.

`rgo` is **not** intended for replacing core software or business logic.
