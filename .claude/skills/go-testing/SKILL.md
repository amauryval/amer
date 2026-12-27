---
name: go-testing
description:
    'Handles all Golang testing tasks including running tests, writing new tests, and fixing test
    failures.'
---

## When to Use This Skill

- Running unit tests with `go test`
- Writing new test files and test cases
- Debugging and fixing failing tests
- Implementing test fixtures and mocks
- Improving test coverage

# Go Testing Skill

Provides guidance and automation for Golang testing tasks.

The tests are written by the `test-writer` agent (`.claude/agents/test-writer.md`), which follows
this skill; the main session delegates them to it once the production code is written, then reviews
its report and runs the suite.

## Testing Philosophy

- uses **table-driven tests**
- **Consistency** across all tests in the package
- **Maintainability** through centralized setup functions
- **Clarity** via descriptive case names and table-driven structure
- **Efficiency** by avoiding duplicated code
- **Reliability** through comprehensive test coverage

When generating tests, always prioritize clarity and maintainability over brevity. Don't explain me
what you're doing! Finish by listing your changes.

- Every public method must have its own test function containing multiple test cases.
- Use `require` (`github.com/stretchr/testify/require`) for assertions that should stop test
  execution on failure
- Use `assert` (`github.com/stretchr/testify/assert`) for non-critical assertions where test should
  continue
- Mock method argument if needed
- Test internal functions by placing test files in the same package (no `_test` suffix)
- Avoid creating externally facing functions solely for testing purposes
- Never add comments

### Table-Driven Tests Structure

#### Test template

```go
func Test_<Struct>_<Method>(t *testing.T) {
    cases := []struct {
        name          string
        // Input fields
        hasCookie     bool
        failGetUser   bool
        // Expected output fields
        wantErr       bool
        wantStatus    int
        wantErrorCode string
    }{
      {
          name:       "Case 1",
          hasCookie:  true,
          wantStatus: http.StatusOK,
      },
      {
          name:       "Case 2",
          hasCookie:  false,
          wantErr:    true,
      },
        // ...
    }

    for _, c := range cases {
        t.Run(c.name, func(t *testing.T) {
            // Test implementation
            // Require calls if relevant
            // Assert calls
        })
    }
}
```

##### Input Fields

- Use boolean flags for optional behaviors: `fail<Action>`, `has<Resource>`, `enable<Feature>`
- Use string fields for state/mode selection: `mode`, `action`, `state`
- Use integers for counts or indices: `retries`, `timeout`, `count`
- Examples: `failFetch`, `hasCursor`, `pinned`, `mode: "fast"`, `retries: 3`

##### Output Fields

- `want<Type>` for expected values: `wantStatus`, `wantErr`, `wantUser`, `wantResult`
- `want<Condition>` for boolean expectations: `wantPinned`, `wantTruncated`, `wantEmpty`
- Include only non-zero fields in the struct (Go convention)

#### Setup function to avoid duplication

Create helper functions with the `setup*` prefix to construct test data. This prevents duplication
and makes tests more maintainable.

- `setupMockDependency()` - Creates a mock dependency
- `setupConfig()` - Creates configuration objects
- `setupRequest()` - Creates HTTP requests with optional setup
- `setupDatabase()` - Sets up test database
- `setupContext()` - Creates contexts with values

**Example setup functions:**

```go
func setupMockUserService(shouldFail bool) *mockUserService {
    return &mockUserService{
        ShouldFail: shouldFail,
        Users:      testdata.SampleUsers(),
    }
}

func setupServiceConfig(userService UserService) *ServiceConfig {
    return &ServiceConfig{
        UserService:  userService,
        Timeout:      30 * time.Second,
        MaxRetries:   3,
        LogLevel:     "info",
    }
}

func setupTestRequest(t *testing.T, headers map[string]string) *http.Request {
    req := httptest.NewRequest("GET", "/", nil)
    for key, value := range headers {
        req.Header.Set(key, value)
    }
    return req
}

func setupTestContext(ctx context.Context, values map[string]interface{}) context.Context {
    for key, value := range values {
        ctx = context.WithValue(ctx, key, value)
    }
    return ctx
}
```

## Core and module tests

- A test of the core runs without any module. Its tables and fields have neutral names (`items`,
  `notes`, `a`, `b`), never those of an application.
- Storage is tested over a real SQLite database on a temporary file, rather than a mock of it.
- Every action a rule forbids has its test, as every one it allows.
- The root package is tested as a project uses it, from an external test package (`amer_test`).
- A test that needs randomness logs its seed and can replay it.

## Running Tests

The `test-writer` agent runs only the test functions it added, changed or fixed
(`go test -race -run '^(Test_A|Test_B)$' ./<package>/`); the whole Go suite, a `mise` task, is run
once by the session afterwards:

```bash
mise run test-go
```

Target `${GO_PKGS}` (`mise.toml`) or one package.

Run one package, with race detection:

```bash
go test -race ./internal/store/...
```

Run a specific test:

```bash
go test -run Test_<MethodName> -v ./internal/store/...
```

Run tests with coverage:

```bash
go test -cover ./internal/...
go test -coverprofile=coverage.out ./internal/...
go tool cover -html=coverage.out
```

Tests tagged `live` (they call a real site) are never run by you; they are run by hand.
