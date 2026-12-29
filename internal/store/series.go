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

func migrationLabel(component string, number int, title string) string {
	return fmt.Sprintf("component %s, migration %04d_%s.sql", component, number, title)
}

// checkSeries refuses a series without a valid component name, or plugged twice.
func checkSeries(series []Series) error {
	seen := map[string]bool{}
	for _, s := range series {
		if !componentName.MatchString(s.Component) {
			return fmt.Errorf("component %q: invalid name", s.Component)
		}
		if seen[s.Component] {
			return fmt.Errorf("component %q: plugged twice", s.Component)
		}
		seen[s.Component] = true
	}
	return nil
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
			return nil, fmt.Errorf("component %q, file %s: %w", s.Component, entry.Name(), err)
		}
		all = append(all, m)
	}
	slices.SortFunc(all, func(a, b migration) int { return a.number - b.number })
	for i := 1; i < len(all); i++ {
		if all[i].number == all[i-1].number {
			return nil, fmt.Errorf("%s: same number as %04d_%s.sql", all[i], all[i-1].number, all[i-1].title)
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
	body, found, err := blockComment(script)
	if err != nil || !found {
		return nil, err
	}
	block, err := schema.DecodeBlock([]byte(body))
	if err != nil {
		return nil, fmt.Errorf("/* amer block: %w", err)
	}
	if len(block.Versions()) > 0 {
		return nil, errors.New("/* amer block: a component says no version of the API")
	}
	return block, nil
}

// blockComment returns what the /* amer comment ending a script holds.
func blockComment(script string) (body string, found bool, err error) {
	var comments [][]int
	for _, token := range sqlTokens.FindAllStringIndex(script, -1) {
		if rulesComment.MatchString(script[token[0]:token[1]]) {
			comments = append(comments, token)
		}
	}
	if len(comments) == 0 {
		return "", false, nil
	}
	comment := script[comments[0][0]:comments[0][1]]
	switch {
	case len(comments) > 1:
		return "", false, errors.New("only one /* amer block is accepted")
	case !strings.HasSuffix(comment, "*/"):
		return "", false, errors.New("the /* amer block is not closed")
	case strings.TrimSpace(script[comments[0][1]:]) != "":
		return "", false, errors.New("the /* amer block must be the last thing of the file")
	}
	return rulesComment.ReplaceAllString(comment[:len(comment)-2], ""), true, nil
}
