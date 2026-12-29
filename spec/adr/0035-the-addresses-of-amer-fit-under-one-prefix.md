# ADR-0035 — The addresses of Amer fit under one prefix

Status: Accepted.

## Context

An application that imports Amer, or stands beside it on one domain, has an `/api` of its own. Amer takes `/api`, `/ws` and `/_/` at the root, so the two
collide.

## Decision

One prefix, given at the start, holds every address of Amer; the rest of the domain is the application's. It is a setting of the start, not of the administration:
changing it there would move the page doing it, and cut the fronts at once. There is none by default.

The prefix is taken off at the entrance: the routes are written without it, and only what goes out to a browser, a provider or a client puts it back.

## Consequences

- The application is free under its own `/api`, and a collision stops the start instead of hiding an address.
- Changing the prefix of an instance in use changes the addresses its fronts read, and those declared at the sign-in provider.
- The admin is built once for every prefix: it learns its own from its address.
