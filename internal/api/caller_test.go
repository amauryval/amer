package api

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/auth"
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

type recordingSignIn struct {
	fakeSignIn
	cancelled []error
}

func (s *recordingSignIn) Caller(w http.ResponseWriter, r *http.Request) auth.Caller {
	s.cancelled = append(s.cancelled, r.Context().Err())
	return s.fakeSignIn.Caller(w, r)
}

func setupAsking(t *testing.T, signIn SignIn, access schema.FunctionAccess, ask func(rules.Resolver) error) http.Handler {
	t.Helper()
	handler, _ := setupAPI(t, Config{
		Schema: &fakeSchema{functions: map[string]schema.FunctionAccess{"f": access}},
		Functions: map[string]Function{"f": {Serve: func(_ http.ResponseWriter, r *http.Request) error {
			resolve, _ := rules.ResolverOf(r.Context())
			return ask(resolve)
		}}},
		SignIn: signIn,
	})
	return handler
}

func askConcurrently(resolve rules.Resolver) error {
	const callers = 8
	errs := make([]error, callers)
	var wg sync.WaitGroup
	for i := range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = resolve()
		}()
	}
	wg.Wait()
	return errors.Join(errs...)
}

func Test_server_publicFunctionCaller(t *testing.T) {
	const unavailable = `{"code":"unavailable"}`
	cases := []struct {
		name       string
		ask        func(rules.Resolver) error
		wantAsked  int
		wantStatus int
		wantBody   string
	}{
		{
			name:       "not asked, answers although the provider is unavailable",
			ask:        func(rules.Resolver) error { return nil },
			wantStatus: http.StatusOK,
		},
		{
			name: "asked and failing, answers unavailable",
			ask: func(resolve rules.Resolver) error {
				_, err := resolve()
				return err
			},
			wantAsked:  1,
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   unavailable,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			signIn := &fakeSignIn{caller: callerUnavailable}
			handler := setupAsking(t, signIn, schema.FunctionAccess{Public: true}, c.ask)

			rec := serve(handler, setupRequest(t, http.MethodPost, "/api/rpc/f", "", nil))

			assert.Equal(t, c.wantStatus, rec.Code)
			assert.Equal(t, c.wantAsked, signIn.asked)
			if c.wantBody != "" {
				assert.JSONEq(t, c.wantBody, rec.Body.String())
			}
		})
	}
}

func Test_server_askedOnce(t *testing.T) {
	cases := []struct {
		name   string
		access schema.FunctionAccess
		ask    func(rules.Resolver) error
	}{
		{
			name:   "asked twice by a function opened to users",
			access: schema.FunctionAccess{Users: true},
			ask: func(resolve rules.Resolver) error {
				if _, err := resolve(); err != nil {
					return err
				}
				_, err := resolve()
				return err
			},
		},
		{
			name:   "asked concurrently by a public function",
			access: schema.FunctionAccess{Public: true},
			ask:    askConcurrently,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			signIn := &fakeSignIn{caller: callerEditor}
			handler := setupAsking(t, signIn, c.access, c.ask)

			rec := serve(handler, setupRequest(t, http.MethodPost, "/api/rpc/f", "", nil))

			assert.Equal(t, http.StatusOK, rec.Code)
			assert.Equal(t, 1, signIn.asked)
		})
	}
}

func Test_server_askAfterRequest(t *testing.T) {
	var later rules.Resolver
	signIn := &fakeSignIn{caller: callerEditor}
	handler := setupAsking(t, signIn, schema.FunctionAccess{Public: true}, func(resolve rules.Resolver) error {
		later = resolve
		return nil
	})

	serve(handler, setupRequest(t, http.MethodPost, "/api/rpc/f", "", nil))
	_, err := later()

	assert.ErrorIs(t, err, errRequestOver)
	assert.Zero(t, signIn.asked)
}

func Test_server_answerAfterRequest(t *testing.T) {
	var later rules.Resolver
	var during rules.Who
	signIn := &fakeSignIn{caller: callerEditor}
	handler := setupAsking(t, signIn, schema.FunctionAccess{Public: true}, func(resolve rules.Resolver) error {
		later = resolve
		who, err := resolve()
		during = who
		return err
	})

	rec := serve(handler, setupRequest(t, http.MethodPost, "/api/rpc/f", "", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	after, err := later()

	require.NoError(t, err)
	assert.Equal(t, during, after)
	assert.Equal(t, 1, signIn.asked)
}

func Test_server_cancelledRequest(t *testing.T) {
	signIn := &recordingSignIn{fakeSignIn: fakeSignIn{caller: callerEditor}}
	handler := setupAsking(t, signIn, schema.FunctionAccess{Public: true}, func(resolve rules.Resolver) error {
		_, err := resolve()
		return err
	})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	rec := serve(handler, setupRequest(t, http.MethodPost, "/api/rpc/f", "", nil).WithContext(ctx))

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, []error{nil}, signIn.cancelled)
}

func Test_server_answerRoles(t *testing.T) {
	var first, second rules.Who
	handler := setupAsking(t, &fakeSignIn{caller: callerEditor}, schema.FunctionAccess{Public: true}, func(resolve rules.Resolver) error {
		var err error
		first, err = resolve()
		if err != nil {
			return err
		}
		first.Roles[0] = "changed"
		second, err = resolve()
		return err
	})

	rec := serve(handler, setupRequest(t, http.MethodPost, "/api/rpc/f", "", nil))

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, []string{"editor"}, second.Roles)
}
