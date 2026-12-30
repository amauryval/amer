package demo

import (
	"context"
	"fmt"
	"slices"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	catalogueAPI = "catalogue"
	deskAPI      = "comptoir"
)

// publishAPIs freezes two former versions of the main API, then makes two named ones. The last uses
// are recorded last: the catalogue is left without any.
func (l *loading) publishAPIs(ctx context.Context) error {
	main, err := l.publishMain(ctx)
	if err != nil {
		return fmt.Errorf("freeze the versions of the main API: %w", err)
	}
	if err := l.createAPI(ctx, catalogueAPI, catalogueTables()); err != nil {
		return fmt.Errorf("create the API %q: %w", catalogueAPI, err)
	}
	desk, err := l.publishDesk(ctx)
	if err != nil {
		return fmt.Errorf("create the API %q: %w", deskAPI, err)
	}
	for _, version := range main {
		l.Store.UsedVersion("", version)
	}
	for _, version := range desk {
		l.Store.UsedVersion(deskAPI, version)
	}
	return nil
}

// publishMain returns the names of the versions of the main API, the current one included.
func (l *loading) publishMain(ctx context.Context) ([]string, error) {
	oldest, err := l.freeze(ctx, "")
	if err != nil {
		return nil, err
	}
	l.versions = append(l.versions, oldest)
	if err := l.replace(ctx, schema.VersionChange{
		Name: oldest, Put: &schema.VersionContent{On: true, Tables: oldestTables()}, Deprecated: true,
	}); err != nil {
		return nil, err
	}
	former, err := l.freeze(ctx, "")
	if err != nil {
		return nil, err
	}
	l.versions = append(l.versions, former)
	if err := l.replace(ctx, schema.VersionChange{
		Name: former, Put: &schema.VersionContent{On: true, Tables: formerTables()},
	}); err != nil {
		return nil, err
	}
	number, _ := schema.VersionNumber(former)
	return []string{oldest, former, schema.VersionName(number + 1)}, nil
}

// publishDesk makes the API of the desk, its first version switched off once frozen, and returns the
// names of its versions.
func (l *loading) publishDesk(ctx context.Context) ([]string, error) {
	if err := l.createAPI(ctx, deskAPI, formerDeskTables()); err != nil {
		return nil, err
	}
	former, err := l.freeze(ctx, deskAPI)
	if err != nil {
		return nil, err
	}
	if err := l.replace(ctx, schema.VersionChange{
		API: deskAPI, Name: former, Put: &schema.VersionContent{Tables: formerDeskTables()},
	}); err != nil {
		return nil, err
	}
	if err := l.replace(ctx, schema.VersionChange{
		API: deskAPI, Put: &schema.VersionContent{On: true, Tables: deskTables()},
	}); err != nil {
		return nil, err
	}
	number, _ := schema.VersionNumber(former)
	return []string{former, schema.VersionName(number + 1)}, nil
}

func (l *loading) createAPI(ctx context.Context, api string, tables []schema.VersionTable) error {
	if err := l.replace(ctx, schema.VersionChange{
		API: api, Create: true, Put: &schema.VersionContent{On: true, Tables: tables},
	}); err != nil {
		return err
	}
	l.apis = append(l.apis, api)
	return nil
}

func (l *loading) freeze(ctx context.Context, api string) (string, error) {
	name, version, err := l.Store.CreateVersion(ctx, store.SchemaChange{
		Change: schema.Change{API: &schema.VersionChange{API: api}}, Version: l.version,
	})
	if err != nil {
		return "", err
	}
	l.version = version
	return name, nil
}

func (l *loading) replace(ctx context.Context, change schema.VersionChange) error {
	version, err := l.Store.Change(ctx, store.SchemaChange{
		Change: schema.Change{API: &change}, Version: l.version,
	})
	if err != nil {
		return err
	}
	l.version = version
	return nil
}

// served is a table of the demonstration as a version serves it, with all its fields. It takes the
// name as, and each field renamed the one given.
func served(name, as string, allows []string, renamed map[string]string) schema.VersionTable {
	tables := definitions()
	definition := tables[slices.IndexFunc(tables, func(t table) bool { return t.name == name })].definition
	version := schema.VersionTable{Name: as, Table: name, Allows: allows}
	for _, f := range definition.Fields {
		given := f.Name
		if other, ok := renamed[f.Name]; ok {
			given = other
		}
		version.Fields = append(version.Fields, schema.VersionField{Name: given, Field: f.Name})
	}
	return version
}

func kept(name string, allows ...string) schema.VersionTable {
	return served(name, name, allows, nil)
}

// oldestTables predate the libraries, and give the books and their title other names.
func oldestTables() []schema.VersionTable {
	all := schema.Operations()
	return []schema.VersionTable{
		kept(genres, all...), kept(authors, all...),
		served(books, "ouvrages", all, map[string]string{"titre": "intitule"}),
		kept(readers, all...), kept(loans, all...),
	}
}

func formerTables() []schema.VersionTable {
	all := schema.Operations()
	return []schema.VersionTable{
		kept(genres, all...), kept(authors, all...), kept(libraries, all...), kept(books, all...),
		kept(readers, all...), kept(loans, all...),
	}
}

func catalogueTables() []schema.VersionTable {
	return []schema.VersionTable{
		kept(genres, schema.OpRead), kept(authors, schema.OpRead), kept(libraries, schema.OpRead),
		kept(books, schema.OpRead),
	}
}

func formerDeskTables() []schema.VersionTable {
	return []schema.VersionTable{kept(books, schema.OpRead), kept(loans, schema.OpRead, schema.OpCreate)}
}

func deskTables() []schema.VersionTable {
	return append(formerDeskTables(), kept(readers, schema.OpRead, schema.OpCreate))
}
