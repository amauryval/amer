package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/amauryval/amer"
)

const (
	listLimit = 100

	codeUnsigned  = "unsigned"
	codeOwnerKept = "owner_kept"
)

//go:embed 0001_items.sql
var migrations embed.FS

// item is a record of sample_items, as Amer serves one.
type item struct {
	ID        string `json:"id"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	Version   int64  `json:"_version"`
	Title     string `json:"title"`
	Owner     string `json:"owner"`
}

// sample serves each user their own items, from a table closed to them.
func sample() amer.Component {
	return amer.Component{Name: "sample", Migrations: migrations, Register: func(app *amer.App) {
		app.Hook(amer.Hook{Table: "sample_items", Before: keepOwner})
		app.FunctionAt("items", "GET /items", listItems(app))
		app.FunctionAt("item", "GET /items/{id}", getItem(app))
		app.FunctionAt("add-item", "POST /items", addItem(app))
		app.DescribeFunction("items", "Liste les fiches de l’utilisateur connecté.")
		app.DescribeFunction("item", "Lit une fiche appartenant à l’utilisateur connecté.")
		app.DescribeFunction("add-item", "Crée une fiche pour l’utilisateur connecté.")
	}}
}

// keepOwner makes the author of a record its owner, for good.
func keepOwner(_ *amer.Tx, change *amer.Change) error {
	switch change.Op {
	case amer.Create:
		if change.Author == nil || !change.Author.SignedIn() {
			return &amer.Refusal{Code: codeUnsigned}
		}
		change.After["owner"] = change.Author.ID
	case amer.Update:
		if change.After["owner"] != change.Before["owner"] {
			return &amer.Refusal{Code: codeOwnerKept}
		}
	}
	return nil
}

func listItems(app *amer.App) amer.Function {
	return func(w http.ResponseWriter, r *http.Request) error {
		caller, err := amer.CallerOf(r)
		if err != nil {
			return err
		}
		items, err := selectItems(r.Context(), app,
			"WHERE owner = ? ORDER BY created_at DESC, id DESC LIMIT ?", caller.ID, listLimit)
		if err != nil {
			return err
		}
		return answer(w, http.StatusOK, items)
	}
}

func getItem(app *amer.App) amer.Function {
	return func(w http.ResponseWriter, r *http.Request) error {
		caller, err := amer.CallerOf(r)
		if err != nil {
			return err
		}
		items, err := selectItems(r.Context(), app, "WHERE owner = ? AND id = ?", caller.ID, r.PathValue("id"))
		if err != nil {
			return err
		}
		if len(items) == 0 {
			return amer.ErrNotFound
		}
		return answer(w, http.StatusOK, items[0])
	}
}

func addItem(app *amer.App) amer.Function {
	return func(w http.ResponseWriter, r *http.Request) error {
		var input struct {
			Title any `json:"title"`
		}
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
				return err
			}
			return &amer.InvalidError{Problems: []amer.Problem{{Code: "type", Params: map[string]any{"type": "object"}}}}
		}
		var created amer.Record
		err := app.Write(r.Context(), func(tx *amer.Tx) error {
			var err error
			created, err = tx.Create("sample_items", amer.Record{"title": input.Title})
			return err
		})
		if err != nil {
			return err
		}
		return answer(w, http.StatusCreated, created)
	}
}

// selectItems reads the items the clause keeps, never nil.
func selectItems(ctx context.Context, app *amer.App, clause string, args ...any) ([]item, error) {
	rows, err := app.Query(ctx,
		"SELECT id, created_at, updated_at, _version, title, owner FROM sample_items "+clause, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items := []item{}
	for rows.Next() {
		var i item
		if err := rows.Scan(&i.ID, &i.CreatedAt, &i.UpdatedAt, &i.Version, &i.Title, &i.Owner); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

func answer(w http.ResponseWriter, status int, body any) error {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(body)
}
