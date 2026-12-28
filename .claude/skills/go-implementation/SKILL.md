---
name: go-implementation
description:
    'Handles Golang implementation tasks including writing new code, imports organization, and
    public API documentation.'
---

## When to Use This Skill

- Writing or modifying Go source files (non-test), in the root package, `cmd/`, `internal/` or `modules/`
- Organizing imports
- Documenting public methods and types
- Reviewing Go code for style/readability issues

# Go Implementation Skill

Provides guidance for writing idiomatic, readable Go code in this repo.

## Core Principles

- **Simple, SOLID, DRY** - The essential rules of the `essentials` skill come before everything
  below; read it first
- **Keep it readable** - Use clear variable names
- Never add comments on the code itself, if needed it means that the code is not self-explanatory,
  and consequently ugly
- **Never `reflect`**, tests included: the comparison or the conversion is written for the types at
  hand. The linter refuses the import
- **No text for the user** - The server never writes a sentence the interface shows (ADR-0003). A
  failure the user sees is a code with its parameters, one per field path for a refused write. Error
  strings and logs are English, for the operator. A new code is declared once, in the package raising
  it, and its message is added to the admin's catalog in the same change

## Documentation travels with the code

A change that adds, removes or alters a route, a package or a system table
updates the application's documentation in the same change: the route's `swag` block and
`mise run generate-api-doc`, and `docs/architecture.md`. The `app-docs` skill gives how; `test-go`
fails on a stale or incomplete API description.

## Public package, core, module

- **The root package `amer`** is what a project imports (ADR-0014). It wires the core and exports the
  least; a name leaves it only in a new major version. A type of `internal/` is exposed only as an alias
  declared in the root package, never named directly in a signature: its exported members are then public
  too.
- **The core (`internal/`)** names no table, field, role or label of an application, not even in a
  comment or a test fixture, and never imports `modules/`.
- **A module** uses the core through the root package, never another module. A mechanism two modules
  need is made generic in the core.
- Every write goes through the single writer (`spec/engine.md` §0 rule 4): no other connection writes.
- A user's table or column name reaches SQL only quoted, after being checked against the schema; a value
  is always a parameter.
- Nothing of `github.com/MyAppLibs` is imported by new code (ADR-0011).

## Import Organization

Organize imports in three groups (separated by blank lines):

1. Standard library imports
2. External package imports
3. Internal package imports

**Example:**

```go
import (
	"context"
	"net/http"
	"testing"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"

	"github.com/amauryval/amer/internal/store"
)
```

**Rules:**

- Keep imports sorted alphabetically within each group
- Remove unused imports

## Public Method Documentation

Document all public methods and types using godoc comments. Keep comments **concise and clear** (max
2 lines).

**Rules:**

- Start comment with the name: `// MethodName ...`
- Explain what it does, not how it works
- Maximum 3 lines per method/type documentation
- Use simple, clear language
- No parameter/return documentation in the comment itself (obvious from code)
- Don't explain the struct/function arguments

**Good example:**

```go
// Backuper writes, prunes and restores the database archives.
// It serialises every operation on the backup directory.
type Backuper struct { ... }

// NewBackuper creates a Backuper over the given database and directory.
// It creates the directory when it does not exist.
func NewBackuper(db *store.DB, dir string, clock Clock) (*Backuper, error) { ... }

// RegisterRoutes registers the backup endpoints on the mux.
// Sets up listing, creation, download, pin, rename and restore.
func (h *BackupHandler) RegisterRoutes(mux *http.ServeMux) { ... }
```

**Bad example (too long):**

```go
// NewBackuper creates a new Backuper with the provided database and directory.
// It checks the directory, creates it with 0700 permissions when missing,
// creates the pinned sub-directory, prepares the temporary directory and the mutex.
// Parameters: db (*store.DB), dir (string), clock (Clock)
// Returns: (*Backuper, error)
func NewBackuper(db *store.DB, dir string, clock Clock) (*Backuper, error) { ... }
```

When generating implementation code, always prioritize clarity and maintainability over brevity.
Don't explain me what you're doing! Finish by listing your changes, core and modules apart.
