package amer

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"regexp"

	"github.com/amauryval/amer/internal/api"
	"github.com/amauryval/amer/internal/store"
)

var functionName = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)

// Function serves POST /api/rpc/{name}. A returned error is answered as a failure, unless the
// function already began its answer.
type Function func(http.ResponseWriter, *http.Request) error

// Component is a business part of a project: its numbered SQL files, then its functions and hooks.
type Component struct {
	Name       string
	Migrations fs.FS
	Register   func(*App)
}

// Function adds a function; a fault is returned by Run and GenerateTypeScript.
func (a *App) Function(name string, fn Function) {
	a.register("function "+name, func() error {
		switch {
		case !functionName.MatchString(name):
			return fmt.Errorf("function %q: invalid name", name)
		case fn == nil:
			return fmt.Errorf("function %q: nil", name)
		case a.functions[name] != nil:
			return fmt.Errorf("function %q: added twice", name)
		}
		a.functions[name] = api.Function(fn)
		return nil
	})
}

// Hook adds a hook around the writes of one table.
func (a *App) Hook(hook Hook) {
	a.register("hook on "+hook.Table, func() error {
		a.hooks = append(a.hooks, hook)
		return nil
	})
}

// Plug adds a component and calls its Register at once.
func (a *App) Plug(component Component) {
	added := a.register("component "+component.Name, func() error {
		a.series = append(a.series, store.Series{Component: component.Name, Files: component.Migrations})
		return nil
	})
	if added && component.Register != nil {
		component.Register(a)
	}
}

func (a *App) register(what string, add func() error) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	var err error
	if a.started {
		err = fmt.Errorf("%s: added after the start", what)
		a.options.Logger.Error("registration ignored", "error", err)
	} else {
		err = add()
	}
	if err != nil {
		a.faults = append(a.faults, err)
	}
	return err == nil
}

// start closes the registrations and returns their faults.
func (a *App) start() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.started = true
	return errors.Join(a.faults...)
}
