# ADR-0003 — The server writes no text for the user

Status: Accepted

## Context

The interface speaks French; the code, logs and specifications are in English. Texts spread between
the server and the client drift apart, and a server error message leaks how things failed.

## Decision

What the client shows of a failure is a code and its parameters (`apperr.Code`), never a text. The
server serves a text only when it is data. Every text the UI shows is a message of the
frontend's catalog; French is the only locale.

## Consequences

- Every code the module emits has a message in the frontend's catalog.
- Logs and error details are English, for the operator.
