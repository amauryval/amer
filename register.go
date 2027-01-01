package amer

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/api"
	"github.com/amauryval/amer/internal/realtime"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

// Function serves POST /api/rpc/{name}, or the address it was added at. A returned error is answered
// as a failure, unless the function already began its answer.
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
		if err := a.checkFunction(name, fn); err != nil {
			return err
		}
		a.functions[name] = api.Function{Serve: fn}
		return nil
	})
}

// FunctionAt adds a function served at an address of its own, a method and a path as net/http writes
// them, "GET /orders/{id}", instead of /api/rpc/{name}; r.PathValue("id") reads a parameter.
func (a *App) FunctionAt(name, address string, fn Function) {
	a.register("function "+name, func() error {
		if err := a.checkFunction(name, fn); err != nil {
			return err
		}
		parsed, err := api.ParseAddress(a.addresses, a.options.BasePath, address)
		if err != nil {
			return fmt.Errorf("function %q: address %q: %w", name, address, err)
		}
		a.functions[name] = api.Function{Serve: fn, Address: parsed}
		return nil
	})
}

// DescribeFunction adds a description shown to administrators. Call it after declaring the function.
func (a *App) DescribeFunction(name, description string) {
	a.register("description of function "+name, func() error {
		function, ok := a.functions[name]
		if !ok {
			return fmt.Errorf("function %q: description of unknown function", name)
		}
		function.Description = strings.TrimSpace(description)
		a.functions[name] = function
		return nil
	})
}

func (a *App) checkFunction(name string, fn Function) error {
	_, added := a.functions[name]
	switch {
	case !schema.IsFunctionName(name):
		return fmt.Errorf("function %q: invalid name", name)
	case fn == nil:
		return fmt.Errorf("function %q: nil", name)
	case added:
		return fmt.Errorf("function %q: added twice", name)
	}
	return nil
}

// Channel declares a channel Send may write on; a fault is returned by Run and GenerateTypeScript.
func (a *App) Channel(channel Channel) {
	a.register("channel "+channel.Name, func() error {
		_, added := a.channels[channel.Name]
		switch {
		case channel.Name == "":
			return errors.New("channel: no name")
		case added:
			return fmt.Errorf("channel %q: added twice", channel.Name)
		}
		a.channels[channel.Name] = realtime.Channel{Public: channel.Public, Roles: slices.Clone(channel.Roles)}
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
