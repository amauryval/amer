# ADR-0008 — Any tag builds the image, without running the tests again

Status: Superseded by ADR-0036

## Context

The tests of a commit run when its branch is pushed. Running them again on its tag delays a release
to learn what is already known. An image is also wanted from a branch not merged yet, to try it in
its real deployment.

## Decision

The push of any tag builds and pushes the image of its commit, on whatever branch it is, with no test
of its own. The tests run on the push of a branch and on demand.

## Consequences

- A release is the time of a Docker build.
- Nothing checks that the tagged commit passed its tests: tag a commit once its branch's run is green.
