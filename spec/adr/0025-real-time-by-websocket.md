# ADR-0025 — Real time goes through one WebSocket, with `coder/websocket`

Status: Accepted

## Context

A front must know that data changed. The messages of today only go from the server to the browser, which server-sent
events do without a library, within six connections per browser and host over HTTP/1.1. Offline use would need both ways
(`sync.md` §S1). Go's standard library has no WebSocket, and the protocol is not written by hand.

## Decision

One WebSocket, `/ws`, on `github.com/coder/websocket`, which the owner's `go-pkg` already uses. The user agreed to this
dependency. A signal names the table that changed and nothing else; the front reads again through the API.

## Consequences

- One connection serves the signals, the messages of a project, and the synchronisation if it comes.
- The rights are applied in one place, the API, at the price of one more read.
- The client connects again by itself, which the generated one does; the `Origin` is checked by the engine.
- `engine.md` §6.5 carries the contract.
