# Monorepo with Go workspaces and shared service libraries

We organize the backend as a Go monorepo using a root `go.work` workspace, with each microservice (`services/iam`, `services/todolist`) and each shared library (`libs/*`) as its own Go module under `github.com/AntonGudimov/todolist/...`. Cross-cutting runtime concerns — application lifecycle (`libs/application`), concurrent resource cleanup in reverse registration order (`libs/closer`), structured logging and request-ID propagation (`libs/logging`), periodic job scheduling (`libs/scheduler`), and Gin HTTP server plumbing (`libs/httpserver`) — live in dedicated library modules so new microservices reuse tested runtime behavior instead of copying boilerplate.

## Considered Options

- **Duplicating runtime boilerplate per service**: rejected because lifecycle, shutdown, and logging fixes would have to be re-applied to every microservice.
- **A single shared `platform` module**: rejected in favor of separate library modules so each service only pulls in the dependencies it uses.
- **A single Go module for the entire repository**: rejected so each microservice and library keeps an explicit, minimal dependency graph.
