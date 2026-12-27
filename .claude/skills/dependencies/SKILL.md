---
name: dependencies
description:
    Triage and fix the vulnerabilities and upgrades of the Go and npm dependencies — govulncheck, npm
    audit, the `audit-deps` gate, `overrides`, the 14-day release age, the Go toolchain. Use whenever
    govulncheck or npm reports a vulnerability, `mise run audit-deps` fails, or a dependency or the Go
    toolchain is added or upgraded.
---

## When to Use This Skill

- `mise run audit-deps` fails, locally or in CI
- `npm ci` / `npm install` prints "N vulnerabilities" or a deprecation warning
- Adding a module to `go.mod` or a package to `web/package.json`
- Upgrading a dependency, a tool of `mise.toml` or the Go toolchain

# Dependencies Skill

What concerns npm applies once step 2 of `spec/ROADMAP.md` has brought the admin interface;
`audit-deps` then gains its npm half. A new dependency is taken only for a specialised job, and the user
agrees first (ADR-0011): a project importing Amer inherits the Go ones.

The policy is ADR-0005: what ships gates the build, the tooling is cleared without gating, nothing
is downgraded, and nothing younger than 14 days is adopted. This skill is how to apply it.

## 1. Sort the report

Run `govulncheck ${GO_PKGS}` and `cd web && npm audit` (or `mise run audit-deps` for the gate alone).
For each advisory:

1. **Does it ship?** Go: listed under "Your code is affected" (reached), it fails the gate; only under
   "packages you import" (not called), it is still fixed, without urgency. npm: a high or critical one
   in `dependencies`, what the admin imports, fails the gate; in `devDependencies`, it does not. A build
   tool found in `dependencies` is moved first.
2. **Where is the fix?** The version to take is the newest patched release at least 14 days old
   (`npm view <pkg> time --json`). Never a downgrade, even when `npm audit` suggests one.

## 2. Fix

- **Go module**: `go get <module>@<version>` then `go mod tidy`. **Go standard library**: raise the
  patch of `go` in `mise.toml` and of the `golang:` image of the `Dockerfile` together, to the
  version `govulncheck` names as "Fixed in" (or a later one 14 days old), then `mise install`.
- **The SQLite driver**: check the SQLite version it embeds (`spec/engine.md` §3 gives the minimum).
- **An unused dependency** is removed rather than upgraded.
- **A mise tool**: pinned to an exact version 14 days old (`proxy.golang.org/<module>/@v/list` then
  `.info` for a `go:` tool).
- **npm, direct dependency**: `npm install --save-exact <pkg>@<version>`, then read the release notes
  between the two versions and fix every breaking change.
- **npm, transitive dependency whose dependant has not moved**: an `overrides` entry in
  `web/package.json`, scoped to the vulnerable range, removed once the dependant requires a patched
  version itself.
- Never `npm audit fix --force`.

## 3. Check

All of them, after any change of `go.mod`, `web/package.json` or `mise.toml`:

```
mise run audit-deps
mise run lint
mise run test-all
```

## 4. Record

- An advisory left open (no patched release old enough, a fix that breaks the checks) is a row of
  `spec/findings.md`: `Todo` with the version to take and when, or `Limitations` if it is accepted.
