package store

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

var (
	componentName = regexp.MustCompile(`^[a-z][a-z0-9]*$`)
	migrationName = regexp.MustCompile(`^(\d{4})_([a-z0-9_-]+)\.sql$`)
	sqlTokens     = regexp.MustCompile(`(?s)'[^']*'|"[^"]*"|` + "`[^`]*`" + `|\[[^\]]*\]|--[^\n]*|/\*.*?(?:\*/|$)`)
	rulesComment  = regexp.MustCompile(`^/\*\s*amer\b`)
)

type migration struct {
	component   string
	number      int
	title       string
	script      string
	fingerprint string
	block       *schema.Block
}

type migrationKey struct {
	component string
	number    int
}

func (m migration) key() migrationKey {
	return migrationKey{m.component, m.number}
}

func (m migration) String() string {
	return migrationLabel(m.component, m.number, m.title)
}

func fileName(number int, title string) string {
	return fmt.Sprintf("%04d_%s.sql", number, title)
}

// MigrationsChangedError is a directory that is no longer in step with the migrations applied.
type MigrationsChangedError struct {
	File  string
	cause error
}

func (e *MigrationsChangedError) Error() string {
	return e.cause.Error()
}

// Unwrap gives what is wrong with the file.
func (e *MigrationsChangedError) Unwrap() error {
	return e.cause
}

func changedFile(file string, cause error) error {
	return &MigrationsChangedError{File: file, cause: cause}
}

func migrationLabel(component string, number int, title string) string {
	owner := "project"
	if component != "" {
		owner = "component " + component
	}
	return fmt.Sprintf("%s, migration %04d_%s.sql", owner, number, title)
}

// orderSeries checks the component names and puts the project's series last.
func orderSeries(series []Series) ([]Series, error) {
	seen := map[string]bool{}
	ordered := make([]Series, 0, len(series))
	var project []Series
	for _, s := range series {
		if seen[s.Component] {
			return nil, fmt.Errorf("component %q: plugged twice", s.Component)
		}
		seen[s.Component] = true
		switch {
		case s.Component == "":
			project = append(project, s)
		case componentName.MatchString(s.Component):
			ordered = append(ordered, s)
		default:
			return nil, fmt.Errorf("component %q: invalid name", s.Component)
		}
	}
	return append(ordered, project...), nil
}

// readSeries returns the migrations of one series, by number.
func readSeries(s Series) ([]migration, error) {
	if s.Files == nil {
		return nil, nil
	}
	entries, err := fs.ReadDir(s.Files, ".")
	if err != nil {
		return nil, fmt.Errorf("component %q: read the migrations: %w", s.Component, err)
	}
	var all []migration
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(path.Ext(entry.Name()), ".sql") {
			continue
		}
		m, err := readMigration(s, entry.Name())
		if err != nil {
			return nil, changedFile(entry.Name(), fmt.Errorf("component %q, file %s: %w", s.Component, entry.Name(), err))
		}
		all = append(all, m)
	}
	slices.SortFunc(all, func(a, b migration) int { return a.number - b.number })
	for i := 1; i < len(all); i++ {
		if all[i].number == all[i-1].number {
			return nil, changedFile(fileName(all[i].number, all[i].title),
				fmt.Errorf("%s: same number as %04d_%s.sql", all[i], all[i-1].number, all[i-1].title))
		}
	}
	return all, nil
}

func readMigration(s Series, name string) (migration, error) {
	parts := migrationName.FindStringSubmatch(name)
	if parts == nil {
		return migration{}, errors.New("a migration is named 0001_title.sql")
	}
	number, err := strconv.Atoi(parts[1])
	if err != nil || number < 1 {
		return migration{}, errors.New("migrations are numbered from 0001")
	}
	content, err := fs.ReadFile(s.Files, name)
	if err != nil {
		return migration{}, err
	}
	block, err := readBlock(string(content))
	if err != nil {
		return migration{}, err
	}
	return migration{
		component:   s.Component,
		number:      number,
		title:       parts[2],
		script:      string(content),
		fingerprint: fingerprintOf([]string{string(content)}),
		block:       block,
	}, nil
}

// readBlock returns the rules of a script, held by its last comment, nil when it has none.
func readBlock(script string) (*schema.Block, error) {
	var found [][]int
	for _, token := range sqlTokens.FindAllStringIndex(script, -1) {
		if rulesComment.MatchString(script[token[0]:token[1]]) {
			found = append(found, token)
		}
	}
	if len(found) == 0 {
		return nil, nil
	}
	comment := script[found[0][0]:found[0][1]]
	switch {
	case len(found) > 1:
		return nil, errors.New("only one /* amer block is accepted")
	case !strings.HasSuffix(comment, "*/"):
		return nil, errors.New("the /* amer block is not closed")
	case strings.TrimSpace(script[found[0][1]:]) != "":
		return nil, errors.New("the /* amer block must be the last thing of the file")
	}
	block, err := schema.DecodeBlock([]byte(rulesComment.ReplaceAllString(comment[:len(comment)-2], "")))
	if err != nil {
		return nil, fmt.Errorf("/* amer block: %w", err)
	}
	return block, nil
}
