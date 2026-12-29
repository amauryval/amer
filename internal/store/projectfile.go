package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/amauryval/amer/internal/schema"
)

const (
	stepSeparator = "-- amer: step"
	nameTime      = "20060102-150405"
	startSuffix   = "_start.sql"
)

var (
	projectName   = regexp.MustCompile(`^(\d{8}-\d{6})_[a-z0-9_-]+\.sql$`)
	stepSeparated = regexp.MustCompile(`^--[ \t]*amer:[ \t]*step[ \t\r]*$`)
)

// MigrationWriter writes the migrations of a project where they are read; disk.Dir is one.
type MigrationWriter interface {
	// Write puts a file of that name in place, whole or not at all.
	Write(name string, content []byte) error
	// Remove removes a file; one not there is no error.
	Remove(name string) error
	// Replace puts one file in place of others, never leaving both.
	Replace(removed []string, name string, content []byte) error
}

// MigrationError is what the migrations of the project refuse: a file, "" for none, and why.
type MigrationError struct {
	File   string
	Reason error
}

func (e *MigrationError) Error() string {
	if e.File == "" {
		return "migrations: " + e.Reason.Error()
	}
	return "migration " + e.File + ": " + e.Reason.Error()
}

func (e *MigrationError) Unwrap() error { return e.Reason }

func refused(file, format string, args ...any) error {
	return &MigrationError{File: file, Reason: fmt.Errorf(format, args...)}
}

// Migrations is where the migrations of a project are read, and written where they are.
type Migrations struct {
	Files  fs.FS           // nil when none are given
	Writer MigrationWriter // nil when they are not written
}

func (m Migrations) given() bool {
	return m.Files != nil
}

// projectFile is one file of the project's migrations.
type projectFile struct {
	name, script, digest string
	steps                []projectStep
}

// projectStep is SQL and what SQL does not say: the rules, a table or an API renamed and the values
// lost.
type projectStep struct {
	script     string
	block      *schema.Block
	rename     *schema.TableRename
	apiRename  *schema.APIRename
	counts     map[string]string
	acceptLoss bool
}

// Any reports at least one file given.
func (m Migrations) Any() (bool, error) {
	if !m.given() {
		return false, nil
	}
	names, err := m.names()
	return len(names) > 0, err
}

// names lists the files given, in the order they are applied.
func (m Migrations) names() ([]string, error) {
	entries, err := fs.ReadDir(m.Files, ".")
	if errors.Is(err, fs.ErrNotExist) && m.Writer != nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the migrations: %w", err)
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(path.Ext(entry.Name()), ".sql") {
			continue
		}
		if _, err := timeOf(entry.Name()); err != nil {
			return nil, err
		}
		names = append(names, entry.Name())
	}
	return names, nil
}

// timeOf reads the time a migration is named after.
func timeOf(name string) (time.Time, error) {
	parts := projectName.FindStringSubmatch(name)
	if parts != nil {
		if at, err := time.Parse(nameTime, parts[1]); err == nil {
			return at, nil
		}
	}
	return time.Time{}, refused(name, "a migration is named 20060102-150405_title.sql, in UTC")
}

// read returns the files given, in order.
func (m Migrations) read() ([]projectFile, error) {
	names, err := m.names()
	if err != nil {
		return nil, err
	}
	files := make([]projectFile, len(names))
	for i, name := range names {
		content, err := fs.ReadFile(m.Files, name)
		if err != nil {
			return nil, refused(name, "%w", err)
		}
		if files[i], err = decodeProjectFile(name, string(content)); err != nil {
			return nil, err
		}
	}
	return files, nil
}

func decodeProjectFile(name, script string) (projectFile, error) {
	file := projectFile{name: name, script: script, digest: fingerprintOf([]string{script})}
	for i, text := range splitSteps(script) {
		step, err := decodeStep(text)
		if err != nil {
			return file, refused(name, "step %d: %w", i+1, err)
		}
		file.steps = append(file.steps, step)
	}
	return file, nil
}

// splitSteps cuts a script at the separator lines, those inside a string or a comment left alone.
func splitSteps(script string) []string {
	var steps []string
	start := 0
	for _, token := range sqlTokens.FindAllStringIndex(script, -1) {
		line := strings.LastIndexByte(script[:token[0]], '\n') + 1
		if stepSeparated.MatchString(script[token[0]:token[1]]) && strings.TrimSpace(script[line:token[0]]) == "" {
			steps = append(steps, script[start:line])
			start = token[1]
		}
	}
	steps = append(steps, script[start:])
	kept := steps[:0]
	for _, text := range steps {
		if strings.TrimSpace(text) != "" {
			kept = append(kept, text)
		}
	}
	return kept
}

// stepComment is the JSON of a step's comment; tables, functions and versions are those of a block.
type stepComment struct {
	Tables     json.RawMessage     `json:"tables,omitempty"`
	Functions  json.RawMessage     `json:"functions,omitempty"`
	Versions   json.RawMessage     `json:"versions,omitempty"`
	Rename     *schema.TableRename `json:"rename,omitempty"`
	APIRename  *schema.APIRename   `json:"rename_api,omitempty"`
	Counts     map[string]string   `json:"counts,omitempty"`
	AcceptLoss bool                `json:"accept_loss,omitempty"`
}

func decodeStep(script string) (projectStep, error) {
	step := projectStep{script: script}
	body, found, err := blockComment(script)
	if err != nil || !found {
		return step, err
	}
	var said stepComment
	decoder := json.NewDecoder(strings.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&said); err != nil {
		return step, fmt.Errorf("/* amer block: %w", err)
	}
	if strings.TrimSpace(body[decoder.InputOffset():]) != "" {
		return step, errors.New("/* amer block: data after the JSON value")
	}
	step.rename, step.apiRename = said.Rename, said.APIRename
	step.counts, step.acceptLoss = said.Counts, said.AcceptLoss
	rules, err := json.Marshal(stepComment{Tables: said.Tables, Functions: said.Functions, Versions: said.Versions})
	if err == nil {
		step.block, err = schema.DecodeBlock(rules)
	}
	if err != nil {
		return step, fmt.Errorf("/* amer block: %w", err)
	}
	return step, nil
}

// encodeStep writes a step as decodeStep reads it; rules is the JSON of a block, "" for none.
func encodeStep(statements []string, rules string, step projectStep) (string, error) {
	var said stepComment
	if rules != "" {
		if err := json.Unmarshal([]byte(rules), &said); err != nil {
			return "", fmt.Errorf("write a step: %w", err)
		}
	}
	said.Rename, said.APIRename = step.rename, step.apiRename
	said.Counts, said.AcceptLoss = step.counts, step.acceptLoss
	for _, part := range []*json.RawMessage{&said.Tables, &said.Functions} {
		if string(*part) == "{}" {
			*part = nil
		}
	}
	data, err := readableJSON(said)
	if err != nil {
		return "", fmt.Errorf("write a step: %w", err)
	}
	var written strings.Builder
	for _, statement := range statements {
		written.WriteString(statement + ";\n\n")
	}
	if data != "{}" {
		// Only a string of the JSON may hold the end of the comment, where \/ says /.
		written.WriteString("/* amer " + strings.ReplaceAll(data, "*/", `*\/`) + " */\n")
	}
	return written.String(), nil
}

// readableJSON keeps the signs of the SQL the comment holds as they are.
func readableJSON(value any) (string, error) {
	var written strings.Builder
	encoder := json.NewEncoder(&written)
	encoder.SetEscapeHTML(false)
	err := encoder.Encode(value)
	return strings.TrimSuffix(written.String(), "\n"), err
}
