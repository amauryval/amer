# ADR-0036 — Amer builds no container image

Status: Accepted. Supersedes ADR-0008.

## Context

Any tag built and pushed an image of the ready binary. Amer is used by being imported: each project builds its own program,
with its front and its migrations, and that program is what runs on a server. Nobody runs the image, and a tag written without its
`v` would publish one by mistake.

## Decision

The repository holds no `Dockerfile` and publishes no image. It publishes the Go package (ADR-0018), and the ready binary is built
from the source. A project that wants an image writes its own.

The tests run on the push of a branch and on demand, never on a tag.

## Consequences

- A tag that is not a version of the Go package does nothing.
- The Go toolchain is pinned to its patch in `mise.toml` alone (ADR-0005).
- Nothing checks that a published commit passed its tests: publish one once its branch's run is green.
